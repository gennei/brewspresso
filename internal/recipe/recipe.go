package recipe

import (
	"fmt"
	"math"
	"time"

	"brewspresso/internal/config"
)

// Weights use integer tenths of a gram so cumulative amounts remain exact.
type Pour struct {
	Amount, Total int
	At            time.Duration
}
type Plan struct {
	Pours    []Pour
	Total    int
	Drawdown time.Duration
}

func Grams(tenths int) string { return fmt.Sprintf("%.1f", float64(tenths)/10) }

func Build(c config.Config) (Plan, error) {
	if err := c.Validate(); err != nil {
		return Plan{}, err
	}
	total := int(math.Round(c.Beans.Weight * c.Water.Ratio * 10))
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
	interval, _ := time.ParseDuration(c.Timing.Interval)
	drawdown, _ := time.ParseDuration(c.Timing.Drawdown)
	p := Plan{Total: total, Drawdown: drawdown}
	sum := 0
	for j, a := range amounts {
		if a <= 0 {
			return Plan{}, fmt.Errorf("recipe is too small for positive 0.1g pours")
		}
		sum += a
		p.Pours = append(p.Pours, Pour{a, sum, time.Duration(j) * interval})
	}
	return p, nil
}
