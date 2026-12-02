package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunListsDirectory(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"z.txt", ".hidden"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "docs"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)

	for _, test := range []struct {
		name string
		args []string
	}{
		{name: "current directory"},
		{name: "explicit directory", args: []string{dir}},
	} {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if status := run(test.args, &stdout, &stderr); status != 0 {
				t.Fatalf("run returned %d: %s", status, &stderr)
			}
			if got, want := stdout.String(), ".hidden\ndocs/\nz.txt\n"; got != want {
				t.Errorf("stdout = %q, want %q", got, want)
			}
			if stderr.Len() != 0 {
				t.Errorf("unexpected stderr: %q", &stderr)
			}
		})
	}
}

func TestRunReportsHelpAndErrors(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name   string
		args   []string
		status int
		stderr string
	}{
		{name: "short help", args: []string{"-h"}, stderr: "Usage:"},
		{name: "long help", args: []string{"--help"}, stderr: "Usage:"},
		{name: "unknown flag", args: []string{"--unknown"}, status: 2, stderr: "flag provided but not defined"},
		{name: "extra arguments", args: []string{"one", "two"}, status: 2, stderr: "expected at most one directory"},
		{name: "missing directory", args: []string{filepath.Join(dir, "missing")}, status: 1, stderr: "fs-explorer:"},
		{name: "file path", args: []string{file}, status: 1, stderr: "fs-explorer:"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if got := run(test.args, &stdout, &stderr); got != test.status {
				t.Errorf("run returned %d, want %d", got, test.status)
			}
			if !strings.Contains(stderr.String(), test.stderr) {
				t.Errorf("stderr = %q, want it to contain %q", &stderr, test.stderr)
			}
			if stdout.Len() != 0 {
				t.Errorf("unexpected stdout: %q", &stdout)
			}
		})
	}
}
