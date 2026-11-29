package backup

// History menyimpan riwayat hasil backup (auto + manual) ke disk sebagai
// JSON-lines, supaya dashboard bisa menampilkan log walau app sudah ditutup.

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	maxHistory     = 5000 // entri terbaru yang disimpan
	trimSlack      = 500  // file baru ditulis ulang kalau kelebihan segini, biar gak rewrite tiap append
	maxMessageSize = 2000 // output git bisa panjang, potong biar file tetap kecil
)

type HistoryEntry struct {
	Time           string `json:"time"` // RFC3339
	Path           string `json:"path"`
	Name           string `json:"name"`
	Source         string `json:"source"` // "auto" | "manual"
	OK             bool   `json:"ok"`
	Skipped        bool   `json:"skipped"`
	Conflict       bool   `json:"conflict"`
	ConflictBranch string `json:"conflictBranch,omitempty"`
	Message        string `json:"message"`
}

type HistoryPage struct {
	Entries []HistoryEntry `json:"entries"`
	Total   int            `json:"total"`
}

type History struct {
	mu      sync.Mutex
	path    string         // "" = memory only (dipakai test)
	entries []HistoryEntry // urut lama -> baru
}

// DefaultHistoryPath: ~/.config/griyagit/backup_history.jsonl
func DefaultHistoryPath() string {
	base, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	d := filepath.Join(base, "griyagit")
	if err := os.MkdirAll(d, 0o755); err != nil {
		return ""
	}
	return filepath.Join(d, "backup_history.jsonl")
}

// NewHistory memuat history dari file (kalau ada). Baris rusak dilewati.
func NewHistory(path string) *History {
	h := &History{path: path}
	if path == "" {
		return h
	}
	f, err := os.Open(path)
	if err != nil {
		return h
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		var e HistoryEntry
		if json.Unmarshal(sc.Bytes(), &e) == nil && e.Time != "" {
			h.entries = append(h.entries, e)
		}
	}
	if len(h.entries) > maxHistory {
		h.entries = h.entries[len(h.entries)-maxHistory:]
	}
	return h
}

// Append menambah satu entri (Time diisi otomatis kalau kosong) dan menyimpannya.
func (h *History) Append(e HistoryEntry) {
	if e.Time == "" {
		e.Time = time.Now().Format(time.RFC3339)
	}
	if r := []rune(e.Message); len(r) > maxMessageSize {
		e.Message = string(r[:maxMessageSize]) + "…"
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.entries = append(h.entries, e)

	if len(h.entries) > maxHistory+trimSlack {
		h.entries = append([]HistoryEntry(nil), h.entries[len(h.entries)-maxHistory:]...)
		h.rewriteLocked()
		return
	}
	if h.path == "" {
		return
	}
	f, err := os.OpenFile(h.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	if line, err := json.Marshal(e); err == nil {
		f.Write(append(line, '\n'))
	}
}

func (h *History) rewriteLocked() {
	if h.path == "" {
		return
	}
	tmp := h.path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return
	}
	w := bufio.NewWriter(f)
	for _, e := range h.entries {
		if line, err := json.Marshal(e); err == nil {
			w.Write(line)
			w.WriteByte('\n')
		}
	}
	w.Flush()
	f.Close()
	os.Rename(tmp, h.path)
}

// List balikin satu halaman entri, terbaru dulu. source "" = semua ("auto"/"manual"
// untuk menyaring), repoPath "" = semua repo.
func (h *History) List(offset, limit int, source, repoPath string) HistoryPage {
	if limit <= 0 || limit > 200 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	h.mu.Lock()
	defer h.mu.Unlock()

	page := HistoryPage{Entries: []HistoryEntry{}}
	for i := len(h.entries) - 1; i >= 0; i-- {
		e := h.entries[i]
		if source != "" && e.Source != source {
			continue
		}
		if repoPath != "" && e.Path != repoPath {
			continue
		}
		if page.Total >= offset && len(page.Entries) < limit {
			page.Entries = append(page.Entries, e)
		}
		page.Total++
	}
	return page
}
