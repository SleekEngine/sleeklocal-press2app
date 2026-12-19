package wpbridge

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
)

// PressPointerPathOverride allows unit tests to point local SleekLocal Press discovery at a temp home.toml.
var PressPointerPathOverride string

// LocalPressSite describes a local WordPress site auto-detected read-only from SleekLocal Press.
type LocalPressSite struct {
	Slug            string `json:"slug"`
	Name            string `json:"name"`
	URL             string `json:"url"`
	Domain          string `json:"domain"`
	Port            int    `json:"port"`
	HTTPSEnabled    bool   `json:"https_enabled"`
	HasWooCommerce  bool   `json:"has_woocommerce"`
	HasBridgePlugin bool   `json:"has_bridge_plugin"`
	WPVersion       string `json:"wp_version,omitempty"`
	PHPVersion      string `json:"php_version,omitempty"`
	Group           string `json:"group,omitempty"`
}

// LocalPressDiscoveryResult summarizes read-only auto-detection of SleekLocal Press.
type LocalPressDiscoveryResult struct {
	Installed bool             `json:"installed"`
	PressHome string           `json:"press_home,omitempty"`
	Sites     []LocalPressSite `json:"sites"`
}

type pressHomePointer struct {
	Home string `toml:"home"`
}

type pressSiteManifest struct {
	Slug         string `toml:"slug"`
	Port         int    `toml:"port"`
	Domain       string `toml:"domain"`
	HTTPSEnabled bool   `toml:"https_enabled"`
	HTTPSPort    int    `toml:"https_port"`
	PHPVersion   string `toml:"php_version"`
	WPVersion    string `toml:"wp_version"`
	Group        string `toml:"group"`
}

func defaultPressPointerPath() string {
	if PressPointerPathOverride != "" {
		return PressPointerPathOverride
	}
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		localAppData, _ = os.UserConfigDir()
	}
	if localAppData == "" {
		return ""
	}
	return filepath.Join(localAppData, "SleekLocal", "Press", "home.toml")
}

// DiscoverLocalPressSites performs a strictly read-only scan of SleekLocal Press's home.toml
// and site manifests (<SLPRESS_HOME>\sites\<slug>\sleek.site.toml). Never modifies Press files.
func DiscoverLocalPressSites() LocalPressDiscoveryResult {
	res := LocalPressDiscoveryResult{
		Sites: []LocalPressSite{},
	}
	ptrPath := defaultPressPointerPath()
	if ptrPath == "" {
		return res
	}
	raw, err := os.ReadFile(ptrPath)
	if err != nil {
		return res
	}
	var ptr pressHomePointer
	if _, err := toml.Decode(string(raw), &ptr); err != nil {
		return res
	}
	pressHome := strings.TrimSpace(ptr.Home)
	if pressHome == "" {
		return res
	}
	fi, err := os.Stat(pressHome)
	if err != nil || !fi.IsDir() {
		return res
	}
	res.Installed = true
	res.PressHome = filepath.Clean(pressHome)

	sitesDir := filepath.Join(res.PressHome, "sites")
	entries, err := os.ReadDir(sitesDir)
	if err != nil {
		return res
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		siteRoot := filepath.Join(sitesDir, entry.Name())
		manifestPath := filepath.Join(siteRoot, "sleek.site.toml")
		mBytes, err := os.ReadFile(manifestPath)
		if err != nil {
			continue
		}
		var m pressSiteManifest
		if _, err := toml.Decode(string(mBytes), &m); err != nil {
			continue
		}
		slug := strings.TrimSpace(m.Slug)
		if slug == "" {
			slug = entry.Name()
		}
		siteURL := effectivePressURL(m)
		wooDir := filepath.Join(siteRoot, "public", "wp-content", "plugins", "woocommerce")
		hasWoo := false
		if wfi, wErr := os.Stat(wooDir); wErr == nil && wfi.IsDir() {
			hasWoo = true
		}
		bridgeDir := filepath.Join(siteRoot, "public", "wp-content", "plugins", "sleeklocal-press2app-bridge")
		hasBridge := false
		if bfi, bErr := os.Stat(bridgeDir); bErr == nil && bfi.IsDir() {
			hasBridge = true
		}

		res.Sites = append(res.Sites, LocalPressSite{
			Slug:            slug,
			Name:            humanizeSlug(slug),
			URL:             siteURL,
			Domain:          m.Domain,
			Port:            m.Port,
			HTTPSEnabled:    m.HTTPSEnabled,
			HasWooCommerce:  hasWoo,
			HasBridgePlugin: hasBridge,
			WPVersion:       m.WPVersion,
			PHPVersion:      m.PHPVersion,
			Group:           m.Group,
		})
	}

	sort.Slice(res.Sites, func(i, j int) bool {
		return res.Sites[i].Slug < res.Sites[j].Slug
	})
	return res
}

func effectivePressURL(m pressSiteManifest) string {
	if m.HTTPSEnabled && strings.TrimSpace(m.Domain) != "" {
		if m.HTTPSPort > 0 && m.HTTPSPort != 443 {
			return fmt.Sprintf("https://%s:%d", strings.TrimSpace(m.Domain), m.HTTPSPort)
		}
		return "https://" + strings.TrimSpace(m.Domain)
	}
	if strings.TrimSpace(m.Domain) != "" && m.Port == 80 {
		return "http://" + strings.TrimSpace(m.Domain)
	}
	if m.Port > 0 {
		return fmt.Sprintf("http://127.0.0.1:%d", m.Port)
	}
	if strings.TrimSpace(m.Domain) != "" {
		return "https://" + strings.TrimSpace(m.Domain)
	}
	return ""
}

func humanizeSlug(slug string) string {
	parts := strings.FieldsFunc(slug, func(r rune) bool {
		return r == '-' || r == '_'
	})
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	if len(parts) == 0 {
		return slug
	}
	return strings.Join(parts, " ")
}
