// Package avatar stores profile pictures as square JPEG files in dataDir/avatars.
//
// Every upload is decoded, center-cropped to a square, scaled down to at most
// Size pixels and re-encoded as JPEG, so all stored avatars share one format
// and carry no metadata (EXIF, GPS). Files get random names, which makes the
// public URL unguessable and doubles as a cache buster on every new upload.
package avatar

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"image"
	_ "image/gif" // register decoders
	"image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"regexp"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// Size is the edge length of a stored avatar in pixels.
const Size = 512

// maxPixels guards against decompression bombs (tiny files that decode huge).
const maxPixels = 50_000_000

var ErrInvalidImage = errors.New("invalid image")

var namePattern = regexp.MustCompile(`^[0-9a-f]{32}\.jpg$`)

// ValidName reports whether name looks like a file created by Save.
func ValidName(name string) bool {
	return namePattern.MatchString(name)
}

// Dir returns the directory avatars are stored in.
func Dir(dataDir string) string {
	return filepath.Join(dataDir, "avatars")
}

// Save decodes an image (JPEG, PNG, GIF or WebP), normalizes it and writes it
// as a new JPEG file. It returns the generated file name.
func Save(dataDir string, r io.Reader) (string, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}

	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width*cfg.Height > maxPixels {
		return "", ErrInvalidImage
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", ErrInvalidImage
	}

	dst := cropAndScale(src)

	dir := Dir(dataDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}

	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	name := hex.EncodeToString(buf) + ".jpg"

	// Write to a temp file first so a crash never leaves a half-written avatar.
	tmp, err := os.CreateTemp(dir, ".upload-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename
	if err := jpeg.Encode(tmp, dst, &jpeg.Options{Quality: 85}); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return "", err
	}
	if err := os.Rename(tmp.Name(), filepath.Join(dir, name)); err != nil {
		return "", err
	}
	return name, nil
}

// Delete removes an avatar file. Unknown or invalid names are ignored.
func Delete(dataDir, name string) error {
	if !ValidName(name) {
		return nil
	}
	err := os.Remove(filepath.Join(Dir(dataDir), name))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// cropAndScale takes the largest centered square of src and scales it to at
// most Size×Size. The result is always an opaque RGBA image (JPEG has no alpha,
// so transparent areas become white instead of black).
func cropAndScale(src image.Image) image.Image {
	b := src.Bounds()
	side := min(b.Dx(), b.Dy())
	x0 := b.Min.X + (b.Dx()-side)/2
	y0 := b.Min.Y + (b.Dy()-side)/2
	crop := image.Rect(x0, y0, x0+side, y0+side)

	out := min(side, Size)
	dst := image.NewRGBA(image.Rect(0, 0, out, out))
	draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, crop, draw.Over, nil)
	return dst
}
