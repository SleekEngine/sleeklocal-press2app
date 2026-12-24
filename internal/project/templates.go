package project

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

const (
	// TemplateFileFormat identifies exported .p2akit.json files.
	TemplateFileFormat   = "sleeklocal-press2app-kit-v1"
	maxTemplateFileBytes = 4 << 20 // 4 MiB hard cap on imported kit files
)

// CustomTemplatePublishDefaults stores only portable, non-private capability toggles.
// Site URLs, bundle IDs, signing keystores, support contact info, and team IDs are never saved.
type CustomTemplatePublishDefaults struct {
	SplashBG              string  `json:"splash_bg,omitempty"`
	IconAccentHex         string  `json:"icon_accent_hex,omitempty"`
	HybridCheckout        bool    `json:"hybrid_checkout"`
	OfflineCaching        bool    `json:"offline_caching"`
	EnableTTS             bool    `json:"enable_tts,omitempty"`
	EnableBarcode         bool    `json:"enable_barcode,omitempty"`
	EnableBiometric       bool    `json:"enable_biometric,omitempty"`
	EnableUGCReport       bool    `json:"enable_ugc_report,omitempty"`
	EnableHaptics         bool    `json:"enable_haptics,omitempty"`
	EnableSharing         bool    `json:"enable_sharing,omitempty"`
	EnablePush            bool    `json:"enable_push,omitempty"`
	EnableAudio           bool    `json:"enable_audio,omitempty"`
	EnableFlashList       bool    `json:"enable_flash_list,omitempty"`
	EnableGDPRConsent     bool    `json:"enable_gdpr_consent,omitempty"`
	EnableCCPAOptOut      bool    `json:"enable_ccpa_opt_out,omitempty"`
	EnableDPDPNotice      bool    `json:"enable_dpdp_notice,omitempty"`
	AudienceAgeRating     string  `json:"audience_age_rating,omitempty"`
	FreeShippingThreshold float64 `json:"free_shipping_threshold,omitempty"`
}

// CustomTemplate is a clean, scrubbed, reusable starter kit saved in <HOME>/templates/<slug>.json
// or shared externally as a .p2akit.json file.
type CustomTemplate struct {
	Format          string                        `json:"format"`
	Schema          int                           `json:"schema"`
	Slug            string                        `json:"slug"`
	Name            string                        `json:"name"`
	Description     string                        `json:"description,omitempty"`
	Category        string                        `json:"category"`
	SourceKit       string                        `json:"source_kit,omitempty"`
	Theme           ThemeConfig                   `json:"theme"`
	PublishDefaults CustomTemplatePublishDefaults `json:"publish_defaults"`
	BottomTabs      []BottomTab                   `json:"bottom_tabs"`
	Screens         []Screen                      `json:"screens"`
	SystemScreens   *SystemScreensConfig          `json:"system_screens,omitempty"`
	CreatedAt       string                        `json:"created_at"`
	UpdatedAt       string                        `json:"updated_at"`
}

