// Package backup menjalankan auto-backup terjadwal di background per repo.
// Scheduler ini TIDAK tahu detail git — cuma manggil Runner yang dikasih App,
// jadi logic push/pull/conflict tetap satu tempat (internal/git + app.go).
package backup

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"griyagit/internal/config"
)

// Runner benar-benar menjalankan backup untuk satu repo path.
type Runner func(path string)

// RepoLister balikin daftar path repo yang perlu dipantau jadwalnya
// (biasanya hasil ScanRepos() terakhir).
type RepoLister func() []string

type state struct {
	LastRun map[string]time.Time `json:"lastRun"` // path -> waktu auto-backup terakhir
}

type Scheduler struct {
	mu        sync.Mutex
	cfg       config.Config
	runner    Runner
	lister    RepoLister
	statePath string
	st        state
	stopCh    chan struct{}
}

// New bikin scheduler baru. runner akan dipanggil (synchronous, dari goroutine
// scheduler sendiri) tiap kali sebuah repo "due" untuk auto-backup.
func New(runner Runner, lister RepoLister) *Scheduler {
	s := &Scheduler{runner: runner, lister: lister, stopCh: make(chan struct{})}
	s.statePath = stateFilePath()
	s.st = loadState(s.statePath)
	return s
}

func stateFilePath() string {
	base, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	d := filepath.Join(base, "griyagit")
	if err := os.MkdirAll(d, 0o755); err != nil {
		return ""
	}
	return filepath.Join(d, "scheduler_state.json")
}

func loadState(p string) state {
	st := state{LastRun: map[string]time.Time{}}
	if p == "" {
		return st
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return st
	}
	_ = json.Unmarshal(data, &st)
	if st.LastRun == nil {
		st.LastRun = map[string]time.Time{}
	}
	return st
}

func (s *Scheduler) saveState() {
	if s.statePath == "" {
		return
	}
	data, err := json.MarshalIndent(s.st, "", "  ")
	if err == nil {
		_ = os.WriteFile(s.statePath, data, 0o644)
	}
}

// UpdateConfig dipanggil tiap kali config berubah (habis SaveConfig dari UI),
// supaya scheduler langsung pakai jadwal terbaru tanpa perlu restart app.
func (s *Scheduler) UpdateConfig(cfg config.Config) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cfg = cfg
}

// Start jalanin loop pengecekan tiap 1 menit di goroutine background.
// Dipanggil sekali waktu app startup.
func (s *Scheduler) Start() {
	go func() {
		s.tick() // cek sekali di awal (misal app baru nyala lama setelah jadwal lewat)
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				s.tick()
			case <-s.stopCh:
				return
			}
		}
	}()
}

// Stop hentikan loop scheduler (dipanggil waktu app ditutup).
func (s *Scheduler) Stop() { close(s.stopCh) }

func (s *Scheduler) tick() {
	s.mu.Lock()
	cfg := s.cfg
	s.mu.Unlock()

	if s.lister == nil || s.runner == nil {
		return
	}
	paths := s.lister()
	now := time.Now()

	for _, path := range paths {
		bc := cfg.Defaults
		if rc, ok := cfg.Repos[path]; ok {
			bc = rc.Backup
		}
		if !bc.Enabled {
			continue
		}
		if s.due(path, bc, now) {
			s.mu.Lock()
			s.st.LastRun[path] = now
			s.saveState()
			s.mu.Unlock()
			log.Printf("[scheduler] auto-backup jalan untuk %s", path)
			s.runner(path)
		}
	}
}

// due nentuin apa repo ini sudah waktunya auto-backup, berdasarkan
// ScheduleType ("interval" | "fixed") dan LastRun yang tersimpan.
func (s *Scheduler) due(path string, bc config.BackupConfig, now time.Time) bool {
	s.mu.Lock()
	last, ok := s.st.LastRun[path]
	s.mu.Unlock()

	if bc.ScheduleType == "fixed" {
		hh, mm := parseHHMM(bc.FixedTime)
		target := time.Date(now.Year(), now.Month(), now.Day(), hh, mm, 0, 0, now.Location())
		if now.Before(target) {
			return false
		}
		if ok && last.Year() == now.Year() && last.YearDay() == now.YearDay() {
			return false // sudah jalan hari ini
		}
		return true
	}

	// default: "interval"
	hours := bc.IntervalHours
	if hours <= 0 {
		hours = 6
	}
	if !ok {
		return true // belum pernah auto-backup sama sekali -> jalanin sekarang
	}
	return now.Sub(last) >= time.Duration(hours)*time.Hour
}

func parseHHMM(s string) (int, int) {
	var hh, mm int
	if _, err := fmt.Sscanf(s, "%d:%d", &hh, &mm); err != nil {
		return 3, 0 // default 03:00 kalau format tidak valid
	}
	return hh, mm
}
