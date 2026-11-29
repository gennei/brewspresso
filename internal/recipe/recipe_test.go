package recipe

import (
	"math"
	"strings"
	"testing"
	"time"

	"brewspresso/internal/config"
)

func TestDefault(t *testing.T) {
	c, _ := config.Read(strings.NewReader(config.DefaultYAML))
	p, err := Build(c)
	if err != nil {
		t.Fatal(err)
	}
	want := []int{500, 700, 600, 600, 600}
	sum := 0
	for i, x := range p.Steps {
		sum += want[i]
		if x.Amount != want[i] || x.Total != sum || x.At != time.Duration(i)*45*time.Second {
			t.Fatalf("pour %d: %+v", i, x)
		}
	}
	if p.Total != 3000 || p.FinishAfter != 45*time.Second {
		t.Fatalf("%+v", p)
	}
}

func TestProfilesAndRounding(t *testing.T) {
	for _, balance := range []string{"sweet", "balanced", "acidic"} {
		for strength, count := range map[string]int{"light": 4, "standard": 5, "strong": 6} {
			for _, weight := range []float64{1, 15, 18.3, 20, 27.77, 1000} {
				c, _ := config.Read(strings.NewReader(config.DefaultYAML))
				c.Profile.Balance, c.Profile.Strength, c.Beans.Weight = balance, strength, weight
				p, err := Build(c)
				if err != nil {
					t.Fatal(err)
				}
				if len(p.Steps) != count {
					t.Fatal("wrong pour count")
				}
				firstPhase := int(math.Round(float64(p.Total) * 0.4))
				if p.Steps[1].Total != firstPhase {
					t.Fatal("40% phase lost")
				}
				sum := 0
				for _, x := range p.Steps {
					sum += x.Amount
					if x.Amount <= 0 || x.Total != sum {
						t.Fatal("invalid cumulative amount")
					}
				}
				if sum != int(math.Round(weight*15*10)) || sum != p.Total {
					t.Fatal("water lost in rounding")
				}
				if balance == "sweet" && p.Steps[0].Amount >= p.Steps[1].Amount {
					t.Fatal("sweet balance")
				}
				if balance == "acidic" && p.Steps[0].Amount <= p.Steps[1].Amount {
					t.Fatal("acidic balance")
				}
			}
		}
	}
}

func TestEspressoYieldAndAeroPressSchedule(t *testing.T) {
	espresso, err := config.Read(strings.NewReader(strings.Replace(config.EspressoYAML, "yield_ratio: 2", "yield_ratio: 2.25", 1)))
	if err != nil {
		t.Fatal(err)
	}
	shot, err := Build(espresso)
	if err != nil || len(shot.Steps) != 1 || shot.Steps[0].Kind != PullShot || shot.Total != 405 || shot.FinishAt() != 30*time.Second {
		t.Fatalf("espresso: %+v, %v", shot, err)
	}
	aero, err := config.Read(strings.NewReader(strings.Replace(config.AeroPressYAML, "steep: 60s", "steep: 75s", 1)))
	if err != nil {
		t.Fatal(err)
	}
	press, err := Build(aero)
	if err != nil || len(press.Steps) != 3 || press.Total != 2000 || press.FinishAt() != 120*time.Second {
		t.Fatalf("aeropress: %+v, %v", press, err)
	}
	for i, want := range []Step{
		{Kind: AeroPrepare, Amount: 2000, Total: 2000},
		{Kind: AeroSteep, Total: 2000, At: 15 * time.Second},
		{Kind: AeroPressDown, Total: 2000, At: 90 * time.Second},
	} {
		if got := press.Steps[i]; got != want {
			t.Errorf("step %d: got %+v, want %+v", i, got, want)
		}
	}
}