// CustomTemplateMeta is the lightweight summary surfaced in Starter Kits -> My Kits and Onboarding.
type CustomTemplateMeta struct {
	Slug         string `json:"slug"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	Category       string `json:"category"`
	SourceKit      string `json:"source_kit,omitempty"`
	AccentHex      string `json:"accent_hex"`
	DarkHex        string `json:"dark_hex"`
	ColorStyle     string `json:"color_style,omitempty"`
	GradientEndHex string `json:"gradient_end_hex,omitempty"`
	SurfaceMood    string `json:"surface_mood,omitempty"`
	ThemeMode      string `json:"theme_mode"`
	ScreensCount int    `json:"screens"`
	BlocksCount  int    `json:"blocks"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

// TemplateExportResult describes an exported .p2akit.json file.
type TemplateExportResult struct {
	Slug       string `json:"slug"`
	Name       string `json:"name"`
	OutputPath string `json:"output_path"`
	SizeBytes  int64  `json:"size_bytes"`
}

func (t CustomTemplate) Meta() CustomTemplateMeta {
	theme := NormalizeThemeConfig(t.Theme)
	blocks := 0
	for _, s := range t.Screens {
		blocks += len(s.Blocks)
	}
	desc := strings.TrimSpace(t.Description)
	if desc == "" {
		desc = fmt.Sprintf("Custom starter kit (%d screens, %d sections)", len(t.Screens), blocks)
	}
	cat := strings.TrimSpace(t.Category)
	if cat == "" {
		cat = "Custom"
	}
	return CustomTemplateMeta{
		Slug:           t.Slug,
		Name:           t.Name,
		Description:    desc,
		Category:       cat,
		SourceKit:      t.ResolvedSampleKit(),
		AccentHex:      theme.PrimaryHex,
		DarkHex:        theme.DarkHex,
		ColorStyle:     theme.ColorStyle,
		GradientEndHex: theme.GradientEndHex,
		SurfaceMood:    theme.SurfaceMood,
		ThemeMode:      theme.Mode,
		ScreensCount:   len(t.Screens),
		BlocksCount:    blocks,
		CreatedAt:      t.CreatedAt,
		UpdatedAt:      t.UpdatedAt,
	}
}

// ResolvedSampleKit returns the underlying built-in starter kit ID to use for offline
// sample preview data when a new project is created from this custom template.
func (t CustomTemplate) ResolvedSampleKit() string {
	src := strings.TrimSpace(t.SourceKit)
	if src != "" && !strings.HasPrefix(src, "custom:") {
		return src
	}
	switch strings.TrimSpace(t.Category) {
	case "Publishing & Media":
		return "news-magazine"
	case "Services & Directory", "Services & Booking":
		return "business-services"
	default:
		return "modern-shop"
	}
}

func (m *Manager) resolveTemplatesDir() string {
	if strings.TrimSpace(m.templatesDir) != "" {
		return m.templatesDir
	}
	return filepath.Join(filepath.Dir(m.appsDir), "templates")
}

func (m *Manager) templatePath(slug string) string {
	return filepath.Join(m.resolveTemplatesDir(), slug+".json")
}

func normalizeTemplateCategory(raw string) string {
	switch strings.TrimSpace(raw) {
	case "Commerce", "Publishing & Media", "Services & Directory", "Services & Booking", "Community & Lifestyle", "Custom":
		return strings.TrimSpace(raw)
	default:
		return "Custom"
	}
}

func extractPrivateHost(wpURL string) (string, string) {
	trimmed := strings.TrimSpace(wpURL)
	if trimmed == "" {
		return "", ""
	}
	u, err := url.Parse(trimmed)
	if err != nil || u == nil {
		return strings.TrimRight(trimmed, "/"), ""
	}
	return strings.TrimRight(trimmed, "/"), strings.ToLower(strings.TrimSpace(u.Hostname()))
}

func scrubTemplateString(val, privateBaseURL, privateHost string, isImageField bool) string {
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		return val
	}
	// Never keep local per-app uploaded media paths or dangerous URL schemes (even with ASCII control chars) in portable kits.
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "local-asset:") ||
		strings.HasPrefix(lower, "media:") ||
		isDangerousURLScheme(trimmed) {
		return ""
	}
	// Strip any accidental WooCommerce admin secrets, API keys, JWTs, or bearer tokens via shared ipc redactor.
	redacted := ipc.RedactString(trimmed)
	if redacted != trimmed || ipc.ContainsAnySecret(trimmed) {
		cleaned := strings.TrimSpace(strings.ReplaceAll(redacted, ipc.RedactedPlaceholder, ""))
		if ipc.ContainsAnySecret(cleaned) {
			return ""
		}
		trimmed = cleaned
		val = cleaned
		if trimmed == "" {
			return ""
		}
	}
	// Strip private WordPress site URL / host references.
	if privateBaseURL != "" && strings.Contains(strings.ToLower(trimmed), strings.ToLower(privateBaseURL)) {
		if isImageField {
			return ""
		}
		if u, err := url.Parse(trimmed); err == nil && u != nil && u.Path != "" {
			return u.Path
		}
		return ""
	}
	if privateHost != "" {
		if u, err := url.Parse(trimmed); err == nil && u != nil && u.Hostname() != "" && strings.EqualFold(u.Hostname(), privateHost) {
			if isImageField {
				return ""
			}
			if u.Path != "" {
				return u.Path
			}
			return ""
		}
	}
	return val
}

func scrubTemplateValue(v any, keyHint, privateBaseURL, privateHost string) any {
	isImageKey := keyHint == "image_url" ||
		keyHint == "video_url" ||
		keyHint == "poster_url" ||
		keyHint == "avatar_url" ||
		keyHint == "logo_url" ||
		keyHint == "before_image_url" ||
		keyHint == "after_image_url" ||
		keyHint == "brand_logos" ||
		strings.HasSuffix(keyHint, "_url")
	switch typed := v.(type) {
	case string:
		return scrubTemplateString(typed, privateBaseURL, privateHost, isImageKey)
	case map[string]any:
		out := make(map[string]any, len(typed))
		for k, sub := range typed {
			kl := strings.ToLower(strings.TrimSpace(k))
			if strings.Contains(kl, "secret") || strings.Contains(kl, "token") || strings.Contains(kl, "password") || strings.Contains(kl, "api_key") {
				continue
			}
			childHint := kl
			if keyHint == "brand_logos" {
				childHint = "brand_logos"
			}
			out[k] = scrubTemplateValue(sub, childHint, privateBaseURL, privateHost)
		}
		return out
	case []any:
		out := make([]any, len(typed))
		for i, item := range typed {
			out[i] = scrubTemplateValue(item, keyHint, privateBaseURL, privateHost)
		}
		return out
	default:
		return v
	}
}

