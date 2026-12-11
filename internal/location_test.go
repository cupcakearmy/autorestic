package internal

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/cupcakearmy/autorestic/internal/flags"
	"github.com/stretchr/testify/require"
)

func TestGetType(t *testing.T) {

	t.Run("TypeLocal", func(t *testing.T) {
		l := Location{
			Type: "local",
		}
		result, err := l.getType()
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		assertEqual(t, result, TypeLocal)
	})

	t.Run("TypeVolume", func(t *testing.T) {
		l := Location{
			Type: "volume",
		}
		result, err := l.getType()
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		assertEqual(t, result, TypeVolume)
	})

	t.Run("Empty type", func(t *testing.T) {
		l := Location{
			Type: "",
		}
		result, err := l.getType()
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		assertEqual(t, result, TypeLocal)
	})

	t.Run("Invalid type", func(t *testing.T) {
		l := Location{
			Type: "foo",
		}
		_, err := l.getType()
		if err == nil {
			t.Error("expected error")
		}
	})
}

func TestBuildTag(t *testing.T) {
	result := buildTag("foo", "bar")
	expected := "ar:foo:bar"
	assertEqual(t, result, expected)
}

func TestGetLocationTags(t *testing.T) {
	l := Location{
		name: "foo",
	}
	result := l.getLocationTags()
	expected := "ar:location:foo"
	assertEqual(t, result, expected)
}

func TestHasBackend(t *testing.T) {
	t.Run("backend present", func(t *testing.T) {
		l := Location{
			name: "foo",
			To:   []string{"foo", "bar"},
		}
		result := l.hasBackend("foo")
		assertEqual(t, result, true)
	})

	t.Run("backend absent", func(t *testing.T) {
		l := Location{
			name: "foo",
			To:   []string{"bar", "baz"},
		}
		result := l.hasBackend("foo")
		assertEqual(t, result, false)
	})
}

func TestBuildRestoreCommand(t *testing.T) {
	l := Location{
		name: "foo",
	}
	result := buildRestoreCommand(l, "to", "snapshot", []string{"options"})
	expected := []string{"restore", "--target", "to", "--tag", "ar:location:foo", "snapshot", "options"}
	assertSliceEqual(t, result, expected)
}

func TestBackupDryRunPassesDryRunToAutomaticForget(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake restic uses a POSIX shell script")
	}

	dir := t.TempDir()
	logPath := filepath.Join(dir, "restic.log")
	t.Setenv("AUTORESTIC_TEST_RESTIC_LOG", logPath)
	restic := filepath.Join(dir, "restic")
	require.NoError(t, os.WriteFile(restic, []byte(`#!/bin/sh
printf '%s\n' "$*" >> "$AUTORESTIC_TEST_RESTIC_LOG"
`), 0700))

	oldConfig, oldRestic := config, flags.RESTIC_BIN
	t.Cleanup(func() {
		config, flags.RESTIC_BIN = oldConfig, oldRestic
	})
	config = &Config{
		Backends: map[string]Backend{
			"repo": {Type: "local", Path: filepath.Join(dir, "repo")},
		},
	}
	flags.RESTIC_BIN = restic
	location := Location{
		name:         "test",
		From:         []string{dir},
		To:           []string{"repo"},
		ForgetOption: LocationForgetPrune,
		Options:      Options{"forget": {"keep-last": {1}}},
	}

	require.Empty(t, location.Backup(false, true, ""))
	log, err := os.ReadFile(logPath)
	require.NoError(t, err)
	commands := strings.Split(strings.TrimSpace(string(log)), "\n")
	require.Len(t, commands, 2)
	require.Contains(t, commands[0], "backup --dry-run ")
	require.Equal(t, "forget --tag ar:location:test --prune --dry-run --keep-last 1", commands[1])
}
