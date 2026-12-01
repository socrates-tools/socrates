package reviewer

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/socrates-tools/socrates/internal/platform"
	"github.com/socrates-tools/socrates/internal/process"
	"github.com/socrates-tools/socrates/internal/refusal"
	"github.com/socrates-tools/socrates/internal/skill"
	"github.com/socrates-tools/socrates/review/agent"
	"github.com/socrates-tools/socrates/review/basefile"
	"github.com/socrates-tools/socrates/review/guidance"
	"github.com/socrates-tools/socrates/review/runlog"
	"github.com/socrates-tools/socrates/review/runstate"
	"github.com/socrates-tools/socrates/review/runstore"
	"github.com/socrates-tools/socrates/review/snapshot"
	"github.com/socrates-tools/socrates/review/vision"
)

const (
	RunMarker         = "SOCRATES_RUN"
	Namespace         = "review"
	SuperviseCommand  = "supervise"
	supervisorLogName = "supervisor.log"
)

const (
	EventRunStarted   = "run-started"
	EventRunEnded     = "run-ended"
	EventRoundParked  = "round-parked"
	EventRoundStarted = "round-started"
	EventResponse     = "response-recorded"

	EventGuidanceUnread         = "guidance-unread"
	EventGuidanceOverTheCeiling = "guidance-over-the-ceiling"
	EventVisionUnread           = "vision-unread"
	EventVisionAmended          = "vision-amended"
	EventVisionRemoved          = "vision-removed"
	EventVisionOverTheCeiling   = "vision-over-the-ceiling"
)

type Beginning struct {
	Directory       string
	Base            string
	NotMyChange     bool
	NobodyToAsk     bool
	Intent          string
	Store           runstore.Store
	Binary          string
	StartedAt       time.Time
	Retention       time.Duration
	GuidanceCeiling int64
	ReviewerCLI     string
	Host            string
}

func ReviewerCLIIsSupported(named string) error {
	if named == "" {
		named = agent.DefaultVendor
	}
	vendor, known := agent.Named(named)
	if !known {
		return refusal.New(noSuchReviewerCLI, named, agent.Stated())
	}
	if !vendor.Qualifies() {
		return refusal.New(anUnsupportedReviewerCLI, named, vendor.Lacks(), agent.Stated())
	}
	return nil
}

func ResolveReviewerCLI(stated, host string) (string, error) {
	followed := agent.DefaultVendor
	if host != "" {
		named, known := skill.HostFlagged(host)
		if !known {
			return "", refusal.New(noSuchHost, host, hostFlags())
		}
		vendor, mapped := agent.ForHost(named)
		if !mapped {
			return "", refusal.New(noSuchHost, host, hostFlags())
		}
		followed = vendor.Name
	}
	if stated == "" {
		stated = followed
	}
	if err := ReviewerCLIIsSupported(stated); err != nil {
		return "", err
	}
	return stated, nil
}

func hostFlags() string {
	var flags []string
	for _, host := range skill.Hosts() {
		flags = append(flags, host.Flag)
	}
	return strings.Join(flags, " or ")
}

func OuterRun() string {
	return os.Getenv(RunMarker)
}