func scrubSystemScreensForTemplate(s *SystemScreensConfig, privateBase, privateHost string) {
	if s == nil {
		return
	}
	s.Splash.Tagline = scrubTemplateString(s.Splash.Tagline, privateBase, privateHost, false)
	s.Welcome.SkipLabel = scrubTemplateString(s.Welcome.SkipLabel, privateBase, privateHost, false)
	s.Welcome.CtaLabel = scrubTemplateString(s.Welcome.CtaLabel, privateBase, privateHost, false)
	for i := range s.Welcome.Slides {
		s.Welcome.Slides[i].ImageURL = scrubTemplateString(s.Welcome.Slides[i].ImageURL, privateBase, privateHost, true)
		s.Welcome.Slides[i].Title = scrubTemplateString(s.Welcome.Slides[i].Title, privateBase, privateHost, false)
		s.Welcome.Slides[i].Subtitle = scrubTemplateString(s.Welcome.Slides[i].Subtitle, privateBase, privateHost, false)
	}
	s.Auth.Headline = scrubTemplateString(s.Auth.Headline, privateBase, privateHost, false)
	s.Auth.Subtitle = scrubTemplateString(s.Auth.Subtitle, privateBase, privateHost, false)
	s.Auth.RegisterHeadline = scrubTemplateString(s.Auth.RegisterHeadline, privateBase, privateHost, false)
	s.Auth.RegisterSubtitle = scrubTemplateString(s.Auth.RegisterSubtitle, privateBase, privateHost, false)
	s.Auth.ResetHeadline = scrubTemplateString(s.Auth.ResetHeadline, privateBase, privateHost, false)
	s.Auth.ResetSubtitle = scrubTemplateString(s.Auth.ResetSubtitle, privateBase, privateHost, false)
	s.Auth.ResetButton = scrubTemplateString(s.Auth.ResetButton, privateBase, privateHost, false)
	scrubEmpty := func(ec *EmptyStateCopy) {
		ec.Headline = scrubTemplateString(ec.Headline, privateBase, privateHost, false)
		ec.Message = scrubTemplateString(ec.Message, privateBase, privateHost, false)
		ec.CtaLabel = scrubTemplateString(ec.CtaLabel, privateBase, privateHost, false)
	}
	scrubEmpty(&s.EmptyStates.Cart)
	scrubEmpty(&s.EmptyStates.Search)
	scrubEmpty(&s.EmptyStates.Orders)
	scrubEmpty(&s.EmptyStates.Wishlist)
	s.OfflineNotFound.OfflineHeadline = scrubTemplateString(s.OfflineNotFound.OfflineHeadline, privateBase, privateHost, false)
	s.OfflineNotFound.OfflineMessage = scrubTemplateString(s.OfflineNotFound.OfflineMessage, privateBase, privateHost, false)
	s.OfflineNotFound.OfflineRetryLabel = scrubTemplateString(s.OfflineNotFound.OfflineRetryLabel, privateBase, privateHost, false)
	s.OfflineNotFound.NotFoundHeadline = scrubTemplateString(s.OfflineNotFound.NotFoundHeadline, privateBase, privateHost, false)
	s.OfflineNotFound.NotFoundMessage = scrubTemplateString(s.OfflineNotFound.NotFoundMessage, privateBase, privateHost, false)
	s.OfflineNotFound.NotFoundCtaLabel = scrubTemplateString(s.OfflineNotFound.NotFoundCtaLabel, privateBase, privateHost, false)
	s.Legal.CompanyName = ""
	s.Legal.ContactEmail = ""
	s.Legal.GrievanceOfficerName = ""
	s.Legal.GrievanceOfficerEmail = ""
	scrubLegalItem := func(item *LegalPolicyItem) {
		item.PublicURL = scrubTemplateString(item.PublicURL, privateBase, privateHost, true)
		item.WPPageID = 0
		item.Body = scrubTemplateString(item.Body, privateBase, privateHost, false)
	}
	scrubLegalItem(&s.Legal.Privacy)
	scrubLegalItem(&s.Legal.Terms)
	scrubLegalItem(&s.Legal.Refunds)
	scrubLegalItem(&s.Legal.Shipping)
	scrubLegalItem(&s.Legal.Accessibility)
	scrubLegalItem(&s.Legal.Imprint)
}

