package github

import (
	"reflect"
	"strings"
	"testing"
)

func TestSanitizeName(t *testing.T) {
	cases := map[string]string{
		"Hyperframe":                "Hyperframe",
		"mabar-app_backup_20261030": "mabar-app_backup_20261030",
		"My Cool App":               "My-Cool-App",
		"  spasi  ujung  ":          "spasi-ujung",
		"app (copy)":                "app-copy",
		"lang.app":                  "lang.app",
		".hidden":                   "hidden",
		"proyek-ku.git":             "proyek-ku",
		"日本語":                       "repo", // semua karakter tak valid -> fallback
		"a/b":                       "a-b",
		strings.Repeat("x", 150):    strings.Repeat("x", 100),
	}
	for in, want := range cases {
		got := SanitizeName(in)
		if got != want {
			t.Errorf("SanitizeName(%q) = %q, mau %q", in, got, want)
		}
		if err := ValidName(got); err != nil {
			t.Errorf("hasil SanitizeName(%q) = %q harus lolos ValidName: %v", in, got, err)
		}
	}
}

func TestValidName(t *testing.T) {
	for _, ok := range []string{"a", "my-repo", "My_Repo.v2", "x.y.z"} {
		if err := ValidName(ok); err != nil {
			t.Errorf("%q harus valid: %v", ok, err)
		}
	}
	for _, bad := range []string{"", ".", "..", "has space", "a/b", "repo.git", "REPO.GIT", "-rf ", strings.Repeat("a", 101)} {
		if ValidName(bad) == nil {
			t.Errorf("%q harus ditolak", bad)
		}
	}
}

func TestValidOwner(t *testing.T) {
	for _, ok := range []string{"adibpwd", "Kedata-Indonesia", "a", "199-biotechnologies"} {
		if err := ValidOwner(ok); err != nil {
			t.Errorf("%q harus valid: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "-abc", "a b", "a/b", "x;rm", strings.Repeat("a", 40)} {
		if ValidOwner(bad) == nil {
			t.Errorf("%q harus ditolak", bad)
		}
	}
}

func TestOwnerFromRemote(t *testing.T) {
	cases := map[string]string{
		"git@github.com:adibpwd/config-sh.git":                 "adibpwd",
		"https://github.com/adib-devdotcom/griyagit.git":       "adib-devdotcom",
		"https://oauth2:tok@github.com/Kedata-Indonesia/x.git": "Kedata-Indonesia",
		"https://github.com/199-biotechnologies/whatsrust":     "199-biotechnologies",
		"ssh://git@github.com/Org/repo.git":                    "Org",
	}
	for in, want := range cases {
		got, ok := OwnerFromRemote(in)
		if !ok || got != want {
			t.Errorf("OwnerFromRemote(%q) = %q,%v; mau %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "https://gitlab.com/bluefin-tuna/global.git", "git@gitlab.nudigital.team:a/b.git"} {
		if o, ok := OwnerFromRemote(in); ok {
			t.Errorf("OwnerFromRemote(%q) harus gagal, dapat %q", in, o)
		}
	}
}

func TestCloneURL(t *testing.T) {
	if got := CloneURL("o", "r", "ssh"); got != "git@github.com:o/r.git" {
		t.Errorf("ssh: %s", got)
	}
	if got := CloneURL("o", "r", "https"); got != "https://github.com/o/r.git" {
		t.Errorf("https: %s", got)
	}
	if got := CloneURL("o", "r", ""); got != "git@github.com:o/r.git" {
		t.Errorf("default harus ssh: %s", got)
	}
}

func TestParseLines(t *testing.T) {
	got := parseLines("a\n\n b \r\nc\n")
	if !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Errorf("parseLines = %v", got)
	}
	if got := parseLines(""); got == nil || len(got) != 0 {
		t.Errorf("harus slice kosong non-nil (agar JSON jadi []), dapat %#v", got)
	}
}
