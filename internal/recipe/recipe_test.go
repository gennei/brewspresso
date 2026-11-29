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
	for i, x := range p.Pours {
		sum += want[i]
		if x.Amount != want[i] || x.Total != sum || x.At != time.Duration(i)*45*time.Second {
			t.Fatalf("pour %d: %+v", i, x)
		}
	}
	if p.Total != 3000 || p.Drawdown != 45*time.Second {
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
				if len(p.Pours) != count {
					t.Fatal("wrong pour count")
				}
				firstPhase := int(math.Round(float64(p.Total) * 0.4))
				if p.Pours[1].Total != firstPhase {
					t.Fatal("40% phase lost")
				}
				sum := 0
				for _, x := range p.Pours {
					sum += x.Amount
					if x.Amount <= 0 || x.Total != sum {
						t.Fatal("invalid cumulative amount")
					}
				}
				if sum != int(math.Round(weight*15*10)) || sum != p.Total {
					t.Fatal("water lost in rounding")
				}
				if balance == "sweet" && p.Pours[0].Amount >= p.Pours[1].Amount {
					t.Fatal("sweet balance")
				}
				if balance == "acidic" && p.Pours[0].Amount <= p.Pours[1].Amount {
					t.Fatal("acidic balance")
				}
			}
		}
	}
}
