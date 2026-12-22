package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "prefs", "settings.json")
	defaults := settings{Scale: 100, Opacity: 100, Plan: standard}
	if loadSettings(path) != defaults {
		t.Fatal("defaults")
	}
	want := settings{Position: &point{-1400, 200}, Scale: 125, Opacity: 85, Plan: plans[2], Light: true, Seconds: true}
	if err := want.save(path); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(loadSettings(path), want) {
		t.Fatal("roundtrip")
	}
	for _, s := range []string{"{bad", `{"Opacity":0,"Scale":3000,"Plan":{"Work":999}}`} {
		if err := os.WriteFile(path, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
		if loadSettings(path) != defaults {
			t.Fatal("invalid settings", s)
		}
	}
}