func Begin(ctx context.Context, beginning Beginning) (*runstore.Run, error) {
	if beginning.NobodyToAsk && beginning.NotMyChange {
		return nil, refusal.New(nobodyToAskBesideNotMyChange)
	}
	if !platform.ReviewIsSupported() {
		return nil, refusal.New(nothingHereReapsAGroup, platform.TheOneRunning(), platform.Stated())
	}
	reviewerCLI, err := ResolveReviewerCLI(beginning.ReviewerCLI, beginning.Host)
	if err != nil {
		return nil, err
	}
	if outer := OuterRun(); outer != "" {
		return nil, refusal.New(aReviewInsideAReview, outer)
	}

	taken, err := snapshot.Take(ctx, beginning.Directory, beginning.Base)
	if err != nil {
		return nil, err
	}
	if taken.NothingToReview() {
		return nil, refusal.New(nothingToReview, taken.Base)
	}

	guide, err := guidance.At(ctx, taken.RepositoryRoot, taken.Base, beginning.GuidanceCeiling)
	if err != nil {
		return nil, err
	}
	reached := guide.Reached(taken.Changed)

	projectVision, err := vision.At(ctx, taken.RepositoryRoot, taken.Base, beginning.GuidanceCeiling)
	if err != nil {
		return nil, err
	}
	visionReached := projectVision.Reached(taken.Changed)

	if err := beginning.Store.Sweep(beginning.StartedAt, beginning.Retention); err != nil {
		return nil, err
	}

	run, err := beginning.Store.Create(runstore.Start{
		StartedAt:       beginning.StartedAt,
		RepositoryRoot:  taken.RepositoryRoot,
		Base:            taken.Base,
		Snapshot:        taken.Commit,
		Intent:          beginning.Intent,
		NotMyChange:     beginning.NotMyChange,
		NobodyToAsk:     beginning.NobodyToAsk,
		ReviewGuide:     reached,
		Vision:          visionReached,
		GuidanceCeiling: guide.Ceiling,
		ReviewerCLI:     reviewerCLI,
	})
	if err != nil {
		return nil, err
	}

	directory := beginning.Store.Path(run.Name)
	started := map[string]any{
		"repository": run.Repository,
		"base":       run.Base,
		"snapshot":   run.Snapshot,
	}
	if run.NobodyToAsk {
		started["nobody_to_ask"] = true
	}
	if err := beginning.record(run, runlog.Event{
		Kind:    EventRunStarted,
		Subject: run.Name,
		Fields:  started,
	}); err != nil {
		return nil, err
	}

	switch reached {
	case basefile.OnlyInTheChange:
		if err := beginning.record(run, runlog.Event{
			Kind:    EventGuidanceUnread,
			Subject: run.Name,
			Fields:  map[string]any{"guide": guidance.Path},
		}); err != nil {
			return nil, err
		}
	case basefile.OverTheCeiling:
		if err := beginning.record(run, runlog.Event{
			Kind:    EventGuidanceOverTheCeiling,
			Subject: run.Name,
			Fields:  map[string]any{"guide": guidance.Path, "size": guide.Size, "ceiling": guide.Ceiling},
		}); err != nil {
			return nil, err
		}
	}

	switch visionReached {
	case basefile.OnlyInTheChange:
		if err := beginning.record(run, runlog.Event{
			Kind:    EventVisionUnread,
			Subject: run.Name,
			Fields:  map[string]any{"vision": vision.Path},
		}); err != nil {
			return nil, err
		}
	case basefile.Carried:
		if projectVision.Amended(taken.Changed) {
			removed, err := projectVision.Removed(ctx, taken.RepositoryRoot, taken.Commit)
			if err != nil {
				return nil, err
			}
			kind := EventVisionAmended
			if removed {
				kind = EventVisionRemoved
			}
			if err := beginning.record(run, runlog.Event{
				Kind:    kind,
				Subject: run.Name,
				Fields:  map[string]any{"vision": vision.Path},
			}); err != nil {
				return nil, err
			}
		}
	case basefile.OverTheCeiling:
		if err := beginning.record(run, runlog.Event{
			Kind:    EventVisionOverTheCeiling,
			Subject: run.Name,
			Fields:  map[string]any{"vision": vision.Path, "size": projectVision.Size, "ceiling": projectVision.Ceiling},
		}); err != nil {
			return nil, err
		}
	}

	if _, err := beginning.Store.CreateRound(run.Name, firstRound); err != nil {
		return run, beginning.fail(run, err)
	}
	run.Snapshotted(firstRound, run.Base, run.Snapshot)

	worktree, err := taken.Checkout(ctx, snapshot.WorktreePath(directory))
	if err != nil {
		if snapshot.SealNotEnforced(err) {
			return nil, errors.Join(err, beginning.Store.Discard(run.Name))
		}
		return run, beginning.fail(run, fmt.Errorf(checkingOutTheSnapshot, err))
	}
	run.Worktree = worktree.Path
	if err := beginning.Store.Save(run); err != nil {
		return run, err
	}

	if err := spawnSupervisor(beginning.Binary, directory, run.Name); err != nil {
		return run, beginning.fail(run, err)
	}

	return run, nil
}

func (b Beginning) fail(run *runstore.Run, reason error) error {
	return fail(b.Store, run, reason)
}

func fail(store runstore.Store, run *runstore.Run, reason error) error {
	if err := conclude(store, run, runstate.Failed, reason.Error()); err != nil {
		return errors.Join(reason, err)
	}
	return reason
}

func conclude(store runstore.Store, run *runstore.Run, state runstate.State, reason string) error {
	if err := run.End(state, reason); err != nil {
		return err
	}
	lifted := liftTheSeal(run)
	if err := store.Save(run); err != nil {
		return errors.Join(lifted, err)
	}
	return errors.Join(lifted, recordEnd(store, run))
}

func recordEnd(store runstore.Store, run *runstore.Run) error {
	return record(store, run, runlog.Event{
		Kind:    EventRunEnded,
		Subject: run.Name,
		Fields:  map[string]any{"state": string(run.State), "reason": run.Verdict.Reason},
	})
}

func (b Beginning) record(run *runstore.Run, event runlog.Event) error {
	return record(b.Store, run, event)
}

func record(store runstore.Store, run *runstore.Run, event runlog.Event) error {
	events, err := runlog.Open(filepath.Join(store.Path(run.Name), runlog.FileName), 0)
	if err != nil {
		return err
	}
	return errors.Join(events.Record(event), events.Close())
}

func spawnSupervisor(binary, directory, name string) error {
	log, err := os.Create(filepath.Join(directory, supervisorLogName))
	if err != nil {
		return fmt.Errorf(openingTheSupervisorLog, err)
	}
	defer func() { _ = log.Close() }()

	command := exec.Command(binary, Namespace, SuperviseCommand, name)
	command.Dir = directory
	command.Env = append(os.Environ(), RunMarker+"="+name)
	command.Stdin = nil
	command.Stdout = log
	command.Stderr = log
	process.Detach(command)

	if err := command.Start(); err != nil {
		return fmt.Errorf(startingTheReviewer, err)
	}
	return nil
}
