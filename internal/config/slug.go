package config

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"golang.org/x/text/unicode/norm"
)

var slugPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{1,38}$`)

var reservedSlugs = map[string]struct{}{
	"con": {}, "prn": {}, "aux": {}, "nul": {},
	"com0": {}, "com1": {}, "com2": {}, "com3": {}, "com4": {}, "com5": {},
	"com6": {}, "com7": {}, "com8": {}, "com9": {},
	"lpt0": {}, "lpt1": {}, "lpt2": {}, "lpt3": {}, "lpt4": {}, "lpt5": {},
	"lpt6": {}, "lpt7": {}, "lpt8": {}, "lpt9": {},
	"admin": {}, "root": {}, "sys": {}, "default": {}, "all": {}, "new": {},
}

// ValidateSlug enforces ^[a-z][a-z0-9-]{1,38}$ and rejects Windows reserved device names.
func ValidateSlug(slug string) error {
	if !slugPattern.MatchString(slug) {
		return ipc.NewError(
			ipc.CodeInvalidSlug,
			fmt.Sprintf("Invalid app slug %q: must be 2-39 lowercase letters, digits, or hyphens and start with a letter.", slug),
			"Choose a slug like `my-shop` or `daily-news`.",
			false,
		)
	}
	if slug[len(slug)-1] == '-' {
		return ipc.NewError(
			ipc.CodeInvalidSlug,
			fmt.Sprintf("Invalid app slug %q: cannot end with a hyphen.", slug),
			"Choose a slug ending in a letter or digit.",
			false,
		)
	}
	if _, reserved := reservedSlugs[slug]; reserved {
		return ipc.NewError(
			ipc.CodeInvalidSlug,
			fmt.Sprintf("Invalid app slug %q: reserved system name.", slug),
			"Choose a non-reserved app slug like `my-store`.",
			false,
		)
	}
	return nil
}

// Slugify converts a display name or hostname into a valid Press2App slug.
func Slugify(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.TrimPrefix(s, "https://")
	s = strings.TrimPrefix(s, "http://")
	s = strings.TrimPrefix(s, "www.")
	if idx := strings.IndexAny(s, "/:?#"); idx >= 0 {
		s = s[:idx]
	}
	s = strings.TrimSuffix(s, ".test")
	s = strings.TrimSuffix(s, ".local")
	// Fold Latin diacritics (e.g. "Café Élégant" -> "cafe-elegant") before ASCII filtering.
	s = norm.NFD.String(s)
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "my-app"
	}
	// Prepend "app-" BEFORE truncating max length so digit-leading or 1-char names can never overflow ValidateSlug.
	if len(out) < 2 || out[0] < 'a' || out[0] > 'z' {
		out = "app-" + out
	}
	if len(out) > 36 {
		out = strings.TrimRight(out[:36], "-")
	}
	out = strings.TrimRight(out, "-")
	if len(out) < 2 {
		out = "my-app"
	}
	if _, reserved := reservedSlugs[out]; reserved {
		out = out + "-app"
	}
	return out
}
