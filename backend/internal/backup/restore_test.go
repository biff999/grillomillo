package backup

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractArchiveRoundTrip(t *testing.T) {
	dir := t.TempDir()
	dump := filepath.Join(dir, "dump.sql")
	os.WriteFile(dump, []byte("SELECT 1;"), 0o644)
	data := filepath.Join(dir, "data")
	os.MkdirAll(filepath.Join(data, "avatars"), 0o755)
	os.WriteFile(filepath.Join(data, "avatars", "a.jpg"), []byte("img"), 0o644)
	// Leftover staging dirs must not end up in a backup.
	os.MkdirAll(filepath.Join(data, ".restore-123"), 0o755)
	os.WriteFile(filepath.Join(data, ".restore-123", "x"), []byte("x"), 0o644)

	archive := filepath.Join(dir, "b.tar.gz")
	if err := writeArchive(archive, dump, data); err != nil {
		t.Fatal(err)
	}

	outDump := filepath.Join(dir, "out.sql")
	outData := filepath.Join(dir, "out")
	os.MkdirAll(outData, 0o755)
	if err := extractArchive(archive, outDump, outData); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(outDump); string(b) != "SELECT 1;" {
		t.Errorf("dump = %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(outData, "avatars", "a.jpg")); string(b) != "img" {
		t.Errorf("avatar = %q", b)
	}
	if _, err := os.Stat(filepath.Join(outData, ".restore-123")); !os.IsNotExist(err) {
		t.Error("staging dir was archived")
	}
}

func tarGz(t *testing.T, files map[string]string) string {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, content := range files {
		tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(content)), Typeflag: tar.TypeReg})
		tw.Write([]byte(content))
	}
	tw.Close()
	gz.Close()
	p := filepath.Join(t.TempDir(), "a.tar.gz")
	os.WriteFile(p, buf.Bytes(), 0o644)
	return p
}

func TestExtractArchiveRejects(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]string{
		"traversal": tarGz(t, map[string]string{"database.sql": "x", "data/../../evil": "x"}),
		"no dump":   tarGz(t, map[string]string{"data/a": "x"}),
		"not gzip":  func() string { p := filepath.Join(dir, "x"); os.WriteFile(p, []byte("hello"), 0o644); return p }(),
	}
	for name, archive := range cases {
		if err := extractArchive(archive, filepath.Join(dir, "d.sql"), t.TempDir()); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestFilterDump(t *testing.T) {
	in := strings.Join([]string{
		`\restrict abc123`,
		`SET x = 1;`,
		`COPY public.t (id, s) FROM stdin;`,
		`1	\restrict inside copy`,
		`\.`,
		`\unrestrict abc123`,
		``,
	}, "\n")
	var out bytes.Buffer
	if err := filterDump(strings.NewReader(in), &out, "KEY"); err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{
		`\restrict KEY`,
		`SET x = 1;`,
		`COPY public.t (id, s) FROM stdin;`,
		`1	\restrict inside copy`,
		`\.`,
		``,
	}, "\n")
	if out.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", out.String(), want)
	}
}

func TestSwapDataDir(t *testing.T) {
	data := t.TempDir()
	os.MkdirAll(filepath.Join(data, "avatars"), 0o755)
	os.WriteFile(filepath.Join(data, "avatars", "old.jpg"), []byte("old"), 0o644)
	os.WriteFile(filepath.Join(data, "stale.txt"), []byte("x"), 0o644)

	staging, _ := os.MkdirTemp(data, stagingPrefix)
	os.MkdirAll(filepath.Join(staging, "avatars"), 0o755)
	os.WriteFile(filepath.Join(staging, "avatars", "new.jpg"), []byte("new"), 0o644)

	if err := swapDataDir(data, staging); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(data, "avatars", "new.jpg")); string(b) != "new" {
		t.Error("new file missing")
	}
	for _, gone := range []string{"avatars/old.jpg", "stale.txt"} {
		if _, err := os.Stat(filepath.Join(data, gone)); !os.IsNotExist(err) {
			t.Errorf("%s should be gone", gone)
		}
	}
	entries, _ := os.ReadDir(data)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), oldPrefix) {
			t.Error("old dir left behind")
		}
	}
}
