package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"brewspresso/internal/brewer"
	"brewspresso/internal/config"
	"brewspresso/internal/recipe"
)

const Usage = `brewspresso — A declarative coffee deployment tool.
Usage: brewspresso <init|verify|plan|deploy> [options]
  init    Create brewspresso.yml (never overwrites an existing file)
  verify  Validate YAML and recipe
  plan    Print brewing steps, target weights, and schedule
  deploy  Start the brew guide; --manual advances with Enter
Options after the command:
  --config PATH   Recipe path (default: brewspresso.yml)
  --method NAME   4:6, espresso, or aeropress (init only; default: 4:6)
  --manual        Manual progression (deploy only)
  --animate       Show the brewing animation in the terminal (deploy only)
  --help          Command help
`

func Run(ctx context.Context, args []string, in io.Reader, out, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprint(out, Usage)
		return 0
	}
	cmd := args[0]
	switch cmd {
	case "init", "verify", "plan", "deploy":
	default:
		fmt.Fprintf(stderr, "unknown command: %s\n%s", cmd, Usage)
		return 2
	}
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
	path := fs.String("config", "brewspresso.yml", "YAML recipe path")
	method := config.FourSix
	if cmd == "init" {
		fs.StringVar(&method, "method", config.FourSix, "4:6, espresso, or aeropress")
	}
	manual := false
	animate := false
	if cmd == "deploy" {
		fs.BoolVar(&manual, "manual", false, "advance each brewing step with Enter")
		fs.BoolVar(&animate, "animate", false, "show the brewing animation in the terminal")
	}
	if err := fs.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "unexpected positional arguments")
		return 2
	}
	fail := func(err error) int { fmt.Fprintf(stderr, "error: %v\n", err); return 1 }
	if cmd == "init" {
		template, err := config.Template(method)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 2
		}
		f, err := os.OpenFile(*path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if err != nil {
			return fail(err)
		}
		_, err = io.WriteString(f, template)
		closeErr := f.Close()
		if err != nil {
			return fail(err)
		}
		if closeErr != nil {
			return fail(closeErr)
		}
		fmt.Fprintf(out, "Created %s\n", *path)
		return 0
	}
	f, err := os.Open(*path)
	if err != nil {
		return fail(err)
	}
	c, err := config.Read(f)
	f.Close()
	if err != nil {
		return fail(err)
	}
	p, err := recipe.Build(c)
	if err != nil {
		return fail(err)
	}
	switch c.Method {
	case config.Espresso:
		fmt.Fprintf(out, "Espresso | Beans: %gg | Yield: %sg (1:%g) | Temperature: %g°C\n", c.Beans.Weight, recipe.Grams(p.Total), c.Espresso.YieldRatio, c.Water.Temperature)
	case config.AeroPress:
		fmt.Fprintf(out, "AeroPress | Beans: %gg | Water: %sg / %g°C\n", c.Beans.Weight, recipe.Grams(p.Total), c.Water.Temperature)
	default:
		fmt.Fprintf(out, "4:6 | Beans: %gg | Water: %sg / %g°C | %s / %s\n", c.Beans.Weight, recipe.Grams(p.Total), c.Water.Temperature, c.Profile.Balance, c.Profile.Strength)
	}
	if cmd == "verify" {
		fmt.Fprintln(out, "Recipe verified.")
		return 0
	}
	if cmd == "plan" {
		if c.Method == config.FourSix {
			fmt.Fprintln(out, "START    POUR(g)  TOTAL(g)")
			for _, step := range p.Steps {
				fmt.Fprintf(out, "%s  %7s  %8s\n", brewer.Stamp(step.At), recipe.Grams(step.Amount), recipe.Grams(step.Total))
			}
			interval, drawdown := c.Timing.Values()
			fmt.Fprintf(out, "Interval: %s | Drawdown: %s | Estimated finish: %s\n", interval, drawdown, brewer.Stamp(p.FinishAt()))
		} else {
			for _, step := range p.Steps {
				fmt.Fprintf(out, "%s  %s\n", brewer.Stamp(step.At), step.Instruction())
			}
			fmt.Fprintf(out, "%s  終了の目安\n", brewer.Stamp(p.FinishAt()))
		}
		return 0
	}
	switch c.Method {
	case config.Espresso:
		fmt.Fprintln(out, "カップを載せてスケールを0gにしてください。マシンの開始・停止は手元で行います。Ctrl+Cでガイドを中止。")
	case config.AeroPress:
		fmt.Fprintln(out, "フィルターを付けた本体を丈夫なカップに正立させ、粉を入れてください。器具の容量以内で使用してください。Ctrl+Cで中止。")
	default:
		fmt.Fprintln(out, "スケールを0gにしてください。表示は目標値です。Ctrl+Cで中止。")
	}
	err = brewer.Run(ctx, p, brewer.Options{Manual: manual, Animate: animate && canAnimate(out), In: in, Out: out})
	if errors.Is(err, context.Canceled) {
		fmt.Fprintln(stderr, "\n抽出ガイドを中止しました。")
		return 130
	}
	if err != nil {
		return fail(err)
	}
	return 0
}

func canAnimate(out io.Writer) bool {
	term := os.Getenv("TERM")
	if term == "" || term == "dumb" {
		return false
	}
	f, ok := out.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