// ScrubProjectForTemplate builds a clean, privacy-safe CustomTemplate from an AppProject,
// removing private WordPress URLs, site identifiers, contact credentials, and secrets.
func ScrubProjectForTemplate(proj AppProject, slug, name, description, category string) CustomTemplate {
	privateBase, privateHost := extractPrivateHost(proj.Source.WPURL)
	now := time.Now().UTC().Format(time.RFC3339)

	// Deep clone screens & blocks via JSON so live project state is never mutated.
	var clonedScreens []Screen
	if raw, err := json.Marshal(proj.Screens); err == nil {
		_ = json.Unmarshal(raw, &clonedScreens)
	}
	for si := range clonedScreens {
		clonedScreens[si].Locked = false
		if clonedScreens[si].Blocks == nil {
			clonedScreens[si].Blocks = []Block{}
		}
		for bi := range clonedScreens[si].Blocks {
			b := &clonedScreens[si].Blocks[bi]
			b.Locked = false
			b.Title = scrubTemplateString(b.Title, privateBase, privateHost, false)
			b.Action.Target = scrubTemplateString(b.Action.Target, privateBase, privateHost, false)
			if len(b.Props) > 0 {
				if scrubbed, ok := scrubTemplateValue(b.Props, "", privateBase, privateHost).(map[string]any); ok {
					b.Props = scrubbed
				}
			}
		}
	}

	tabs := make([]BottomTab, len(proj.BottomTabs))
	copy(tabs, proj.BottomTabs)
	for i := range tabs {
		tabs[i].Label = scrubTemplateString(tabs[i].Label, privateBase, privateHost, false)
		tabs[i].ActionTarget = scrubTemplateString(tabs[i].ActionTarget, privateBase, privateHost, false)
	}

	theme := NormalizeThemeConfig(proj.Theme)
	theme.DrawerLogoURL = scrubTemplateString(theme.DrawerLogoURL, privateBase, privateHost, true)
	if len(theme.DrawerItems) > 0 {
		scrubbedDrawer := make([]DrawerNavItem, len(theme.DrawerItems))
		copy(scrubbedDrawer, theme.DrawerItems)
		for i := range scrubbedDrawer {
			scrubbedDrawer[i].Label = scrubTemplateString(scrubbedDrawer[i].Label, privateBase, privateHost, false)
			scrubbedDrawer[i].Target = scrubTemplateString(scrubbedDrawer[i].Target, privateBase, privateHost, true)
		}
		theme.DrawerItems = scrubbedDrawer
	}
	cleanName := strings.TrimSpace(name)
	if cleanName == "" {
		cleanName = strings.TrimSpace(proj.Name)
	}
	if cleanName == "" {
		cleanName = "Custom Starter Kit"
	}
	if runes := []rune(cleanName); len(runes) > 80 {
		cleanName = string(runes[:80])
	}
	cleanDesc := strings.TrimSpace(description)
	if runes := []rune(cleanDesc); len(runes) > 220 {
		cleanDesc = string(runes[:220])
	}

	var clonedSys *SystemScreensConfig
	if proj.SystemScreens != nil {
		if raw, err := json.Marshal(proj.SystemScreens); err == nil {
			var s SystemScreensConfig
			if json.Unmarshal(raw, &s) == nil {
				scrubSystemScreensForTemplate(&s, privateBase, privateHost)
				clonedSys = &s
			}
		}
	}

	sourceKit := strings.TrimSpace(proj.StarterKit)
	if strings.HasPrefix(sourceKit, "custom:") {
		sourceKit = ""
	}
	return CustomTemplate{
		Format:      TemplateFileFormat,
		Schema:      SchemaVersion,
		Slug:        slug,
		Name:        cleanName,
		Description: cleanDesc,
		Category:    normalizeTemplateCategory(category),
		SourceKit:   sourceKit,
		Theme:       theme,
		PublishDefaults: CustomTemplatePublishDefaults{
			SplashBG:              proj.Publish.SplashBG,
			IconAccentHex:         proj.Publish.IconAccentHex,
			HybridCheckout:        proj.Publish.HybridCheckout,
			OfflineCaching:        proj.Publish.OfflineCaching,
			EnableTTS:             proj.Publish.EnableTTS,
			EnableBarcode:         proj.Publish.EnableBarcode,
			EnableBiometric:       proj.Publish.EnableBiometric,
			EnableUGCReport:       proj.Publish.EnableUGCReport,
			EnableHaptics:         proj.Publish.EnableHaptics,
			EnableSharing:         proj.Publish.EnableSharing,
			EnablePush:            proj.Publish.EnablePush,
			EnableAudio:           proj.Publish.EnableAudio,
			EnableFlashList:       proj.Publish.EnableFlashList,
			EnableGDPRConsent:     proj.Publish.EnableGDPRConsent,
			EnableCCPAOptOut:      proj.Publish.EnableCCPAOptOut,
			EnableDPDPNotice:      proj.Publish.EnableDPDPNotice,
			AudienceAgeRating:     NormalizeAudienceAgeRating(proj.Publish.AudienceAgeRating),
			FreeShippingThreshold: proj.Publish.FreeShippingThreshold,
		},
		BottomTabs:    tabs,
		Screens:       clonedScreens,
		SystemScreens: clonedSys,
		CreatedAt:     now,
		UpdatedAt:  now,
	}
}

