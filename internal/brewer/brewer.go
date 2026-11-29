package brewer

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"time"

	"brewspresso/internal/config"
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
	Manual  bool
	Animate bool
	In      io.Reader
	Out     io.Writer
	Clock   Clock
}

// Run reports target amounts, not measurements from a scale.
func Run(ctx context.Context, p recipe.Plan, o Options) error {
	if len(p.Steps) == 0 {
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
	var display *dripDisplay
	if o.Animate {
		display = openDripDisplay(o.Out, p.Method)
		defer display.close()
	}
	start := o.Clock.Now()
	var stepStarted time.Time
	var current recipe.Step
	var previousTotal int
	wait := func(deadline time.Time, label string, manual bool) error {
		if manual && display == nil {
			fmt.Fprintf(o.Out, "%s — Enterで進行\n", label)
		}
		for {
			if err := ctx.Err(); err != nil {
				return err
			}
			now := o.Clock.Now()
			remaining := deadline.Sub(now)
			if !manual && remaining <= 0 {
				if display == nil {
					fmt.Fprintln(o.Out)
				}
				return nil
			}
			var target string
			if p.Method == config.Espresso {
				target = fmt.Sprintf("抽出量の目標 %sg", recipe.Grams(p.Total))
			} else {
				target = fmt.Sprintf("累計目標 %sg / %sg", recipe.Grams(current.Total), recipe.Grams(p.Total))
			}
			status := fmt.Sprintf("[%s] %s | %s", Stamp(now.Sub(start)), target, label)
			switch {
			case !manual:
				status += fmt.Sprintf(" あと %.1f秒", remaining.Seconds())
			case display != nil:
				status += " — Enterで進行"
			}
			if display != nil {
				var age time.Duration
				if current.Kind != 0 {
					age = max(0, now.Sub(stepStarted))
				}
				var volume float64
				switch current.Kind {
				case recipe.DripPour:
					filled := float64(previousTotal) + float64(current.Amount)*min(age.Seconds()/4, 1)
					volume = filled / float64(p.Total)
				case recipe.PullShot, recipe.AeroPressDown:
					volume = min(float64(age)/float64(p.FinishAfter), 1)
				}
				display.draw(current.Kind, age, volume, status)
			} else if manual {
				fmt.Fprint(o.Out, "\r", status)
			} else {
				fmt.Fprint(o.Out, "\r", status, "   ")
			}
			d := 250 * time.Millisecond
			if !manual && remaining < d {
				d = remaining
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case err := <-lines:
				if display == nil {
					fmt.Fprintln(o.Out)
				}
				if err != nil {
					return fmt.Errorf("manual input ended before completion: %w", err)
				}
				return nil
			case <-o.Clock.After(d):
			}
		}
	}
	for j, step := range p.Steps {
		if err := ctx.Err(); err != nil {
			return err
		}
		if o.Manual || j > 0 {
			label := step.Instruction()
			if step.Kind == recipe.DripPour {
				label = fmt.Sprintf("注湯 %d/%d: %sg → 累計 %sg", j+1, len(p.Steps), recipe.Grams(step.Amount), recipe.Grams(step.Total))
			} else if j > 0 {
				label = "次: " + label
			}
			if err := wait(start.Add(step.At), label, o.Manual); err != nil {
				return err
			}
		}
		stepStarted = o.Clock.Now()
		if j == 0 {
			start = stepStarted
		}
		previousTotal, current = current.Total, step
		line := fmt.Sprintf("[%s] %s", Stamp(stepStarted.Sub(start)), step.Instruction())
		if display == nil {
			fmt.Fprint(o.Out, "\r", line, "                    \n")
		} else {
			display.history = append(display.history, line)
		}
	}
	label, finish := completion(p.Method, o.Manual)
	// The final phase starts at the actual prompt, even after a delayed wakeup.
	if err := wait(stepStarted.Add(p.FinishAfter), label, o.Manual); err != nil {
		return err
	}
	if display != nil {
		display.close()
	}
	fmt.Fprintln(o.Out, finish)
	return nil
}

func completion(method string, manual bool) (label, message string) {
	switch method {
	case config.Espresso:
		if manual {
			return "目標量に達したらマシンを止めて完了", "☕ ショットのガイドを終了しました。"
		}
		return "抽出時間の目安", "☕ 設定した抽出時間に達しました。カップの実測で抽出量を確認してください。"
	case config.AeroPress:
		if manual {
			return "押し終えたら完了", "☕ プレス完了。Deployment successful!"
		}
		return "プレス時間の目安", "☕ 設定したプレス時間に達しました。プレスの状態を確認してください。"
	default:
		if manual {
			return "湯落ち待ち", "☕ 湯落ち確認済み。Deployment successful!"
		}
		return "湯落ち待ち", "☕ 設定した待機時間が終了しました。湯落ちを目視で確認してください。"
	}
}
