package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadDir(t *testing.T) {
	dir := t.TempDir()
	long := strings.Repeat("x", 70000)
	cases := []struct {
		name, contents string
		want           EnvValue
	}{
		{"REMOVE", "", EnvValue{NeedRemove: true}},
		{"EMPTY", "\nignored", EnvValue{}},
		{"BLANK", " \t\r\n", EnvValue{}},
		{"VALUE", "  a\x00b\x00 \t\nignored", EnvValue{Value: "  a\nb\n"}},
		{"LONG", long, EnvValue{Value: long}},
	}
	for _, tc := range cases {
		if err := os.WriteFile(filepath.Join(dir, tc.name), []byte(tc.contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "BAD=NAME"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "nested"), 0o700); err != nil {
		t.Fatal(err)
	}
	got, err := ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(cases) {
		t.Errorf("got %d variables, want %d", len(got), len(cases))
	}
	for _, tc := range cases {
		if value, ok := got[tc.name]; !ok || value != tc.want {
			t.Errorf("unexpected value for %s (present: %t)", tc.name, ok)
		}
	}
	if _, err := ReadDir(filepath.Join(dir, "missing")); err == nil {
		t.Error("expected an error for a missing directory")
	}
}
