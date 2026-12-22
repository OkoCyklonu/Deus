package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config is what Deus remembers between runs.
type Config struct {
	Scale int `json:"scale"`
	// FloorUp: how far above the bottom of the usable screen the cat sits (DIP).
	FloorUp float64 `json:"floor_up"`
	// X: last horizontal window position (DIP); -1 = not set.
	X float64 `json:"x"`
	// Pace: how often the cat changes what it does, index into paces.
	Pace int `json:"pace"`
	// NewYear: the last New Year the cat has seen fireworks for.
	NewYear int `json:"new_year,omitempty"`
	// Seen: when somebody last touched the computer (Unix time), see powitanie.go.
	Seen int64 `json:"seen,omitempty"`
	// Places: where the cat was put with the mouse lately, see miejsce.go.
	Places []float64 `json:"places,omitempty"`
	// NoWater: the reminder to drink is switched off, see woda.go.
	NoWater bool `json:"no_water,omitempty"`
}

func configPath() string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "Deus", "config.json")
}

func loadConfig() Config {
	c := Config{Scale: 2, FloorUp: 0, X: -1, Pace: paceNormal}
	p := configPath()
	if p == "" {
		return c
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return c
	}
	_ = json.Unmarshal(b, &c)
	if c.Scale < 1 || c.Scale > 4 {
		c.Scale = 2
	}
	if c.Pace < 0 || c.Pace >= len(paces) {
		c.Pace = paceNormal
	}
	if c.FloorUp < 0 {
		c.FloorUp = 0
	}
	return c
}

func saveConfig(c Config) {
	p := configPath()
	if p == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	b, _ := json.MarshalIndent(c, "", "  ")
	// a new file takes the place of the old one, so a computer that goes off in the middle of
	// writing does not leave half of it
	if os.WriteFile(p+".new", b, 0o644) != nil || os.Rename(p+".new", p) != nil {
		_ = os.Remove(p + ".new")
	}
}
