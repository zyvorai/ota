// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
package ota

import (
	"net/url"
	"path/filepath"
	"testing"
)

func TestRequestURLUsesAllowlistedHost(t *testing.T) {
	d := Downloader{Config: Config{DownloadHosts: []string{"updates.example.com:8443"}}}
	u, err := url.Parse("https://UPDATES.example.com:8443/a%20b/c%2Fd.raucb?sig=x%2By")
	if err != nil {
		t.Fatal(err)
	}
	got, err := d.requestURL(u)
	if err != nil {
		t.Fatal(err)
	}
	if want := "https://updates.example.com:8443/a%20b/c%2Fd.raucb?sig=x%2By"; got != want {
		t.Fatalf("got %s want %s", got, want)
	}
	bad, _ := url.Parse("https://other.example.com/x")
	if _, err = d.requestURL(bad); err == nil {
		t.Fatal("unlisted host accepted")
	}
}

func TestBackupPathWithQuote(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "o'brien; backup.db")
	if err = s.Backup(dest); err != nil {
		t.Fatal(err)
	}
}
