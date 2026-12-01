package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCopy(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source")
	const contents = "0123456789"
	if err := os.WriteFile(source, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		offset int64
		limit  int64
		want   string
	}{
		{name: "whole file", want: contents},
		{name: "offset without limit", offset: 4, want: "456789"},
		{name: "limit", limit: 3, want: "012"},
		{name: "offset and limit", offset: 2, limit: 3, want: "234"},
		{name: "limit past EOF", offset: 8, limit: 100, want: "89"},
		{name: "offset at EOF", offset: 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := filepath.Join(t.TempDir(), "target")
			if err := os.WriteFile(target, []byte("old destination content"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := Copy(source, target, tt.offset, tt.limit); err != nil {
				t.Fatal(err)
			}
			checkContents(t, target, tt.want)
		})
	}
}

func TestCopyErrors(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source")
	target := filepath.Join(dir, "target")
	const contents = "abc"
	if err := os.WriteFile(source, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		from   string
		to     string
		offset int64
		limit  int64
		want   error
	}{
		{name: "offset past EOF", from: source, to: target, offset: 4, want: ErrOffsetExceedsFileSize},
		{name: "negative offset", from: source, to: target, offset: -1, want: ErrNegativeOffset},
		{name: "negative limit", from: source, to: target, limit: -1, want: ErrNegativeLimit},
		{name: "directory", from: dir, to: target, want: ErrUnsupportedFile},
		{name: "same file", from: source, to: source, want: ErrSameFile},
		{name: "missing source", from: filepath.Join(dir, "missing"), to: target, want: os.ErrNotExist},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := Copy(tt.from, tt.to, tt.offset, tt.limit); !errors.Is(err, tt.want) {
				t.Fatalf("Copy returned %v, want %v", err, tt.want)
			}
			checkContents(t, source, contents)
			checkContents(t, target, contents)
		})
	}
}

func TestProgressWriter(t *testing.T) {
	var target, output bytes.Buffer
	progress := progressWriter{target: &target, output: &output, total: 4}
	progress.show(0)
	if _, err := progress.Write([]byte("ab")); err != nil {
		t.Fatal(err)
	}
	if _, err := progress.Write([]byte("cd")); err != nil {
		t.Fatal(err)
	}
	progress.show(100)
	const want = "\r[--------------------]   0%\r[##########----------]  50%\r[####################] 100%"
	if got := output.String(); got != want {
		t.Errorf("progress = %q, want %q", got, want)
	}
	if got := target.String(); got != "abcd" {
		t.Errorf("copied %q, want %q", got, "abcd")
	}
}

func checkContents(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("contents of %s = %q, want %q", path, got, want)
	}
}
