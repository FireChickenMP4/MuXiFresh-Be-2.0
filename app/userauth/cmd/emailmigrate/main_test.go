package main

import (
	"strings"
	"testing"
)

func TestResolveTargetExplicitDSN(t *testing.T) {
	const dsn = "mongodb://user:pass@127.0.0.1:27017/fresh"

	gotURL, gotDB, err := resolveTarget(dsn, true, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotURL != dsn || gotDB != "fresh" {
		t.Fatalf("unexpected target url=%q db=%q", gotURL, gotDB)
	}

	if _, _, err := resolveTarget(dsn, true, "fresh"); err != nil {
		t.Fatalf("matching -db should be accepted: %v", err)
	}

	if _, _, err := resolveTarget(dsn, true, "other"); err == nil || !strings.Contains(err.Error(), "冲突") {
		t.Fatalf("conflicting -db must be rejected, got %v", err)
	}
}

func TestResolveTargetExplicitEmptyDSNDoesNotFallback(t *testing.T) {
	cases := []struct {
		name string
		dsn  string
	}{
		{"empty", ""},
		{"whitespace", "   \t\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := resolveTarget(tc.dsn, true, ""); err == nil {
				t.Fatal("explicit empty DSN must fail instead of falling back to Nacos")
			}
		})
	}
}

func TestResolveTargetDSNWithoutDatabase(t *testing.T) {
	const dsn = "mongodb://127.0.0.1:27017"

	gotURL, gotDB, err := resolveTarget(dsn, true, "fresh")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotURL != dsn || gotDB != "fresh" {
		t.Fatalf("unexpected target url=%q db=%q", gotURL, gotDB)
	}

	if _, _, err := resolveTarget(dsn, true, ""); err == nil {
		t.Fatal("missing database name must be rejected")
	}
}

func TestResolveTargetRejectsDBFlagWithoutDSN(t *testing.T) {
	if _, _, err := resolveTarget("", false, "fresh"); err == nil {
		t.Fatal("-db without EMAILMIGRATE_DSN must be rejected")
	}
}
