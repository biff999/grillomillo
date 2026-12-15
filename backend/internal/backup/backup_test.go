package backup

import (
	"archive/tar"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

func berlin(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestLastSlot(t *testing.T) {
	loc := berlin(t)
	// 2026-12-15 is a Tuesday.
	now := time.Date(2026, 12, 15, 10, 30, 0, 0, loc)

	cases := []struct {
		weekday, hour int
		want          time.Time
	}{
		{0, 3, time.Date(2026, 12, 13, 3, 0, 0, 0, loc)},  // last Sunday
		{2, 3, time.Date(2026, 12, 15, 3, 0, 0, 0, loc)},  // today, already passed
		{2, 11, time.Date(2026, 12, 8, 11, 0, 0, 0, loc)}, // today, not yet → last week
		{3, 3, time.Date(2026, 12, 9, 3, 0, 0, 0, loc)},   // tomorrow → last week
	}
	for _, c := range cases {
		if got := lastSlot(now, c.weekday, c.hour); !got.Equal(c.want) {
			t.Errorf("lastSlot(wd=%d, h=%d) = %v, want %v", c.weekday, c.hour, got, c.want)
		}
	}
}

func TestIsDue(t *testing.T) {
	loc := berlin(t)
	slot := time.Date(2026, 12, 13, 3, 0, 0, 0, loc) // Sunday 03:00
	before := slot.Add(-7 * 24 * time.Hour)
	after := slot.Add(time.Minute)

	cases := []struct {
		name string
		now  time.Time
		last *time.Time
		want bool
	}{
		{"just before slot", slot.Add(-time.Minute), &before, false},
		{"slot reached, never ran", slot, nil, true},
		{"slot reached, ran last week", slot.Add(time.Minute), &before, true},
		{"already ran this slot", slot.Add(2 * time.Minute), &after, false},
		{"catch up after downtime", slot.Add(5 * time.Hour), &before, true},
		{"slot too old", slot.Add(30 * time.Hour), &before, false},
	}
	for _, c := range cases {
		if got := isDue(c.now, 0, 3, c.last); got != c.want {
			t.Errorf("%s: isDue = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestSplitPassword(t *testing.T) {
	conn, pw := splitPassword("postgres://user:s3cret@db:5432/app?sslmode=disable")
	if pw != "s3cret" {
		t.Errorf("password = %q", pw)
	}
	if conn != "postgres://user@db:5432/app?sslmode=disable" {
		t.Errorf("conn = %q", conn)
	}
}

func TestEndpointParsing(t *testing.T) {
	host, secure := parseEndpoint("https://s3.eu-central-003.backblazeb2.com/")
	if host != "s3.eu-central-003.backblazeb2.com" || !secure {
		t.Errorf("got %q %v", host, secure)
	}
	if r := regionFromEndpoint(host); r != "eu-central-003" {
		t.Errorf("region = %q", r)
	}
	if _, secure := parseEndpoint("http://localhost:9000"); secure {
		t.Error("http:// should be insecure")
	}
}

func TestSecretBoxRoundTrip(t *testing.T) {
	box, _ := newSecretBox("key")
	enc, err := box.encrypt("K005abc")
	if err != nil {
		t.Fatal(err)
	}
	if dec, err := box.decrypt(enc); err != nil || dec != "K005abc" {
		t.Fatalf("decrypt = %q, %v", dec, err)
	}
	other, _ := newSecretBox("other")
	if _, err := other.decrypt(enc); err == nil {
		t.Error("decrypt with wrong key should fail")
	}
	var none *secretBox
	if _, err := none.encrypt("x"); err != ErrNoEncryptionKey {
		t.Errorf("nil box: %v", err)
	}
}

func TestWriteArchive(t *testing.T) {
	dir := t.TempDir()
	dump := filepath.Join(dir, "dump.sql")
	os.WriteFile(dump, []byte("SELECT 1;"), 0o644)
	data := filepath.Join(dir, "data")
	os.MkdirAll(filepath.Join(data, "thumbnails"), 0o755)
	os.WriteFile(filepath.Join(data, "thumbnails", "a.jpg"), []byte("img"), 0o644)

	out := filepath.Join(dir, "out.tar.gz")
	if err := writeArchive(out, dump, data); err != nil {
		t.Fatal(err)
	}

	f, _ := os.Open(out)
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	var names []string
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, hdr.Name)
	}
	sort.Strings(names)
	want := []string{"data/thumbnails/a.jpg", "database.sql"}
	if len(names) != 2 || names[0] != want[0] || names[1] != want[1] {
		t.Errorf("archive entries = %v, want %v", names, want)
	}

	// A missing data dir is fine.
	if err := writeArchive(out, dump, filepath.Join(dir, "missing")); err != nil {
		t.Errorf("missing data dir: %v", err)
	}
}
