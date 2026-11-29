package config

import (
	"strings"
	"testing"
)

func TestRead(t *testing.T) {
	c, err := Read(strings.NewReader(DefaultYAML))
	if err != nil || c.Beans.Weight != 20 {
		t.Fatalf("%+v: %v", c, err)
	}
	legacy := strings.Split(DefaultYAML, "timing:")[0]
	c, err = Read(strings.NewReader(legacy))
	if err != nil || c.Timing.Interval != "45s" {
		t.Fatalf("legacy recipe: %+v: %v", c, err)
	}
}

func TestRejectInvalid(t *testing.T) {
	cases := map[string]string{
		"empty": "", "null": "null", "unknown": DefaultYAML + "typo: true\n",
		"duplicate": DefaultYAML + "method: other\n", "multidoc": DefaultYAML + "---\nmethod: other\n",
		"syntax": "beans: [", "method": strings.Replace(DefaultYAML, "4:6", "espresso", 1),
		"weight":      strings.Replace(DefaultYAML, "weight: 20", "weight: 0", 1),
		"nan":         strings.Replace(DefaultYAML, "weight: 20", "weight: .nan", 1),
		"infinity":    strings.Replace(DefaultYAML, "ratio: 15", "ratio: .inf", 1),
		"temp":        strings.Replace(DefaultYAML, "temperature: 92", "temperature: 101", 1),
		"balance":     strings.Replace(DefaultYAML, "balance: sweet", "balance: sweets", 1),
		"strength":    strings.Replace(DefaultYAML, "strength: standard", "strength: extra", 1),
		"interval":    strings.Replace(DefaultYAML, "interval: 45s", "interval: 0s", 1),
		"drawdown":    strings.Replace(DefaultYAML, "drawdown: 45s", "drawdown: -1s", 1),
		"nested typo": strings.Replace(DefaultYAML, "weight:", "wieght:", 1),
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Read(strings.NewReader(input)); err == nil {
				t.Fatal("accepted invalid YAML")
			}
		})
	}
}
