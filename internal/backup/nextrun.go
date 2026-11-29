package backup

import (
	"time"

	"griyagit/internal/config"
)

// NextRunInfo: perkiraan auto-backup berikutnya untuk satu repo.
type NextRunInfo struct {
	Next    time.Time // kapan jatuh tempo
	Last    time.Time // auto-backup terakhir (zero kalau belum pernah)
	HasLast bool
	Due     bool // sudah jatuh tempo: jalan di pengecekan scheduler berikutnya (maks ~1 menit)
}

// NextRun menghitung jadwal berikutnya dengan aturan yang sama persis dengan due().
// bc boleh berisi nilai form yang belum disimpan, supaya UI bisa menampilkan
// pratinjau sebelum user menekan Save.
func (s *Scheduler) NextRun(path string, bc config.BackupConfig, now time.Time) NextRunInfo {
	s.mu.Lock()
	last, ok := s.st.LastRun[path]
	s.mu.Unlock()

	info := NextRunInfo{Last: last, HasLast: ok}

	if bc.ScheduleType == "fixed" {
		hh, mm := parseHHMM(bc.FixedTime)
		target := time.Date(now.Year(), now.Month(), now.Day(), hh, mm, 0, 0, now.Location())
		ranToday := ok && last.Year() == now.Year() && last.YearDay() == now.YearDay()
		switch {
		case now.Before(target):
			info.Next = target
		case !ranToday:
			info.Next, info.Due = target, true // lewat jam target dan hari ini belum jalan
		default:
			info.Next = target.AddDate(0, 0, 1)
		}
		return info
	}

	hours := bc.IntervalHours
	if hours <= 0 {
		hours = 6
	}
	if !ok {
		info.Next, info.Due = now, true // belum pernah jalan -> langsung
		return info
	}
	info.Next = last.Add(time.Duration(hours) * time.Hour)
	info.Due = !now.Before(info.Next)
	return info
}
