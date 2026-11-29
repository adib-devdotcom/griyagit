// Package config baca/tulis config.json aplikasi di direktori config OS.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type BackupConfig struct {
	Enabled        bool   `json:"enabled"`
	ScheduleType   string `json:"scheduleType"` // "interval" | "fixed"
	IntervalHours  int    `json:"intervalHours"`
	FixedTime      string `json:"fixedTime"` // "HH:mm"
	CommitTemplate string `json:"commitTemplate"`
	StageAll       bool   `json:"stageAll"`
	SkipIfClean    bool   `json:"skipIfClean"`
	Remote         string `json:"remote"`
	BranchMode     string `json:"branchMode"` // "active" | "fixed"
	FixedBranch    string `json:"fixedBranch"`
	ConflictPrefix string `json:"conflictPrefix"`
}

type RepoConfig struct {
	Path   string       `json:"path"`
	Backup BackupConfig `json:"backup"`
}

// NewRepoDefaults adalah isian awal form "Buat repo" untuk folder yang belum
// punya git. Diperbarui otomatis setiap kali sebuah repo berhasil dibuat, jadi
// membuat banyak repo berturut-turut tidak perlu mengubah isian lagi.
type NewRepoDefaults struct {
	Provider      string `json:"provider"` // "github" (buat lewat gh) | "remote" (URL remote sendiri)
	Owner         string `json:"owner"`
	Public        bool   `json:"public"`   // false = privat (aman kalau field hilang)
	Protocol      string `json:"protocol"` // "ssh" | "https"
	Branch        string `json:"branch"`
	CommitMessage string `json:"commitMessage"`
	AddGitignore  bool   `json:"addGitignore"`
}

type Config struct {
	ScanPaths      []string                `json:"scanPaths"`
	Defaults       BackupConfig            `json:"defaults"`
	Repos          map[string]RepoConfig   `json:"repos"` // key: repo path
	NotifySuccess  bool                    `json:"notifySuccess"`
	NotifyFailure  bool                    `json:"notifyFailure"`
	// nil = belum pernah membuat repo; pakai nilai bawaan (lihat resolveNewRepoDefaults).
	NewRepo *NewRepoDefaults `json:"newRepo,omitempty"`
}

func Default() Config {
	home, _ := os.UserHomeDir()
	return Config{
		ScanPaths: []string{filepath.Join(home, "Projects")},
		Defaults: BackupConfig{
			Enabled:        false,
			ScheduleType:   "interval",
			IntervalHours:  6,
			CommitTemplate: "auto-backup: {timestamp}",
			StageAll:       true,
			SkipIfClean:    true,
			Remote:         "origin",
			BranchMode:     "active",
			ConflictPrefix: "backup",
		},
		Repos:         map[string]RepoConfig{},
		NotifyFailure: true,
	}
}

func dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	d := filepath.Join(base, "griyagit")
	return d, os.MkdirAll(d, 0o755)
}

func path() (string, error) {
	d, err := dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "config.json"), nil
}

// Load baca config.json; kalau belum ada, buat default dan simpan.
func Load() (Config, error) {
	p, err := path()
	if err != nil {
		return Default(), err
	}
	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			cfg := Default()
			return cfg, Save(cfg)
		}
		return Default(), err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Default(), err
	}
	return cfg, nil
}

// Save tulis config ke disk sebagai JSON rapi.
func Save(cfg Config) error {
	p, err := path()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o644)
}
