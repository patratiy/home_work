package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// RunCmd runs a command + arguments (cmd) with environment variables from env.
func RunCmd(cmd []string, env Environment) int {
	if len(cmd) == 0 {
		fmt.Fprintln(os.Stderr, "missing command")
		return 2
	}
	// #nosec G204 -- envdir runs the caller's chosen executable and passes arguments directly.
	command := exec.Command(cmd[0], cmd[1:]...)
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	command.Env = childEnvironment(env)
	if err := command.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode()
		}
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func childEnvironment(env Environment) []string {
	result := make([]string, 0)
	replaced := make(map[string]bool, len(env))
	for name, value := range env {
		replaced[envKey(name)] = true
		if !value.NeedRemove {
			result = append(result, name+"="+value.Value)
		}
	}
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if !replaced[envKey(name)] {
			result = append(result, entry)
		}
	}
	return result
}

func envKey(name string) string {
	if runtime.GOOS == "windows" {
		return strings.ToUpper(name)
	}
	return name
}
