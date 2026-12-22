package wpbridge

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

// WPLegalPageMatch represents a discovered WordPress legal page (/wp-json/wp/v2/pages).
type WPLegalPageMatch struct {
	PolicyKey string `json:"policy_key"` // privacy | terms | refunds | shipping | accessibility | imprint
	PageID    int    `json:"page_id"`
	Slug      string `json:"slug"`
	Title     string `json:"title"`
	URL       string `json:"url"`
}

// WPLegalDiscoveryResult summarizes auto-detected WordPress legal pages for 1-click Live Sync.
type WPLegalDiscoveryResult struct {
	SiteURL    string                      `json:"site_url"`
	TotalPages int                         `json:"total_pages"`
	Matches    map[string]WPLegalPageMatch `json:"matches"`
}

type wpPageSummaryRaw struct {
	ID     int    `json:"id"`
	Slug   string `json:"slug"`
	Link   string `json:"link"`
	Status string `json:"status"`
	Title  struct {
		Rendered string `json:"rendered"`
	} `json:"title"`
}

var legalSlugCandidates = map[string][]string{
	"privacy":       {"privacy-policy", "privacy", "datenschutz", "politique-de-confidentialite", "privacy-notice"},
	"terms":         {"terms", "terms-of-service", "terms-and-conditions", "terms-of-use", "tos", "agb", "eula"},
	"refunds":       {"refund_returns", "refund-returns", "refund-policy", "returns", "return-policy", "returns-and-refunds", "cancellation-policy"},
	"shipping":      {"shipping-policy", "shipping", "delivery", "shipping-and-delivery", "delivery-policy"},
	"accessibility": {"accessibility", "accessibility-statement", "barrierefreiheit", "web-accessibility"},
	"imprint":       {"imprint", "impressum", "legal-notice", "business-disclosure"},
}

var legalTitleKeywords = map[string][]string{
	"privacy":       {"privacy policy", "privacy notice", "datenschutz"},
	"terms":         {"terms of service", "terms and conditions", "terms & conditions", "terms of use", "end user license"},
	"refunds":       {"refund", "return policy", "returns & refunds", "cancellation policy"},
	"shipping":      {"shipping policy", "shipping & delivery", "delivery policy"},
	"accessibility": {"accessibility statement", "accessibility", "barrierefreiheit"},
	"imprint":       {"imprint", "impressum", "legal notice", "business disclosure"},
}

// DiscoverWordPressLegalPages queries /wp-json/wp/v2/pages and matches common legal page slugs & titles.
func DiscoverWordPressLegalPages(ctx context.Context, rawURL string) (WPLegalDiscoveryResult, error) {
	norm, err := NormalizeSiteURL(rawURL)
	if err != nil {
		return WPLegalDiscoveryResult{}, err
	}
	client := newHTTPClient(norm, 10*time.Second)
	endpoint := norm + "/wp-json/wp/v2/pages?per_page=50&_fields=id,slug,link,title,status"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return WPLegalDiscoveryResult{}, err
	}
	req.Header.Set("User-Agent", "SleekLocal-Press2App/0.1")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return WPLegalDiscoveryResult{}, ipc.NewError(ipc.CodeInternalError, fmt.Sprintf("Could not reach WordPress pages at %s.", norm), "Confirm your WordPress site is online and try again.", true)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnauthorized {
		return WPLegalDiscoveryResult{}, ipc.NewError(ipc.CodeInvalidArgument, "Your WordPress pages could not be read because access is restricted.", "Allow public access to WordPress pages or use the built-in editable drafts.", false)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return WPLegalDiscoveryResult{}, ipc.NewError(ipc.CodeInternalError, fmt.Sprintf("Could not load pages from your WordPress site (status %d).", resp.StatusCode), "Check that Permalinks are set to 'Post name' and try again.", true)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1*1024*1024))
	if err != nil {
		return WPLegalDiscoveryResult{}, err
	}
	var pages []wpPageSummaryRaw
	if err := json.Unmarshal(body, &pages); err != nil {
		return WPLegalDiscoveryResult{}, ipc.NewError(ipc.CodeInternalError, "Your WordPress site returned an unexpected response while checking pages.", "Make sure this URL points to a WordPress site or use the built-in drafts.", false)
	}

	matches := map[string]WPLegalPageMatch{}
	matchScore := map[string]int{}

	for _, pg := range pages {
		if pg.Status != "" && !strings.EqualFold(pg.Status, "publish") {
			continue
		}
		slug := strings.ToLower(strings.TrimSpace(pg.Slug))
		title := strings.TrimSpace(stripHTML(html.UnescapeString(pg.Title.Rendered)))
		titleLow := strings.ToLower(title)
		link := strings.TrimSpace(pg.Link)
		if link == "" && slug != "" {
			link = norm + "/" + slug
		}
		if !isSafeHTTPImageURL(link) {
			continue
		}

		for key, slugs := range legalSlugCandidates {
			score := 0
			for idx, cand := range slugs {
				if slug == cand {
					score = 100 - idx
					break
				}
				if strings.Contains(slug, cand) && score < 60-idx {
					score = 60 - idx
				}
			}
			if score == 0 {
				for idx, kw := range legalTitleKeywords[key] {
					if strings.Contains(titleLow, kw) {
						score = 40 - idx
						break
					}
				}
			}
			if score > matchScore[key] {
				matchScore[key] = score
				matches[key] = WPLegalPageMatch{
					PolicyKey: key,
					PageID:    pg.ID,
					Slug:      pg.Slug,
					Title:     title,
					URL:       link,
				}
			}
		}
	}

	return WPLegalDiscoveryResult{
		SiteURL:    norm,
		TotalPages: len(pages),
		Matches:    matches,
	}, nil
}

