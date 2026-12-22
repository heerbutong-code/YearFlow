package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
)

type point struct{ X, Y int32 }

type settings struct {
	Position             *point
	Light, Seconds, Mute bool
	Scale, Opacity       int
	Plan                 schedule
}

var plans = []schedule{{15, 3, 10}, standard, {45, 10, 20}, {50, 10, 30}}
var scales = []int{80, 100, 125, 150, 200}
var opacities = []int{50, 70, 85, 100}

func settingsFile() string {
	root := os.Getenv("LOCALAPPDATA")
	if root == "" {
		return ""
	}
	return filepath.Join(root, "YearFlow", "settings.json")
}

func loadSettings(path string) settings {
	var s settings
	if data, err := os.ReadFile(path); err == nil {
		if json.Unmarshal(data, &s) != nil {
			s = settings{}
		}
	}
	if !slices.Contains(scales, s.Scale) {
		s.Scale = 100
	}
	if !slices.Contains(opacities, s.Opacity) {
		s.Opacity = 100
	}
	if !slices.Contains(plans, s.Plan) {
		s.Plan = standard
	}
	return s
}

func (s settings) save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err = os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
