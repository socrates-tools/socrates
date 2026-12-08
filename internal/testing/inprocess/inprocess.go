package inprocess

import (
	"bytes"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/internal/dispatcher"
	"github.com/socrates-tools/socrates/internal/exit"
	"github.com/socrates-tools/socrates/internal/state"
	"github.com/socrates-tools/socrates/internal/testing/gitrepo"
	"github.com/spf13/cobra"
)

type Tool func(code *int) *cobra.Command

type Result struct {
	Out      string
	Failures string
	Code     int
}

type Place struct {
	Repository *gitrepo.Repository
	Root       string
	Folder     string
}

func Outside(t *testing.T) *Place {
	t.Helper()

	gitrepo.Hermetic(t)
	root := t.TempDir()
	t.Setenv(state.HomeVariable, root)
	folder := t.TempDir()
	t.Chdir(folder)
	return &Place{Root: root, Folder: folder}
}

func Here(t *testing.T) *Place {
	t.Helper()

	repository := gitrepo.New(t)
	root := t.TempDir()
	t.Setenv(state.HomeVariable, root)
	t.Chdir(repository.Root)
	return &Place{Repository: repository, Root: root, Folder: repository.Root}
}

func Run(t *testing.T, tool Tool, arguments ...string) Result {
	t.Helper()
	return Reading(t, tool, "", arguments...)
}

func Reading(t *testing.T, tool Tool, input string, arguments ...string) Result {
	t.Helper()

	code := exit.NothingAsked
	root := tool(&code)

	var out, failures bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&failures)
	root.SetIn(strings.NewReader(input))
	root.SetArgs(append([]string{}, arguments...))

	if err := root.ExecuteContext(t.Context()); err != nil {
		failures.WriteString(dispatcher.FailureLine(err) + "\n")
		code = dispatcher.ExitFor(err)
	}
	return Result{Out: out.String(), Failures: failures.String(), Code: code}
}