// WPLegalPagePreview holds cleaned text content fetched from a live WordPress page
// for instant preview inside the Studio phone canvas and offline fallback caching.
type WPLegalPagePreview struct {
	PageID   int    `json:"page_id"`
	Slug     string `json:"slug"`
	Title    string `json:"title"`
	URL      string `json:"url"`
	BodyText string `json:"body_text"`
}

type wpPageFullRaw struct {
	ID     int    `json:"id"`
	Slug   string `json:"slug"`
	Link   string `json:"link"`
	Status string `json:"status"`
	Title  struct {
		Rendered string `json:"rendered"`
	} `json:"title"`
	Content struct {
		Rendered string `json:"rendered"`
	} `json:"content"`
}

var (
	reLegalBlockBreak = regexp.MustCompile(`(?i)<\s*/\s*(p|div|h[1-6]|li|section|article|blockquote|tr)\s*>|<\s*br\s*/?\s*>`)
	reLegalListOpen   = regexp.MustCompile(`(?i)<\s*li\b[^>]*>`)
	reLegalMultiSpace = regexp.MustCompile(`[ \t]{2,}`)
	reLegalMultiBreak = regexp.MustCompile(`\n{3,}`)
)

func htmlToLegalParagraphs(rawHTML string) string {
	s := reLegalListOpen.ReplaceAllString(rawHTML, "\n• ")
	s = reLegalBlockBreak.ReplaceAllString(s, "\n\n")
	s = htmlTagPattern.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(reLegalMultiSpace.ReplaceAllString(lines[i], " "))
	}
	joined := strings.TrimSpace(reLegalMultiBreak.ReplaceAllString(strings.Join(lines, "\n"), "\n\n"))
	const maxChars = 24000
	if len(joined) > maxChars {
		joined = strings.TrimSpace(joined[:maxChars]) + "\n\n..."
	}
	return joined
}

// FetchWordPressLegalPagePreview fetches one public WordPress page by ID or slug via /wp-json/wp/v2/pages
// and converts its HTML body to clean readable paragraphs for Studio live preview.
func FetchWordPressLegalPagePreview(ctx context.Context, rawURL, wpSlug string, pageID int) (WPLegalPagePreview, error) {
	norm, err := NormalizeSiteURL(rawURL)
	if err != nil {
		return WPLegalPagePreview{}, err
	}
	cleanSlug := strings.Trim(strings.TrimSpace(wpSlug), "/")
	if pageID <= 0 && cleanSlug == "" {
		return WPLegalPagePreview{}, ipc.NewError(ipc.CodeInvalidArgument, "Enter a WordPress page slug (for example, privacy-policy) or click Auto-Detect first.", "", false)
	}
	client := newHTTPClient(norm, 10*time.Second)

	fetchOne := func(endpoint string, isArray bool) (*wpPageFullRaw, int, error) {
		req, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if reqErr != nil {
			return nil, 0, reqErr
		}
		req.Header.Set("User-Agent", "SleekLocal-Press2App/0.1")
		req.Header.Set("Accept", "application/json")
		resp, doErr := client.Do(req)
		if doErr != nil {
			return nil, 0, doErr
		}
		defer resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, resp.StatusCode, fmt.Errorf("HTTP %d", resp.StatusCode)
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 1*1024*1024))
		if readErr != nil {
			return nil, resp.StatusCode, readErr
		}
		if isArray {
			var list []wpPageFullRaw
			if uErr := json.Unmarshal(body, &list); uErr != nil || len(list) == 0 {
				return nil, resp.StatusCode, fmt.Errorf("not found")
			}
			return &list[0], resp.StatusCode, nil
		}
		var single wpPageFullRaw
		if uErr := json.Unmarshal(body, &single); uErr != nil || single.ID == 0 {
			return nil, resp.StatusCode, fmt.Errorf("invalid page")
		}
		return &single, resp.StatusCode, nil
	}

	var pg *wpPageFullRaw
	if pageID > 0 {
		p, _, fErr := fetchOne(fmt.Sprintf("%s/wp-json/wp/v2/pages/%d?_fields=id,slug,link,title,content,status", norm, pageID), false)
		if fErr == nil && p != nil {
			pg = p
		}
	}
	if pg == nil && cleanSlug != "" {
		p, _, fErr := fetchOne(fmt.Sprintf("%s/wp-json/wp/v2/pages?slug=%s&_fields=id,slug,link,title,content,status", norm, url.QueryEscape(cleanSlug)), true)
		if fErr == nil && p != nil {
			pg = p
		}
	}
	if pg == nil {
		return WPLegalPagePreview{}, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Could not load the WordPress page %q from %s.", cleanSlug, norm), "Confirm the page is published and publicly visible on your WordPress site.", false)
	}
	title := strings.TrimSpace(stripHTML(html.UnescapeString(pg.Title.Rendered)))
	bodyText := htmlToLegalParagraphs(pg.Content.Rendered)
	link := strings.TrimSpace(pg.Link)
	if !isSafeHTTPImageURL(link) {
		link = ""
	}
	return WPLegalPagePreview{
		PageID:   pg.ID,
		Slug:     strings.TrimSpace(pg.Slug),
		Title:    title,
		URL:      link,
		BodyText: bodyText,
	}, nil
}