func validateAndScrubTemplate(tpl *CustomTemplate) error {
	if tpl == nil {
		return ipc.NewError(ipc.CodeInvalidArgument, "Starter kit file is empty.", "", false)
	}
	tpl.Name = strings.TrimSpace(tpl.Name)
	if tpl.Name == "" {
		return ipc.NewError(ipc.CodeInvalidArgument, "Starter kit name cannot be empty.", "Give your custom starter kit a name.", false)
	}
	if runes := []rune(tpl.Name); len(runes) > 80 {
		tpl.Name = string(runes[:80])
	}
	if runes := []rune(tpl.Description); len(runes) > 220 {
		tpl.Description = string(runes[:220])
	}
	if len(tpl.Screens) == 0 {
		return ipc.NewError(ipc.CodeInvalidArgument, "Starter kit must contain at least one page.", "", false)
	}
	for i := range tpl.Screens {
		sid := strings.TrimSpace(tpl.Screens[i].ID)
		if sid == "" || IsReservedScreenID(sid) {
			return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Starter kit contains an invalid or reserved page name %q.", sid), "", false)
		}
		tpl.Screens[i].ID = sanitizeScreenID(sid)
		tpl.Screens[i].Locked = false
		if tpl.Screens[i].Blocks == nil {
			tpl.Screens[i].Blocks = []Block{}
		}
		for bi := range tpl.Screens[i].Blocks {
			b := &tpl.Screens[i].Blocks[bi]
			if ipc.ContainsAnySecret(b.Title) || ipc.ContainsAnySecret(b.Action.Target) || containsAnySecretInAny(b.Props) {
				return ipc.NewError(ipc.CodeSecretRejected, "Detected private API keys or WooCommerce admin secrets inside this starter kit.", "Remove private keys before importing.", false)
			}
			b.Locked = false
			b.Title = scrubTemplateString(b.Title, "", "", false)
			b.Action.Target = scrubTemplateString(b.Action.Target, "", "", false)
			if len(b.Props) > 0 {
				if scrubbed, ok := scrubTemplateValue(b.Props, "", "", "").(map[string]any); ok {
					b.Props = scrubbed
				}
			}
			if err := validateBlockActionAndProps(*b, tpl.Screens[i].ID); err != nil {
				return err
			}
		}
	}
	for i := range tpl.BottomTabs {
		if ipc.ContainsAnySecret(tpl.BottomTabs[i].Label) || ipc.ContainsAnySecret(tpl.BottomTabs[i].ActionTarget) {
			return ipc.NewError(ipc.CodeSecretRejected, "Detected private API keys inside starter kit bottom tabs.", "Remove private keys before importing.", false)
		}
		tpl.BottomTabs[i].Label = scrubTemplateString(tpl.BottomTabs[i].Label, "", "", false)
		tpl.BottomTabs[i].ActionTarget = scrubTemplateString(tpl.BottomTabs[i].ActionTarget, "", "", false)
		if strings.EqualFold(strings.TrimSpace(tpl.BottomTabs[i].ActionType), "open_url") {
			if err := validateSafeURL(tpl.BottomTabs[i].ActionTarget, fmt.Sprintf("bottom_tabs[%d].action_target", i), true, false); err != nil {
				return err
			}
		}
	}
	tpl.Theme = NormalizeThemeConfig(tpl.Theme)
	if ipc.ContainsAnySecret(tpl.Theme.DrawerLogoURL) {
		return ipc.NewError(ipc.CodeSecretRejected, "Detected private API keys inside starter kit drawer logo.", "Remove private keys before importing.", false)
	}
	tpl.Theme.DrawerLogoURL = scrubTemplateString(tpl.Theme.DrawerLogoURL, "", "", true)
	if err := validateSafeURL(tpl.Theme.DrawerLogoURL, "theme.drawer_logo_url", false, true); err != nil {
		return err
	}
	for i := range tpl.Theme.DrawerItems {
		if ipc.ContainsAnySecret(tpl.Theme.DrawerItems[i].Label) || ipc.ContainsAnySecret(tpl.Theme.DrawerItems[i].Target) {
			return ipc.NewError(ipc.CodeSecretRejected, "Detected private API keys inside starter kit menu item.", "Remove private keys before importing.", false)
		}
		tpl.Theme.DrawerItems[i].Label = scrubTemplateString(tpl.Theme.DrawerItems[i].Label, "", "", false)
		tpl.Theme.DrawerItems[i].Target = scrubTemplateString(tpl.Theme.DrawerItems[i].Target, "", "", false)
		if err := validateSafeURL(tpl.Theme.DrawerItems[i].Target, fmt.Sprintf("theme.drawer_items[%d].target", i), true, false); err != nil {
			return err
		}
	}
	if tpl.SystemScreens != nil {
		scrubSystemScreensForTemplate(tpl.SystemScreens, "", "")
		if err := validateSystemScreensURLs(tpl.SystemScreens); err != nil {
			return err
		}
	}
	tpl.Category = normalizeTemplateCategory(tpl.Category)
	if tpl.Format == "" {
		tpl.Format = TemplateFileFormat
	}
	if tpl.Schema == 0 {
		tpl.Schema = SchemaVersion
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if strings.TrimSpace(tpl.CreatedAt) == "" {
		tpl.CreatedAt = now
	}
	tpl.UpdatedAt = now
	return nil
}

func (m *Manager) pickUniqueTemplateSlug(base string) string {
	slug := config.Slugify(base)
	if err := config.ValidateSlug(slug); err != nil {
		slug = "custom-kit-" + randomHex(3)
	}
	candidate := slug
	for n := 2; n <= 99; n++ {
		if _, err := os.Stat(m.templatePath(candidate)); errors.Is(err, os.ErrNotExist) {
			return candidate
		}
		candidate = fmt.Sprintf("%s-%d", slug, n)
	}
	return slug + "-" + randomHex(3)
}

// SaveAsTemplate captures an existing AppProject as a clean reusable custom starter kit
// under <HOME>/templates/<slug>.json.
func (m *Manager) SaveAsTemplate(p ipc.TemplateSaveParams) (CustomTemplateMeta, error) {
	if err := config.ValidateSlug(p.AppSlug); err != nil {
		return CustomTemplateMeta{}, err
	}
	proj, err := m.Load(p.AppSlug)
	if err != nil {
		return CustomTemplateMeta{}, err
	}
	name := strings.TrimSpace(p.Name)
	if name == "" {
		name = proj.Name + " Kit"
	}
	var slug string
	var prevCreatedAt string
	if overwrite := strings.TrimSpace(p.OverwriteSlug); overwrite != "" {
		if err := config.ValidateSlug(overwrite); err != nil {
			return CustomTemplateMeta{}, err
		}
		if existing, loadErr := m.LoadTemplate(overwrite); loadErr == nil {
			prevCreatedAt = existing.CreatedAt
		}
		slug = overwrite
	} else {
		slug = m.pickUniqueTemplateSlug(name)
	}
	tpl := ScrubProjectForTemplate(proj, slug, name, p.Description, p.Category)
	if prevCreatedAt != "" {
		tpl.CreatedAt = prevCreatedAt
	}
	if tpl.SourceKit == "" && strings.HasPrefix(strings.TrimSpace(proj.StarterKit), "custom:") {
		parentSlug := strings.TrimPrefix(strings.TrimSpace(proj.StarterKit), "custom:")
		if parent, loadErr := m.LoadTemplate(parentSlug); loadErr == nil {
			tpl.SourceKit = parent.ResolvedSampleKit()
		}
	}
	if err := validateAndScrubTemplate(&tpl); err != nil {
		return CustomTemplateMeta{}, err
	}
	if err := os.MkdirAll(m.resolveTemplatesDir(), 0o700); err != nil {
		return CustomTemplateMeta{}, err
	}
	if err := writeJSONAtomic(m.templatePath(slug), tpl); err != nil {
		return CustomTemplateMeta{}, err
	}
	return tpl.Meta(), nil
}

// ListTemplates returns all saved custom starter kits sorted newest-first.
func (m *Manager) ListTemplates() ([]CustomTemplateMeta, error) {
	dir := m.resolveTemplatesDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []CustomTemplateMeta{}, nil
		}
		return nil, err
	}
	out := make([]CustomTemplateMeta, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".json") {
			continue
		}
		raw, rErr := os.ReadFile(filepath.Join(dir, e.Name()))
		if rErr != nil || len(raw) == 0 || len(raw) > maxTemplateFileBytes {
			continue
		}
		raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
		var tpl CustomTemplate
		if json.Unmarshal(raw, &tpl) != nil || strings.TrimSpace(tpl.Slug) == "" || len(tpl.Screens) == 0 {
			continue
		}
		out = append(out, tpl.Meta())
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].UpdatedAt != out[j].UpdatedAt {
			return out[i].UpdatedAt > out[j].UpdatedAt
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// LoadTemplate reads one custom starter kit from <HOME>/templates/<slug>.json.
func (m *Manager) LoadTemplate(slug string) (CustomTemplate, error) {
	if err := config.ValidateSlug(slug); err != nil {
		return CustomTemplate{}, err
	}
	raw, err := os.ReadFile(m.templatePath(slug))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return CustomTemplate{}, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Custom starter kit %q was not found.", slug), "", false)
		}
		return CustomTemplate{}, err
	}
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	var tpl CustomTemplate
	if err := json.Unmarshal(raw, &tpl); err != nil {
		return CustomTemplate{}, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Custom starter kit %q could not be read and may be damaged.", slug), "", false)
	}
	if err := validateAndScrubTemplate(&tpl); err != nil {
		return CustomTemplate{}, err
	}
	return tpl, nil
}

