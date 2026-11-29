package brewer

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"time"

	"brewspresso/internal/recipe"
)

type Clock interface {
	Now() time.Time
	After(time.Duration) <-chan time.Time
}
type RealClock struct{}

func (RealClock) Now() time.Time                         { return time.Now() }
func (RealClock) After(d time.Duration) <-chan time.Time { return time.After(d) }

func Stamp(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	s := int(d.Seconds())
	return fmt.Sprintf("%02d:%02d", s/60, s%60)
}

type Options struct {
	Manual bool
	In     io.Reader
	Out    io.Writer
	Clock  Clock
}

// Run reports target amounts, not measurements from a scale.
func Run(ctx context.Context, p recipe.Plan, o Options) error {
	if len(p.Pours) == 0 {
		return fmt.Errorf("empty brew plan")
	}
	if o.Clock == nil {
		o.Clock = RealClock{}
	}
	if o.Out == nil {
		o.Out = io.Discard
	}
	var lines <-chan error
	if o.Manual {
		if o.In == nil {
			return fmt.Errorf("manual mode requires input")
		}
		ch := make(chan error)
		lines = ch
		readCtx, cancel := context.WithCancel(ctx)
		defer cancel()
		go func() {
			s := bufio.NewScanner(o.In)
			for s.Scan() {
				select {
				case ch <- nil:
				case <-readCtx.Done():
					return
				}
			}
			err := s.Err()
			if err == nil {
				err = io.EOF
			}
			select {
			case ch <- err:
			case <-readCtx.Done():
			}
		}()
	}
	start := o.Clock.Now()
	total := 0
	wait := func(deadline time.Time, label string, manual bool) error {
		if manual {
			fmt.Fprintf(o.Out, "%s — Enterで進行\n", label)
		}
		for {
			if err := ctx.Err(); err != nil {
				return err
			}
			now := o.Clock.Now()
			remaining := deadline.Sub(now)
			if !manual && remaining <= 0 {
				fmt.Fprintln(o.Out)
				return nil
			}
			fmt.Fprintf(o.Out, "\r[%s] 累計目標 %sg / %sg | %s", Stamp(now.Sub(start)), recipe.Grams(total), recipe.Grams(p.Total), label)
			if !manual {
				fmt.Fprintf(o.Out, " あと %.1f秒   ", remaining.Seconds())
			}
			d := 250 * time.Millisecond
			if !manual && remaining < d {
				d = remaining
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case err := <-lines:
				fmt.Fprintln(o.Out)
				if err != nil {
					return fmt.Errorf("manual input ended before completion: %w", err)
				}
				return nil
			case <-o.Clock.After(d):
			}
		}
	}
	for j, pour := range p.Pours {
		if err := ctx.Err(); err != nil {
			return err
		}
		if o.Manual || j > 0 {
			if err := wait(start.Add(pour.At), fmt.Sprintf("注湯 %d/%d: %sg → 累計 %sg", j+1, len(p.Pours), recipe.Grams(pour.Amount), recipe.Grams(pour.Total)), o.Manual); err != nil {
				return err
			}
		}
		// In manual mode elapsed time starts when the first pour is confirmed.
		if j == 0 {
			start = o.Clock.Now()
		}
		total = pour.Total
		fmt.Fprintf(o.Out, "\r[%s] Pour %sg (累計目標: %sg)                    \n", Stamp(o.Clock.Now().Sub(start)), recipe.Grams(pour.Amount), recipe.Grams(total))
	}
	// Drawdown starts at the actual final prompt, even after a delayed wakeup.
	if err := wait(o.Clock.Now().Add(p.Drawdown), "湯落ち待ち", o.Manual); err != nil {
		return err
	}
	if o.Manual {
		fmt.Fprintln(o.Out, "☕ 湯落ち確認済み。Deployment successful!")
	} else {
		fmt.Fprintln(o.Out, "☕ 設定した待機時間が終了しました。湯落ちを目視で確認してください。")
	}
	return nil
}
