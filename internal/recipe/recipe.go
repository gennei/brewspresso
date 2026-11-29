package recipe

import (
	"fmt"
	"math"
	"time"

	"brewspresso/internal/config"
)

type StepKind int

const (
	DripPour StepKind = iota + 1
	PullShot
	AeroPrepare
	AeroSteep
	AeroPressDown
)

// Weights use integer tenths of a gram so cumulative amounts remain exact.
type Step struct {
	Kind          StepKind
	Amount, Total int
	At            time.Duration
}
type Plan struct {
	Method      string
	Steps       []Step
	Total       int
	FinishAfter time.Duration
}

func Grams(tenths int) string { return fmt.Sprintf("%.1f", float64(tenths)/10) }

func (p Plan) FinishAt() time.Duration {
	return p.Steps[len(p.Steps)-1].At + p.FinishAfter
}

func (s Step) Instruction() string {
	switch s.Kind {
	case DripPour:
		return fmt.Sprintf("Pour %sg (累計目標: %sg)", Grams(s.Amount), Grams(s.Total))
	case PullShot:
		return fmt.Sprintf("ショット開始。カップの実測が %sg に達したらマシンを止める", Grams(s.Amount))
	case AeroPrepare:
		return fmt.Sprintf("%sg 注湯。軽くかき混ぜ、プランジャーを差し込む", Grams(s.Amount))
	case AeroSteep:
		return "蒸らす。プランジャーは押さずに待つ"
	case AeroPressDown:
		return "プレス開始。ゆっくり一定の力で押す"
	}
	return ""
}

func Build(c config.Config) (Plan, error) {
	if err := c.Validate(); err != nil {
		return Plan{}, err
	}
	switch c.Method {
	case config.Espresso:
		yield := int(math.Round(c.Beans.Weight * c.Espresso.YieldRatio * 10))
		duration, _ := time.ParseDuration(c.Espresso.Duration)
		return Plan{Method: c.Method, Steps: []Step{{Kind: PullShot, Amount: yield}}, Total: yield, FinishAfter: duration}, nil
	case config.AeroPress:
		water := int(math.Round(*c.Water.Weight * 10))
		prepare, _ := time.ParseDuration(c.AeroPress.Prepare)
		steep, _ := time.ParseDuration(c.AeroPress.Steep)
		press, _ := time.ParseDuration(c.AeroPress.Press)
		steps := []Step{
			{Kind: AeroPrepare, Amount: water, Total: water},
			{Kind: AeroSteep, Total: water, At: prepare},
			{Kind: AeroPressDown, Total: water, At: prepare + steep},
		}
		return Plan{Method: c.Method, Steps: steps, Total: water, FinishAfter: press}, nil
	}
	return buildFourSix(c)
}

func buildFourSix(c config.Config) (Plan, error) {
	total := int(math.Round(c.Beans.Weight * *c.Water.Ratio * 10))
	firstPhase := int(math.Round(float64(total) * 0.4))
	firstFraction := 0.5
	if c.Profile.Balance == "sweet" {
		firstFraction = 5.0 / 12
	}
	if c.Profile.Balance == "acidic" {
		firstFraction = 7.0 / 12
	}
	first := int(math.Round(float64(firstPhase) * firstFraction))
	amounts := []int{first, firstPhase - first}
	n := 3
	if c.Profile.Strength == "light" {
		n = 2
	}
	if c.Profile.Strength == "strong" {
		n = 4
	}
	rest := total - firstPhase
	// Distribute rounding residuals across the last phase (at most 0.1g apart).
	for j := 0; j < n; j++ {
		a := rest / n
		if j < rest%n {
			a++
		}
		amounts = append(amounts, a)
	}
	intervalValue, drawdownValue := c.Timing.Values()
	interval, _ := time.ParseDuration(intervalValue)
	drawdown, _ := time.ParseDuration(drawdownValue)
	p := Plan{Method: c.Method, Total: total, FinishAfter: drawdown}
	sum := 0
	for j, a := range amounts {
		if a <= 0 {
			return Plan{}, fmt.Errorf("recipe is too small for positive 0.1g pours")
		}
		sum += a
		p.Steps = append(p.Steps, Step{Kind: DripPour, Amount: a, Total: sum, At: time.Duration(j) * interval})
	}
	return p, nil
}
