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

func TestAnimatedMethodTimelines(t *testing.T) {
	for _, tc := range []struct {
		method string
		finish time.Duration
		lines  []string
	}{
		{config.Espresso, 30 * time.Second, []string{"brewspresso / ESPRESSO", "[00:00] ショット開始", "抽出量の目標 36.0g", "カップの実測", "~~~~~~~~~"}},
		{config.AeroPress, 105 * time.Second, []string{"brewspresso / AEROPRESS", "[00:15] 蒸らす", "[01:15] プレス開始", "プレス時間の目安", "      =======\n         ||", "      '====='\n", "~~~~~~~~~"}},
	} {
		t.Run(tc.method, func(t *testing.T) {
			preset, err := config.Template(tc.method)
			if err != nil {
				t.Fatal(err)
			}
			c, err := config.Read(strings.NewReader(preset))
			if err != nil {
				t.Fatal(err)
			}
			p, err := recipe.Build(c)
			if err != nil {
				t.Fatal(err)
			}
			start := time.Unix(0, 0)
			clock := &fakeClock{now: start}
			var out bytes.Buffer
			if err := Run(context.Background(), p, Options{Animate: true, Out: &out, Clock: clock}); err != nil {
				t.Fatal(err)
			}
			for _, line := range tc.lines {
				if !strings.Contains(out.String(), line) {
					t.Errorf("missing %q", line)
				}
			}
			_, history, ok := strings.Cut(out.String(), "\x1b[?1049l\x1b[?25h")
			if !ok || strings.Count(history, "] ") != len(p.Steps) {
				t.Errorf("missing step history on exit: %q", history)
			}
			if clock.now.Sub(start) != tc.finish {
				t.Errorf("finished at %s, want %s", clock.now.Sub(start), tc.finish)
			}
		})
	}
}
