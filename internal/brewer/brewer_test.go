package brewer

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"brewspresso/internal/config"
	"brewspresso/internal/recipe"
)

type fakeClock struct{ now time.Time }

func (f *fakeClock) Now() time.Time { return f.now }
func (f *fakeClock) After(d time.Duration) <-chan time.Time {
	f.now = f.now.Add(d)
	ch := make(chan time.Time, 1)
	ch <- f.now
	return ch
}

func defaultPlan(t *testing.T) recipe.Plan {
	t.Helper()
	c, err := config.Read(strings.NewReader(config.DefaultYAML))
	if err != nil {
		t.Fatal(err)
	}
	p, err := recipe.Build(c)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestAutomaticTimeline(t *testing.T) {
	p := defaultPlan(t)
	clock := &fakeClock{now: time.Unix(0, 0)}
	var out bytes.Buffer
	if err := Run(context.Background(), p, Options{Out: &out, Clock: clock}); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"[00:00] Pour 50.0g", "[00:45] Pour 70.0g", "[01:30] Pour 60.0g", "[02:15] Pour 60.0g", "[03:00] Pour 60.0g", "累計目標: 300.0g", "あと 45.0秒"} {
		if !strings.Contains(out.String(), s) {
			t.Errorf("missing %q", s)
		}
	}
	if clock.now.Sub(time.Unix(0, 0)) != 225*time.Second {
		t.Fatal("incorrect drawdown deadline")
	}
}

func TestManualAndEOF(t *testing.T) {
	for _, tc := range []struct {
		input string
		eof   bool
	}{{"\n\n\n\n\n\n", false}, {"\n\n", true}, {"", true}} {
		var out bytes.Buffer
		err := Run(context.Background(), defaultPlan(t), Options{Manual: true, In: strings.NewReader(tc.input), Out: &out})
		if tc.eof {
			if !errors.Is(err, io.EOF) || strings.Contains(out.String(), "successful") {
				t.Fatalf("expected incomplete brew: %v", err)
			}
		} else {
			if err != nil || strings.Count(out.String(), "] Pour ") != 5 || !strings.Contains(out.String(), "Deployment successful") {
				t.Fatalf("%v\n%s", err, out.String())
			}
		}
	}
}

func TestCancelDuringWait(t *testing.T) {
	for _, manual := range []bool{false, true} {
		ctx, cancel := context.WithCancel(context.Background())
		r, w := io.Pipe()
		done := make(chan error, 1)
		go func() { done <- Run(ctx, defaultPlan(t), Options{Manual: manual, In: r}) }()
		time.AfterFunc(10*time.Millisecond, cancel)
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
		case <-time.After(time.Second):
			t.Fatal("cancellation blocked")
		}
		r.Close()
		w.Close()
		cancel()
	}
}
