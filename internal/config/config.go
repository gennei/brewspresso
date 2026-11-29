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

const EspressoYAML = `method: espresso
beans:
  weight: 18
  grind: fine
water:
  temperature: 93
espresso:
  yield_ratio: 2 # beverage weight / dry coffee weight
  duration: 30s
`

const AeroPressYAML = `method: aeropress
beans:
  weight: 17
  grind: medium
water:
  weight: 200
  temperature: 85
aeropress:
  prepare: 15s # pour, stir, then insert the plunger
  steep: 60s
  press: 30s
`

const (
	FourSix   = "4:6"
	Espresso  = "espresso"
	AeroPress = "aeropress"
)

func Template(method string) (string, error) {
	switch method {
	case FourSix:
		return DefaultYAML, nil
	case Espresso:
		return EspressoYAML, nil
	case AeroPress:
		return AeroPressYAML, nil
	default:
		return "", fmt.Errorf("method must be 4:6, espresso, or aeropress")
	}
}

type PourTiming struct {
	Interval *string `yaml:"interval"`
	Drawdown *string `yaml:"drawdown"`
}

func (t *PourTiming) Values() (interval, drawdown string) {
	interval, drawdown = "45s", "45s"
	if t != nil && t.Interval != nil {
		interval = *t.Interval
	}
	if t != nil && t.Drawdown != nil {
		drawdown = *t.Drawdown
	}
	return interval, drawdown
}

type Config struct {
	Method string `yaml:"method"`
	Beans  struct {
		Origin string  `yaml:"origin"`
		Roast  string  `yaml:"roast"`
		Weight float64 `yaml:"weight"`
		Grind  string  `yaml:"grind"`
	} `yaml:"beans"`
	Water struct {
		Ratio       *float64 `yaml:"ratio"`
		Weight      *float64 `yaml:"weight"`
		Temperature float64  `yaml:"temperature"`
	} `yaml:"water"`
	Profile struct {
		Balance  string `yaml:"balance"`
		Strength string `yaml:"strength"`
	} `yaml:"profile"`
	Dripper  string      `yaml:"dripper"`
	Timing   *PourTiming `yaml:"timing"`
	Espresso *struct {
		YieldRatio float64 `yaml:"yield_ratio"`
		Duration   string  `yaml:"duration"`
	} `yaml:"espresso"`
	AeroPress *struct {
		Prepare string `yaml:"prepare"`
		Steep   string `yaml:"steep"`
		Press   string `yaml:"press"`
	} `yaml:"aeropress"`
}

// Read accepts exactly one YAML document; typos and duplicate keys are errors.
func Read(r io.Reader) (Config, error) {
	var c Config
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
	if _, err := Template(c.Method); err != nil {
		return err
	}
	if !finiteRange(c.Beans.Weight, 1, 1000) {
		return fmt.Errorf("beans.weight must be 1–1000 g")
	}
	if !finiteRange(c.Water.Temperature, 1, 100) {
		return fmt.Errorf("water.temperature must be 1–100 °C")
	}
	if c.Method != FourSix && (c.Water.Ratio != nil || c.Profile.Balance != "" || c.Profile.Strength != "" || c.Dripper != "" || c.Timing != nil) {
		return fmt.Errorf("water.ratio, profile, dripper, and timing are only for method 4:6")
	}
	if c.Method != Espresso && c.Espresso != nil {
		return fmt.Errorf("espresso settings require method espresso")
	}
	if c.Method != AeroPress && (c.AeroPress != nil || c.Water.Weight != nil) {
		return fmt.Errorf("aeropress settings and water.weight require method aeropress")
	}
	switch c.Method {
	case Espresso:
		if c.Espresso == nil || !finiteRange(c.Espresso.YieldRatio, 0.5, 10) {
			return fmt.Errorf("espresso.yield_ratio must be 0.5–10 (beverage weight / dry coffee weight)")
		}
		return validateDuration("espresso.duration", c.Espresso.Duration, time.Millisecond, 10*time.Minute)
	case AeroPress:
		if c.Water.Weight == nil || !finiteRange(*c.Water.Weight, 1, 500) {
			return fmt.Errorf("water.weight must be 1–500 g for aeropress; follow the capacity of your brewer")
		}
		if c.AeroPress == nil {
			return fmt.Errorf("aeropress.prepare, aeropress.steep, and aeropress.press are required")
		}
		if err := validateDuration("aeropress.prepare", c.AeroPress.Prepare, time.Millisecond, 10*time.Minute); err != nil {
			return err
		}
		if err := validateDuration("aeropress.steep", c.AeroPress.Steep, time.Millisecond, 30*time.Minute); err != nil {
			return err
		}
		return validateDuration("aeropress.press", c.AeroPress.Press, time.Millisecond, 10*time.Minute)
	}
	if c.Water.Ratio == nil || !finiteRange(*c.Water.Ratio, 1, 100) {
		return fmt.Errorf("water.ratio must be 1–100")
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
	interval, drawdown := c.Timing.Values()
	if err := validateDuration("timing.interval", interval, time.Millisecond, 10*time.Minute); err != nil {
		return err
	}
	return validateDuration("timing.drawdown", drawdown, 0, 30*time.Minute)
}

func validateDuration(key, value string, min, max time.Duration) error {
	duration, err := time.ParseDuration(value)
	if err != nil || duration < min || duration > max {
		return fmt.Errorf("%s must be a duration from %s to %s (e.g. 30s)", key, min, max)
	}
	return nil
}
