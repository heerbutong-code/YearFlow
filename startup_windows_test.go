package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStartupLink(t *testing.T) {
	// Never write into the real Startup directory in a test.
	dir := t.TempDir()
	target := filepath.Join(dir, "流年 YearFlow.exe")
	if err := os.WriteFile(target, []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	s := startupLink{filepath.Join(dir, startupFile), target}
	check := func(want bool) {
		t.Helper()
		if got, err := s.enabled(); err != nil || got != want {
			t.Fatalf("enabled=%v, want %v, err=%v", got, want, err)
		}
	}
	check(false)
	for _, want := range []bool{true, true, false, false, true} {
		if err := s.set(want); err != nil {
			t.Fatal(err)
		}
		check(want)
	}
	other := startupLink{s.file, filepath.Join(dir, "other.exe")}
	if err := os.WriteFile(other.exe, []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := other.set(false); err != nil {
		t.Fatal(err)
	}
	check(true)
	if err := other.set(true); err != nil {
		t.Fatal(err)
	}
	check(false)
	if err := other.set(false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(s.file); !os.IsNotExist(err) {
		t.Fatal("shortcut left behind")
	}
}

func TestStartupInvalidEntry(t *testing.T) {
	path := filepath.Join(t.TempDir(), startupFile)
	if err := os.WriteFile(path, []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := (startupLink{path, "demo.exe"}).set(true); err == nil {
		t.Fatal("replaced an unreadable shortcut")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "invalid" {
		t.Fatal("invalid file was modified")
	}
}
