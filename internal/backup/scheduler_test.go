package backup

import (
	"testing"
	"time"

	"griyagit/internal/config"
)

func TestDue_Interval_NeverRunBefore(t *testing.T) {
	s := New(nil, nil)
	bc := config.BackupConfig{ScheduleType: "interval", IntervalHours: 6}
	if !s.due("/x", bc, time.Now()) {
		t.Fatal("harusnya due=true kalau belum pernah auto-backup")
	}
}

func TestDue_Interval_NotYetElapsed(t *testing.T) {
	s := New(nil, nil)
	s.st.LastRun["/x"] = time.Now().Add(-1 * time.Hour)
	bc := config.BackupConfig{ScheduleType: "interval", IntervalHours: 6}
	if s.due("/x", bc, time.Now()) {
		t.Fatal("harusnya due=false, baru 1 jam dari 6 jam interval")
	}
}

func TestDue_Interval_Elapsed(t *testing.T) {
	s := New(nil, nil)
	s.st.LastRun["/x"] = time.Now().Add(-7 * time.Hour)
	bc := config.BackupConfig{ScheduleType: "interval", IntervalHours: 6}
	if !s.due("/x", bc, time.Now()) {
		t.Fatal("harusnya due=true, 7 jam sudah lewat dari 6 jam interval")
	}
}

func TestDue_Fixed_BeforeTargetTime(t *testing.T) {
	s := New(nil, nil)
	bc := config.BackupConfig{ScheduleType: "fixed", FixedTime: "23:00"}
	now := time.Date(2026, 11, 28, 10, 0, 0, 0, time.Local)
	if s.due("/x", bc, now) {
		t.Fatal("harusnya due=false, jam 10:00 belum sampai jadwal 23:00")
	}
}

func TestDue_Fixed_AfterTargetTime_NotRunToday(t *testing.T) {
	s := New(nil, nil)
	bc := config.BackupConfig{ScheduleType: "fixed", FixedTime: "03:00"}
	now := time.Date(2026, 11, 28, 10, 0, 0, 0, time.Local)
	if !s.due("/x", bc, now) {
		t.Fatal("harusnya due=true, jam 10:00 sudah lewat jadwal 03:00 dan belum pernah jalan hari ini")
	}
}

func TestDue_Fixed_AlreadyRanToday(t *testing.T) {
	s := New(nil, nil)
	bc := config.BackupConfig{ScheduleType: "fixed", FixedTime: "03:00"}
	now := time.Date(2026, 11, 28, 10, 0, 0, 0, time.Local)
	s.st.LastRun["/x"] = time.Date(2026, 11, 28, 3, 5, 0, 0, time.Local)
	if s.due("/x", bc, now) {
		t.Fatal("harusnya due=false, sudah auto-backup hari ini jam 03:05")
	}
}
