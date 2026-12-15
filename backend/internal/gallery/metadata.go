package gallery

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/net/html"

	"github.com/biff999/grillomillo/backend/internal/models"
)

func validatePublicURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid URL")
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return fmt.Errorf("URL must use http or https")
	}
	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("URL has no host")
	}
	ips, err := net.LookupHost(host)
	if err != nil {
		return fmt.Errorf("could not resolve host")
	}
	for _, ipStr := range ips {
		ip := net.ParseIP(ipStr)
		if ip == nil {
			continue
		}
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
			return fmt.Errorf("URL must not point to a private or local address")
		}
	}
	return nil
}

type Metadata struct {
	Title        string
	ThumbnailURL string
	Provider     models.GalleryProvider
}

// FetchMetadata fetches Open Graph metadata from a gallery URL.
// It detects the provider from the URL and scrapes og:title and og:image.
func FetchMetadata(url string) (*Metadata, error) {
	if err := validatePublicURL(url); err != nil {
		return nil, err
	}

	provider := detectProvider(url)

	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("could not create request: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; Grillomillo/1.0)")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("could not fetch URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20)) // 2MB limit
	if err != nil {
		return nil, fmt.Errorf("could not read response: %w", err)
	}

	title, thumbnail := parseOGTags(string(body))

	return &Metadata{
		Title:        title,
		ThumbnailURL: thumbnail,
		Provider:     provider,
	}, nil
}

func detectProvider(url string) models.GalleryProvider {
	switch {
	case strings.Contains(url, "photos.google.com") || strings.Contains(url, "photos.app.goo.gl"):
		return models.ProviderGooglePhotos
	case strings.Contains(url, "/share/") && strings.Contains(url, "immich"):
		return models.ProviderImmich
	default:
		return models.ProviderCustom
	}
}

// DownloadThumbnail downloads an image URL and saves it to dataDir/thumbnails/.
// Returns the relative URL path (e.g. "/api/thumbnails/abc123.jpg").
func DownloadThumbnail(imageURL, dataDir string) (string, error) {
	if imageURL == "" {
		return "", nil
	}

	if err := validatePublicURL(imageURL); err != nil {
		return "", err
	}

	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest("GET", imageURL, nil)
	if err != nil {
		return "", fmt.Errorf("could not create request: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; Grillomillo/1.0)")

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("could not download thumbnail: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("thumbnail download returned status %d", resp.StatusCode)
	}

	// Determine extension from Content-Type
	ext := ".jpg"
	ct := resp.Header.Get("Content-Type")
	switch {
	case strings.Contains(ct, "png"):
		ext = ".png"
	case strings.Contains(ct, "webp"):
		ext = ".webp"
	case strings.Contains(ct, "gif"):
		ext = ".gif"
	}

	// Generate random filename
	b := make([]byte, 16)
	rand.Read(b)
	filename := hex.EncodeToString(b) + ext

	thumbDir := filepath.Join(dataDir, "thumbnails")
	if err := os.MkdirAll(thumbDir, 0755); err != nil {
		return "", fmt.Errorf("could not create thumbnails dir: %w", err)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, 5<<20)) // 5MB limit
	if err != nil {
		return "", fmt.Errorf("could not read thumbnail: %w", err)
	}

	if err := os.WriteFile(filepath.Join(thumbDir, filename), data, 0644); err != nil {
		return "", fmt.Errorf("could not save thumbnail: %w", err)
	}

	return "/api/thumbnails/" + filename, nil
}

func parseOGTags(body string) (title, image string) {
	tokenizer := html.NewTokenizer(strings.NewReader(body))
	for {
		tt := tokenizer.Next()
		if tt == html.ErrorToken {
			break
		}
		if tt != html.StartTagToken && tt != html.SelfClosingTagToken {
			continue
		}
		t := tokenizer.Token()
		if t.Data != "meta" {
			continue
		}

		var property, content string
		for _, attr := range t.Attr {
			switch attr.Key {
			case "property":
				property = attr.Val
			case "content":
				content = attr.Val
			}
		}

		switch property {
		case "og:title":
			if title == "" {
				title = content
			}
		case "og:image":
			if image == "" {
				image = content
			}
		}
	}
	return
}
