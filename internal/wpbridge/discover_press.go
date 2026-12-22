package wpbridge

import (
	"bytes"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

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
	Running         bool   `json:"running"`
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
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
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

	type discoveredSite struct {
		site      LocalPressSite
		probePort int
	}
	discovered := make([]discoveredSite, 0, len(entries))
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
		mBytes = bytes.TrimPrefix(mBytes, []byte{0xEF, 0xBB, 0xBF})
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

		probePort := m.Port
		if m.HTTPSEnabled {
			if m.HTTPSPort > 0 {
				probePort = m.HTTPSPort
			} else {
				probePort = 443
			}
		}

		discovered = append(discovered, discoveredSite{
			site: LocalPressSite{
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
			},
			probePort: probePort,
		})
	}

	sort.Slice(discovered, func(i, j int) bool {
		return discovered[i].site.Slug < discovered[j].site.Slug
	})
	res.Sites = make([]LocalPressSite, len(discovered))
	for i, d := range discovered {
		res.Sites[i] = d.site
	}

	// Fast concurrent local TCP probe (<=120ms total) so stopped local sites never show false green dots.
	if len(res.Sites) > 0 {
		var wg sync.WaitGroup
		for i := range res.Sites {
			port := discovered[i].probePort
			if port <= 0 {
				continue
			}
			wg.Add(1)
			go func(idx, p int) {
				defer wg.Done()
				conn, dErr := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", p), 120*time.Millisecond)
				if dErr == nil && conn != nil {
					_ = conn.Close()
					res.Sites[idx].Running = true
				}
			}(i, port)
		}
		wg.Wait()
	}
	return res
}

func effectivePressURL(m pressSiteManifest) string {
	domain := strings.TrimSpace(m.Domain)
	if m.HTTPSEnabled && domain != "" {
		if m.HTTPSPort > 0 && m.HTTPSPort != 443 {
			return fmt.Sprintf("https://%s:%d", domain, m.HTTPSPort)
		}
		return "https://" + domain
	}
	if domain != "" && m.Port == 80 {
		return "http://" + domain
	}
	if m.Port > 0 {
		return fmt.Sprintf("http://127.0.0.1:%d", m.Port)
	}
	if domain != "" {
		return "http://" + domain
	}
	return ""
}

func humanizeSlug(slug string) string {
	parts := strings.FieldsFunc(slug, func(r rune) bool {
		return r == '-' || r == '_'
	})
	for i, p := range parts {
		rs := []rune(p)
		if len(rs) > 0 {
			rs[0] = unicode.ToUpper(rs[0])
			parts[i] = string(rs)
		}
	}
	if len(parts) == 0 {
		return slug
	}
	return strings.Join(parts, " ")
}