// DeleteTemplate permanently deletes <HOME>/templates/<slug>.json.
func (m *Manager) DeleteTemplate(slug string) error {
	if err := config.ValidateSlug(slug); err != nil {
		return err
	}
	path := m.templatePath(slug)
	if err := os.Remove(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Custom starter kit %q was not found.", slug), "", false)
		}
		return err
	}
	return nil
}

// ExportTemplateFile writes a clean .p2akit.json file for sharing or agency reuse.
func (m *Manager) ExportTemplateFile(slug, outputPath string) (TemplateExportResult, error) {
	tpl, err := m.LoadTemplate(slug)
	if err != nil {
		return TemplateExportResult{}, err
	}
	dest := strings.TrimSpace(outputPath)
	if dest == "" {
		kitsDir := filepath.Join(m.exportsDir, "kits")
		if err := os.MkdirAll(kitsDir, 0o700); err != nil {
			return TemplateExportResult{}, err
		}
		dest = filepath.Join(kitsDir, tpl.Slug+".p2akit.json")
	} else {
		if !strings.HasSuffix(strings.ToLower(dest), ".p2akit.json") {
			if strings.HasSuffix(strings.ToLower(dest), ".json") {
				dest = dest[:len(dest)-len(".json")]
			}
			dest += ".p2akit.json"
		}
	}
	dirValidated, err := config.ValidateExportDir(filepath.Dir(dest))
	if err != nil {
		return TemplateExportResult{}, err
	}
	dest = filepath.Join(dirValidated, filepath.Base(dest))
	data, err := json.MarshalIndent(tpl, "", "  ")
	if err != nil {
		return TemplateExportResult{}, err
	}
	if err := config.WriteFileAtomic(dest, data, 0o600); err != nil {
		return TemplateExportResult{}, err
	}
	return TemplateExportResult{
		Slug:       tpl.Slug,
		Name:       tpl.Name,
		OutputPath: dest,
		SizeBytes:  int64(len(data)),
	}, nil
}

