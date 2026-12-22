package wpbridge

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

// WPMediaItem represents a public image from a WordPress site's Media Library (/wp-json/wp/v2/media).
type WPMediaItem struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	URL      string `json:"url"`
	ThumbURL string `json:"thumb_url"`
	MimeType string `json:"mime_type"`
	Width    int    `json:"width,omitempty"`
	Height   int    `json:"height,omitempty"`
}

type wpMediaRaw struct {
	ID       int    `json:"id"`
	MimeType string `json:"mime_type"`
	Source   string `json:"source_url"`
	Title    struct {
		Rendered string `json:"rendered"`
	} `json:"title"`
	MediaDetails struct {
		Width  int `json:"width"`
		Height int `json:"height"`
		Sizes  map[string]struct {
			SourceURL string `json:"source_url"`
		} `json:"sizes"`
	} `json:"media_details"`
}

func isSafeHTTPImageURL(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	return strings.HasPrefix(trimmed, "https://") || strings.HasPrefix(trimmed, "http://")
}

// FetchWordPressMedia lists recent images from the connected WordPress site's public Media Library.
func FetchWordPressMedia(ctx context.Context, rawURL string) ([]WPMediaItem, error) {
	norm, err := NormalizeSiteURL(rawURL)
	if err != nil {
		return nil, err
	}
	client := newHTTPClient(norm, 10*time.Second)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, norm+"/wp-json/wp/v2/media?per_page=24&media_type=image", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "SleekLocal-Press2App/0.1")
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, ipc.NewError(ipc.CodeInternalError, fmt.Sprintf("Could not reach WordPress Media Library at %s.", norm), "Confirm your WordPress site is running and click Retry.", true)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnauthorized {
		return nil, ipc.NewError(ipc.CodeInvalidArgument, "Your WordPress Media Library is currently restricted.", "Allow public read access to your Media Library or upload photos directly from your computer.", false)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, ipc.NewError(ipc.CodeInternalError, fmt.Sprintf("Could not load images from your WordPress Media Library (status %d).", resp.StatusCode), "Check that Permalinks are set to 'Post name' and try again.", true)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		return nil, err
	}
	var rawItems []wpMediaRaw
	if err := json.Unmarshal(body, &rawItems); err != nil {
		return nil, ipc.NewError(ipc.CodeInternalError, "Your WordPress Media Library returned an unexpected response.", "Make sure this URL points to a WordPress site or upload photos from your computer.", false)
	}

	items := make([]WPMediaItem, 0, len(rawItems))
	for _, r := range rawItems {
		src := strings.TrimSpace(r.Source)
		if !isSafeHTTPImageURL(src) {
			continue
		}
		if r.MimeType != "" && !strings.HasPrefix(strings.ToLower(r.MimeType), "image/") {
			continue
		}
		if strings.EqualFold(r.MimeType, "image/svg+xml") {
			continue
		}
		thumb := src
		for _, pref := range []string{"medium", "medium_large", "thumbnail", "large"} {
			if sz, exists := r.MediaDetails.Sizes[pref]; exists && isSafeHTTPImageURL(sz.SourceURL) {
				thumb = strings.TrimSpace(sz.SourceURL)
				break
			}
		}
		title := strings.TrimSpace(stripHTML(html.UnescapeString(r.Title.Rendered)))
		if title == "" {
			title = "WordPress Photo"
		}
		items = append(items, WPMediaItem{
			ID:       r.ID,
			Title:    title,
			URL:      src,
			ThumbURL: thumb,
			MimeType: r.MimeType,
			Width:    r.MediaDetails.Width,
			Height:   r.MediaDetails.Height,
		})
	}
	return items, nil
}
