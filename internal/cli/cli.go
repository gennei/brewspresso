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
  plan    Print pour weights, cumulative targets, and schedule
  deploy  Start real-time brewing timer; --manual advances with Enter
Options after the command:
  --config PATH   Recipe path (default: brewspresso.yml)
  --manual        Manual progression (deploy only)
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
	manual := false
	if cmd == "deploy" {
		fs.BoolVar(&manual, "manual", false, "advance each pour and final drawdown with Enter")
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
		f, err := os.OpenFile(*path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if err != nil {
			return fail(err)
		}
		_, err = io.WriteString(f, config.DefaultYAML)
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
	fmt.Fprintf(out, "4:6 | Beans: %gg | Water: %sg / %g°C | %s / %s\n", c.Beans.Weight, recipe.Grams(p.Total), c.Water.Temperature, c.Profile.Balance, c.Profile.Strength)
	if cmd == "verify" {
		fmt.Fprintln(out, "Recipe verified.")
		return 0
	}
	if cmd == "plan" {
		fmt.Fprintln(out, "START    POUR(g)  TOTAL(g)")
		for _, x := range p.Pours {
			fmt.Fprintf(out, "%s  %7s  %8s\n", brewer.Stamp(x.At), recipe.Grams(x.Amount), recipe.Grams(x.Total))
		}
		fmt.Fprintf(out, "Interval: %s | Drawdown: %s | Estimated finish: %s\n", c.Timing.Interval, c.Timing.Drawdown, brewer.Stamp(p.Pours[len(p.Pours)-1].At+p.Drawdown))
		return 0
	}
	fmt.Fprintln(out, "スケールを0gにしてください。表示は目標値です。Ctrl+Cで中止。")
	err = brewer.Run(ctx, p, brewer.Options{Manual: manual, In: in, Out: out})
	if errors.Is(err, context.Canceled) {
		fmt.Fprintln(stderr, "\n抽出ガイドを中止しました。")
		return 130
	}
	if err != nil {
		return fail(err)
	}
	return 0
}