// ImportTemplateFile validates, scrubs, and installs a shared .p2akit.json file into <HOME>/templates/.
func (m *Manager) ImportTemplateFile(sourcePath string) (CustomTemplateMeta, error) {
	cleanedPath, err := config.ValidateLocalFilePath(sourcePath, ".json")
	if err != nil {
		return CustomTemplateMeta{}, err
	}
	fi, err := os.Lstat(cleanedPath)
	if err != nil || fi.IsDir() {
		return CustomTemplateMeta{}, ipc.NewError(ipc.CodeInvalidArgument, "Selected starter kit file could not be opened.", "Choose a valid starter kit file exported from Press2App.", false)
	}
	if fi.Size() <= 0 || fi.Size() > maxTemplateFileBytes {
		return CustomTemplateMeta{}, ipc.NewError(ipc.CodeInvalidArgument, "Starter kit file must be a non-empty file under 4 MB.", "", false)
	}
	raw, err := os.ReadFile(cleanedPath)
	if err != nil {
		return CustomTemplateMeta{}, err
	}
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	if ipc.ContainsAnySecret(string(raw)) {
		return CustomTemplateMeta{}, ipc.NewError(ipc.CodeSecretRejected, "Starter kit file contains private API keys or WooCommerce admin secrets and was rejected.", "", false)
	}
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	var tpl CustomTemplate
	if err := json.Unmarshal(raw, &tpl); err != nil {
		return CustomTemplateMeta{}, ipc.NewError(ipc.CodeInvalidArgument, "This file is not a valid Press2App starter kit.", "Choose a starter kit file exported from Press2App.", false)
	}
	if err := validateAndScrubTemplate(&tpl); err != nil {
		return CustomTemplateMeta{}, err
	}
	slugBase := tpl.Slug
	if strings.TrimSpace(slugBase) == "" {
		slugBase = tpl.Name
	}
	tpl.Slug = m.pickUniqueTemplateSlug(slugBase)
	if err := os.MkdirAll(m.resolveTemplatesDir(), 0o700); err != nil {
		return CustomTemplateMeta{}, err
	}
	if err := writeJSONAtomic(m.templatePath(tpl.Slug), tpl); err != nil {
		return CustomTemplateMeta{}, err
	}
	return tpl.Meta(), nil
}

