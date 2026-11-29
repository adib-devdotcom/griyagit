package backup

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestHistoryListNewestFirstWithFilterAndPaging(t *testing.T) {
	h := NewHistory("") // memory only
	for i := 0; i < 25; i++ {
		src := "auto"
		if i%5 == 0 {
			src = "manual"
		}
		h.Append(HistoryEntry{Time: fmt.Sprintf("2026-11-29T10:%02d:00Z", i), Path: "/r/a", Name: "a", Source: src, OK: true, Message: fmt.Sprint(i)})
	}

	all := h.List(0, 10, "", "")
	if all.Total != 25 || len(all.Entries) != 10 {
		t.Fatalf("total/len = %d/%d, want 25/10", all.Total, len(all.Entries))
	}
	if all.Entries[0].Message != "24" {
		t.Errorf("entri pertama harus yang terbaru, dapat %q", all.Entries[0].Message)
	}

	auto := h.List(0, 100, "auto", "")
	if auto.Total != 20 {
		t.Errorf("auto total = %d, want 20", auto.Total)
	}
	for _, e := range auto.Entries {
		if e.Source != "auto" {
			t.Fatalf("filter bocor: %+v", e)
		}
	}

	last := h.List(20, 10, "", "")
	if len(last.Entries) != 5 || last.Total != 25 {
		t.Errorf("halaman terakhir len/total = %d/%d, want 5/25", len(last.Entries), last.Total)
	}
	if beyond := h.List(100, 10, "", ""); len(beyond.Entries) != 0 || beyond.Total != 25 {
		t.Errorf("offset di luar jangkauan harus kosong tapi total tetap, dapat %d/%d", len(beyond.Entries), beyond.Total)
	}
}

func TestHistoryPersistsAndSkipsCorruptLines(t *testing.T) {
	p := filepath.Join(t.TempDir(), "h.jsonl")
	h := NewHistory(p)
	h.Append(HistoryEntry{Path: "/r/a", Name: "a", Source: "auto", OK: true, Message: "satu"})
	h.Append(HistoryEntry{Path: "/r/b", Name: "b", Source: "manual", OK: false, Message: "dua"})

	// baris rusak di akhir file (mis. app mati saat menulis) tidak boleh membuat load gagal
	f, err := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString("{rusak tanpa kurung tutup\n")
	f.Close()

	re := NewHistory(p)
	page := re.List(0, 10, "", "")
	if page.Total != 2 || page.Entries[0].Message != "dua" || page.Entries[1].Message != "satu" {
		t.Fatalf("history tidak ter-load ulang dengan benar: %+v", page)
	}
	if page.Entries[0].Time == "" {
		t.Error("Time harus terisi otomatis")
	}
}

func TestHistoryTruncatesLongMessage(t *testing.T) {
	h := NewHistory("")
	long := make([]rune, maxMessageSize+500)
	for i := range long {
		long[i] = 'x'
	}
	h.Append(HistoryEntry{Path: "/r/a", Name: "a", Source: "auto", Message: string(long)})
	got := h.List(0, 1, "", "").Entries[0].Message
	if r := []rune(got); len(r) != maxMessageSize+1 { // +1 untuk "…"
		t.Errorf("panjang pesan = %d, want %d", len(r), maxMessageSize+1)
	}
}
