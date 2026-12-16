package avatar

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func encodePNG(t *testing.T, img image.Image) *bytes.Reader {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(buf.Bytes())
}

func TestSaveCropsScalesAndConvertsToJPEG(t *testing.T) {
	dir := t.TempDir()

	// 1200×800 landscape: red left/right borders, blue center square.
	src := image.NewRGBA(image.Rect(0, 0, 1200, 800))
	for y := 0; y < 800; y++ {
		for x := 0; x < 1200; x++ {
			c := color.RGBA{255, 0, 0, 255}
			if x >= 200 && x < 1000 {
				c = color.RGBA{0, 0, 255, 255}
			}
			src.Set(x, y, c)
		}
	}

	name, err := Save(dir, encodePNG(t, src))
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if !ValidName(name) {
		t.Fatalf("unexpected name %q", name)
	}

	f, err := os.Open(filepath.Join(Dir(dir), name))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	out, err := jpeg.Decode(f)
	if err != nil {
		t.Fatalf("stored file is not a JPEG: %v", err)
	}
	if b := out.Bounds(); b.Dx() != Size || b.Dy() != Size {
		t.Fatalf("size = %v, want %dx%d", b, Size, Size)
	}
	// Center crop must drop the red borders entirely.
	for _, p := range []image.Point{{2, 2}, {Size - 3, Size / 2}, {Size / 2, Size / 2}} {
		r, _, b, _ := out.At(p.X, p.Y).RGBA()
		if r > 0x4000 || b < 0xc000 {
			t.Errorf("pixel %v not blue: r=%x b=%x", p, r, b)
		}
	}
}

func TestSaveKeepsSmallImagesSmallAndFlattensAlpha(t *testing.T) {
	dir := t.TempDir()
	src := image.NewNRGBA(image.Rect(0, 0, 100, 140)) // fully transparent

	name, err := Save(dir, encodePNG(t, src))
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	f, _ := os.Open(filepath.Join(Dir(dir), name))
	defer f.Close()
	out, err := jpeg.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if b := out.Bounds(); b.Dx() != 100 || b.Dy() != 100 {
		t.Fatalf("size = %v, want 100x100 (no upscaling)", b)
	}
	if r, g, b, _ := out.At(50, 50).RGBA(); r < 0xf000 || g < 0xf000 || b < 0xf000 {
		t.Errorf("transparent area should be white, got %x %x %x", r, g, b)
	}
}

func TestSaveRejectsNonImages(t *testing.T) {
	if _, err := Save(t.TempDir(), bytes.NewReader([]byte("not an image"))); err != ErrInvalidImage {
		t.Fatalf("err = %v, want ErrInvalidImage", err)
	}
}

func TestValidNameRejectsTraversal(t *testing.T) {
	for _, n := range []string{"../x.jpg", "", "abc.jpg", "0123456789abcdef0123456789abcdef.png", "0123456789ABCDEF0123456789abcdef.jpg"} {
		if ValidName(n) {
			t.Errorf("ValidName(%q) = true", n)
		}
	}
	if !ValidName("0123456789abcdef0123456789abcdef.jpg") {
		t.Error("valid name rejected")
	}
}

func TestDeleteMissingFileIsNoError(t *testing.T) {
	if err := Delete(t.TempDir(), "0123456789abcdef0123456789abcdef.jpg"); err != nil {
		t.Fatal(err)
	}
}