// BuildProjectFromTemplate constructs a fresh AppProject initialized from a saved CustomTemplate.
func BuildProjectFromTemplate(tpl CustomTemplate, slug, name, sourceMode, wpURL, pressSlug, bundleID string) AppProject {
	if strings.TrimSpace(sourceMode) == "" {
		if strings.TrimSpace(wpURL) != "" {
			sourceMode = "wp_live"
		} else {
			sourceMode = "sample"
		}
	}
	cleanName := strings.TrimSpace(name)
	if cleanName == "" {
		cleanName = tpl.Name
	}
	if strings.TrimSpace(bundleID) == "" {
		bundleID = DeriveBundleIDFromDomain(wpURL, slug)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	theme := NormalizeThemeConfig(tpl.Theme)

	var screens []Screen
	if raw, err := json.Marshal(tpl.Screens); err == nil {
		_ = json.Unmarshal(raw, &screens)
	}
	tabs := make([]BottomTab, len(tpl.BottomTabs))
	copy(tabs, tpl.BottomTabs)

	splashBG := strings.TrimSpace(tpl.PublishDefaults.SplashBG)
	if splashBG == "" {
		if theme.Mode == "dark" {
			splashBG = "#0F1118"
		} else {
			splashBG = "#FFFFFF"
		}
	}
	iconAccent := strings.TrimSpace(tpl.PublishDefaults.IconAccentHex)
	if iconAccent == "" {
		iconAccent = theme.PrimaryHex
	}

	var sysScreens *SystemScreensConfig
	if tpl.SystemScreens != nil {
		if raw, err := json.Marshal(tpl.SystemScreens); err == nil {
			var s SystemScreensConfig
			if json.Unmarshal(raw, &s) == nil {
				sysScreens = &s
			}
		}
	}

	return AppProject{
		Schema:     SchemaVersion,
		Slug:       slug,
		Name:       cleanName,
		StarterKit: "custom:" + tpl.Slug,
		Theme:      theme,
		Source: DataSourceConfig{
			Mode:      sourceMode,
			WPURL:     strings.TrimSpace(wpURL),
			PressSlug: strings.TrimSpace(pressSlug),
			SiteName:  cleanName,
		},
		Publish: PublishConfig{
			BundleID:              bundleID,
			Version:               "1.0.0",
			BuildNumber:           1,
			SplashBG:              splashBG,
			IconAccentHex:         iconAccent,
			IconInitials:          makeInitials(cleanName),
			HybridCheckout:        tpl.PublishDefaults.HybridCheckout,
			OfflineCaching:        tpl.PublishDefaults.OfflineCaching,
			EnableTTS:             tpl.PublishDefaults.EnableTTS,
			EnableBarcode:         tpl.PublishDefaults.EnableBarcode,
			EnableBiometric:       tpl.PublishDefaults.EnableBiometric,
			EnableUGCReport:       tpl.PublishDefaults.EnableUGCReport,
			EnableHaptics:         tpl.PublishDefaults.EnableHaptics,
			EnableSharing:         tpl.PublishDefaults.EnableSharing,
			EnablePush:            tpl.PublishDefaults.EnablePush,
			EnableAudio:           tpl.PublishDefaults.EnableAudio,
			EnableFlashList:       tpl.PublishDefaults.EnableFlashList,
			EnableGDPRConsent:     tpl.PublishDefaults.EnableGDPRConsent,
			EnableCCPAOptOut:      tpl.PublishDefaults.EnableCCPAOptOut,
			EnableDPDPNotice:      tpl.PublishDefaults.EnableDPDPNotice,
			AudienceAgeRating:     NormalizeAudienceAgeRating(tpl.PublishDefaults.AudienceAgeRating),
			FreeShippingThreshold: tpl.PublishDefaults.FreeShippingThreshold,
		},
		BottomTabs:    tabs,
		Screens:       screens,
		SystemScreens: sysScreens,
		CreatedAt:     now,
		UpdatedAt:  now,
	}
}
