package config

import (
	"fmt"
	"io"
	"math"
	"time"

	"gopkg.in/yaml.v2"
)

const DefaultYAML = `# Coffee as Code — weights in grams, temperature in Celsius
method: "4:6"
beans:
  origin: Ethiopia
  roast: light
  weight: 20
  grind: coarse
water:
  ratio: 15
  temperature: 92
profile:
  balance: sweet # sweet | balanced | acidic
  strength: standard # light | standard | strong
dripper: V60
timing:
  interval: 45s
  drawdown: 45s # estimated waiting time after the final pour
`

type Config struct {
	Method string `yaml:"method"`
	Beans  struct {
		Origin string  `yaml:"origin"`
		Roast  string  `yaml:"roast"`
		Weight float64 `yaml:"weight"`
		Grind  string  `yaml:"grind"`
	} `yaml:"beans"`
	Water struct {
		Ratio       float64 `yaml:"ratio"`
		Temperature float64 `yaml:"temperature"`
	} `yaml:"water"`
	Profile struct {
		Balance  string `yaml:"balance"`
		Strength string `yaml:"strength"`
	} `yaml:"profile"`
	Dripper string `yaml:"dripper"`
	Timing  struct {
		Interval string `yaml:"interval"`
		Drawdown string `yaml:"drawdown"`
	} `yaml:"timing"`
}

// Read accepts exactly one YAML document; typos and duplicate keys are errors.
// Only timing is optional for compatibility with the original recipe.
func Read(r io.Reader) (Config, error) {
	var c Config
	c.Timing.Interval, c.Timing.Drawdown = "45s", "45s"
	d := yaml.NewDecoder(r)
	d.SetStrict(true)
	if err := d.Decode(&c); err != nil {
		return c, fmt.Errorf("read YAML: %w", err)
	}
	var extra interface{}
	if err := d.Decode(&extra); err != io.EOF {
		if err != nil {
			return c, fmt.Errorf("read YAML: %w", err)
		}
		return c, fmt.Errorf("use exactly one YAML document")
	}
	return c, c.Validate()
}

func finiteRange(v, lo, hi float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= lo && v <= hi
}

func (c Config) Validate() error {
	if c.Method != "4:6" {
		return fmt.Errorf("method must be \"4:6\"")
	}
	if !finiteRange(c.Beans.Weight, 1, 1000) {
		return fmt.Errorf("beans.weight must be 1–1000 g")
	}
	if !finiteRange(c.Water.Ratio, 1, 100) {
		return fmt.Errorf("water.ratio must be 1–100")
	}
	if !finiteRange(c.Water.Temperature, 1, 100) {
		return fmt.Errorf("water.temperature must be 1–100 °C")
	}
	switch c.Profile.Balance {
	case "sweet", "balanced", "acidic":
	default:
		return fmt.Errorf("profile.balance must be sweet, balanced, or acidic")
	}
	switch c.Profile.Strength {
	case "light", "standard", "strong":
	default:
		return fmt.Errorf("profile.strength must be light, standard, or strong")
	}
	i, err := time.ParseDuration(c.Timing.Interval)
	if err != nil || i < time.Millisecond || i > 10*time.Minute {
		return fmt.Errorf("timing.interval must be a duration from 1ms to 10m (e.g. 45s)")
	}
	d, err := time.ParseDuration(c.Timing.Drawdown)
	if err != nil || d < 0 || d > 30*time.Minute {
		return fmt.Errorf("timing.drawdown must be a duration from 0s to 30m")
	}
	return nil
}
