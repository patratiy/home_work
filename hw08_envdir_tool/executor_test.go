package main

import (
	"os"
	"testing"
)

func TestRunCmd(t *testing.T) {
	t.Setenv("ENVDIR_KEEP", "inherited")
	t.Setenv("ENVDIR_CHANGE", "old")
	t.Setenv("ENVDIR_REMOVE", "old")
	env := Environment{
		"ENVDIR_CHANGE": {Value: "new"},
		"ENVDIR_REMOVE": {NeedRemove: true},
		"ENVDIR_EMPTY":  {},
		"ENVDIR_HELPER": {Value: "1"},
	}
	cmd := []string{os.Args[0], "-test.run=^TestChildEnvironment$", "--", "two words"}
	if code := RunCmd(cmd, env); code != 37 {
		t.Fatalf("exit code = %d, want 37", code)
	}
	if os.Getenv("ENVDIR_CHANGE") != "old" || os.Getenv("ENVDIR_REMOVE") != "old" {
		t.Error("command modified the parent environment")
	}
}

func TestChildEnvironment(t *testing.T) {
	if os.Getenv("ENVDIR_HELPER") != "1" {
		return
	}
	for name, want := range map[string]string{"ENVDIR_KEEP": "inherited", "ENVDIR_CHANGE": "new", "ENVDIR_EMPTY": ""} {
		if got, ok := os.LookupEnv(name); !ok || got != want {
			t.Fatalf("%s = %q (present: %t), want %q", name, got, ok, want)
		}
	}
	if _, ok := os.LookupEnv("ENVDIR_REMOVE"); ok {
		t.Fatal("ENVDIR_REMOVE is still present")
	}
	if got := os.Args[len(os.Args)-1]; got != "two words" {
		t.Fatalf("last argument = %q", got)
	}
	os.Exit(37)
}
