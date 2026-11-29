package backup

import (
	"testing"
	"time"

	"griyagit/internal/config"
)

func TestNextRun_Interval(t *testing.T) {
	s := New(nil, nil)
	s.st.LastRun = map[string]time.Time{}
	now := time.Date(2026, 11, 29, 15, 0, 0, 0, time.Local)
	last := time.Date(2026, 11, 29, 14, 37, 0, 0, time.Local)
	s.st.LastRun["/x"] = last

	// interval berbeda harus menghasilkan waktu berbeda (bug lama: selalu "12:00")
	for _, h := range []int{1, 6, 34} {
		got := s.NextRun("/x", config.BackupConfig{ScheduleType: "interval", IntervalHours: h}, now)
		want := last.Add(time.Duration(h) * time.Hour)
		if !got.Next.Equal(want) {
			t.Errorf("interval %dh: next=%v, want %v", h, got.Next, want)
		}
	}
	if got := s.NextRun("/x", config.BackupConfig{ScheduleType: "interval", IntervalHours: 1}, now); got.Due {
		t.Error("1h dari 14:37 baru jatuh tempo 15:37, belum due jam 15:00")
	}
}

func TestNextRun_NeverRanIsDue(t *testing.T) {
	s := New(nil, nil)
	s.st.LastRun = map[string]time.Time{}
	got := s.NextRun("/x", config.BackupConfig{ScheduleType: "interval", IntervalHours: 6}, time.Now())
	if !got.Due || got.HasLast {
		t.Errorf("repo yang belum pernah jalan harus due: %+v", got)
	}
}

func TestNextRun_Fixed(t *testing.T) {
	s := New(nil, nil)
	s.st.LastRun = map[string]time.Time{}
	bc := config.BackupConfig{ScheduleType: "fixed", FixedTime: "03:00"}
	day := func(d, h, m int) time.Time { return time.Date(2026, 11, d, h, m, 0, 0, time.Local) }

	if got := s.NextRun("/x", bc, day(29, 1, 0)); !got.Next.Equal(day(29, 3, 0)) || got.Due {
		t.Errorf("sebelum jam target: %+v", got)
	}
	if got := s.NextRun("/x", bc, day(29, 10, 0)); !got.Due {
		t.Errorf("lewat target & belum jalan hari ini harus due: %+v", got)
	}
	s.st.LastRun["/x"] = day(29, 3, 5)
	if got := s.NextRun("/x", bc, day(29, 10, 0)); !got.Next.Equal(day(30, 3, 0)) || got.Due {
		t.Errorf("sudah jalan hari ini -> besok: %+v", got)
	}
}

// NextRun.Due harus selalu sepakat dengan due() yang dipakai scheduler sungguhan.
func TestNextRun_DueAgreesWithDue(t *testing.T) {
	s := New(nil, nil)
	now := time.Date(2026, 11, 29, 15, 0, 0, 0, time.Local)
	lasts := []time.Time{{}, now.Add(-30 * time.Minute), now.Add(-6 * time.Hour), now.Add(-50 * time.Hour),
		time.Date(2026, 11, 29, 3, 5, 0, 0, time.Local), time.Date(2026, 11, 28, 3, 5, 0, 0, time.Local)}
	cfgs := []config.BackupConfig{
		{ScheduleType: "interval", IntervalHours: 1}, {ScheduleType: "interval", IntervalHours: 6},
		{ScheduleType: "interval", IntervalHours: 0}, {ScheduleType: "interval", IntervalHours: 34},
		{ScheduleType: "fixed", FixedTime: "03:00"}, {ScheduleType: "fixed", FixedTime: "23:00"},
	}
	for _, last := range lasts {
		for _, bc := range cfgs {
			s.st.LastRun = map[string]time.Time{}
			if !last.IsZero() {
				s.st.LastRun["/x"] = last
			}
			if want, got := s.due("/x", bc, now), s.NextRun("/x", bc, now).Due; want != got {
				t.Errorf("last=%v cfg=%+v: due()=%v NextRun.Due=%v", last, bc, want, got)
			}
		}
	}
}
