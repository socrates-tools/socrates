package browser

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/log"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

const deadline = 90 * time.Second

type Browser struct {
	allocator   context.Context
	release     context.CancelFunc
	driving     context.Context
	profile     string
	releaseOnce sync.Once
}

var (
	shared        *Browser
	sharedFailure error
	sharedOnce    sync.Once
	sharedLaunch  atomic.Int32
	allLaunches   atomic.Int32
)

func Launch(options ...chromedp.ExecAllocatorOption) (*Browser, error) {
	allLaunches.Add(1)
	path := locate()
	if path == "" {
		return nil, fmt.Errorf("no browser was found, and the page is driven by a real one: install Chrome or set %s to one", pathVariable)
	}

	profile, err := os.MkdirTemp("/tmp", "ag")
	if err != nil {
		return nil, fmt.Errorf("making somewhere short for the browser to keep its profile: %w", err)
	}

	allocated := slices.Concat(chromedp.DefaultExecAllocatorOptions[:], []chromedp.ExecAllocatorOption{
		chromedp.ExecPath(path),
		chromedp.UserDataDir(profile),
		chromedp.Env("TMPDIR=" + filepath.Dir(profile)),
		chromedp.NoSandbox,
		chromedp.DisableGPU,
		chromedp.Flag("hide-scrollbars", false),
		chromedp.Flag("disable-lcd-text", true),
		chromedp.Flag("disable-component-extensions-with-background-pages", true),
		chromedp.Flag("disable-component-update", true),
	}, options)

	allocator, release := chromedp.NewExecAllocator(context.Background(), allocated...)
	driving, _ := chromedp.NewContext(allocator)
	if err := chromedp.Do(driving); err != nil {
		release()
		_ = os.RemoveAll(profile)
		return nil, fmt.Errorf("starting the browser: %w", err)
	}
	return &Browser{allocator: allocator, release: release, driving: driving, profile: profile}, nil
}

func (b *Browser) ProcessID() int {
	return chromedp.FromContext(b.driving).Browser.Process().Pid
}

func (b *Browser) Close() {
	b.releaseOnce.Do(func() {
		_ = chromedp.Cancel(b.driving)
		b.release()
		_ = os.RemoveAll(b.profile)
	})
}

func Shared(t testing.TB) *Browser {
	t.Helper()

	sharedOnce.Do(func() {
		sharedLaunch.Add(1)
		shared, sharedFailure = Launch()
	})
	if sharedFailure != nil {
		t.Fatalf("%v", sharedFailure)
	}
	return shared
}

func Launches() int {
	return int(allLaunches.Load())
}

func SharedLaunches() int {
	return int(sharedLaunch.Load())
}

func Run(m *testing.M) int {
	code := m.Run()
	if shared != nil {
		shared.Close()
	}
	return code
}

func Open(t *testing.T) *Page {
	t.Helper()
	return Shared(t).Open(t)
}

func (b *Browser) Open(t *testing.T) *Page {
	t.Helper()

	tab, releaseTab := chromedp.NewContext(b.driving, chromedp.WithNewBrowserContext())
	t.Cleanup(releaseTab)

	bounded, cancel := context.WithTimeout(tab, deadline)
	t.Cleanup(cancel)

	page := watching(t, bounded)
	page.Do(
		Sending(network.Enable, network.EnableParams{}),
		Sending(log.Enable, cdp.Empty{}),
	)
	return page
}
