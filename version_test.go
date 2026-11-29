package main

import (
	"testing"
	"time"
)

func TestGetBuildInfo(t *testing.T) {
	oldV, oldT, oldC, oldCh := Version, BuildTime, Commit, Channel
	defer func() { Version, BuildTime, Commit, Channel = oldV, oldT, oldC, oldCh }()
	a := &App{}

	Version, BuildTime, Commit, Channel = "1.2.3", "2026-11-29T08:50:00Z", "abc1234+", "dev"
	bi := a.GetBuildInfo()
	if bi.Version != "1.2.3" || bi.BuildTime != "2026-11-29T08:50:00Z" || bi.Commit != "abc1234+" {
		t.Fatalf("field tidak sesuai: %+v", bi)
	}
	if !bi.ShowBadge {
		t.Fatal("channel dev harus menampilkan badge")
	}

	Channel = "release"
	if a.GetBuildInfo().ShowBadge {
		t.Fatal("channel release tidak boleh menampilkan badge")
	}

	// Tanpa ldflags: BuildTime jatuh ke mtime binary, harus tetap valid.
	BuildTime = ""
	got := a.GetBuildInfo().BuildTime
	if _, err := time.Parse(time.RFC3339, got); err != nil {
		t.Fatalf("fallback BuildTime %q bukan RFC3339: %v", got, err)
	}
}
