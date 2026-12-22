package androidbuild

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
)

const (
	// RequiredJavaMajor is the minimum JDK major version required by Android Gradle Plugin 8+ / Expo SDK 58.
	RequiredJavaMajor = 17
	// CompileAndroidAPI is the Android SDK compileSdkVersion pinned by exported Expo SDK 58 projects.
	CompileAndroidAPI = 37
	// TargetAndroidAPI is the Google Play 2026 targetSdkVersion requirement (Android 16 / API 36).
	TargetAndroidAPI = 36
	// TargetAndroidNDK is the Android NDK r28 LTS version pinned for 16 KB ELF page alignment.
	TargetAndroidNDK = "28.2.13676358"
	// GradleOptsSafe enforces strict low-RAM single-worker caps for 8 GB laptops and stable TLSv1.2 Maven downloads.
	GradleOptsSafe = "-Xmx1536m -Dorg.gradle.daemon=false -Dorg.gradle.workers.max=1 -Djdk.tls.client.protocols=TLSv1.2"
	// NodeOptionsSafe caps Node.js heap during expo prebuild.
	NodeOptionsSafe = "--max-old-space-size=1024"
	// SafeCapsSummary is the concise badge copy displayed in 3. Publish -> Android.
	SafeCapsSummary = "1.5 GB Heap · 1 Worker · Below-Normal CPU"
	// BelowNormalPriorityClass matches Win32 BELOW_NORMAL_PRIORITY_CLASS (0x00004000).
	BelowNormalPriorityClass uint32 = 0x00004000
)

var (
	javaQuotedVersionRe = regexp.MustCompile(`"(\d+)(?:\.(\d+))?(?:\.(\d+))?[^"]*"`)
	javaBareVersionRe   = regexp.MustCompile(`(?i)(?:openjdk|java)\s+(\d+)(?:\.(\d+))?(?:\.(\d+))?`)
)

// ToolchainItem summarizes a single offline Android build prerequisite with plain-English status and hint.
type ToolchainItem struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Status      string `json:"status"` // "ok", "missing", "outdated", "incomplete"
	Ready       bool   `json:"ready"`
	Version     string `json:"version,omitempty"`
	Path        string `json:"path,omitempty"`
	Detail      string `json:"detail"`
	InstallHint string `json:"install_hint,omitempty"`
}

// AndroidSDKComponents reports exact component presence inside the detected Android SDK root.
type AndroidSDKComponents struct {
	Root             string   `json:"root,omitempty"`
	Portable         bool     `json:"portable"`
	HasPlatformTools bool     `json:"has_platform_tools"`
	HasCmdlineTools  bool     `json:"has_cmdline_tools"`
	HasBuildTools    bool     `json:"has_build_tools"`
	BuildToolsVer    string   `json:"build_tools_version,omitempty"`
	HasPlatform36    bool     `json:"has_platform_36"`
	HasPlatform37    bool     `json:"has_platform_37"`
	HasNDK           bool     `json:"has_ndk"`
	NDKVer           string   `json:"ndk_version,omitempty"`
	Missing          []string `json:"missing"`
}

// ToolchainStatus reports offline local Android CLI build readiness without requiring 15 GB Android Studio.
type ToolchainStatus struct {
	Ready           bool                 `json:"ready"`
	Summary         string               `json:"summary"`
	JavaReady       bool                 `json:"java_ready"`
	JavaVersion     string               `json:"java_version,omitempty"`
	JavaMajor       int                  `json:"java_major,omitempty"`
	JavaHome        string               `json:"java_home,omitempty"`
	AndroidSDKReady bool                 `json:"android_sdk_ready"`
	AndroidSDKRoot  string               `json:"android_sdk_root,omitempty"`
	AndroidSDK      AndroidSDKComponents `json:"android_sdk"`
	NodeReady       bool                 `json:"node_ready"`
	NodeVersion     string               `json:"node_version,omitempty"`
	NodePath        string               `json:"node_path,omitempty"`
	PortableSDKDir  string               `json:"portable_sdk_dir"`
	SafeCaps        string               `json:"safe_caps"`
	GradleOpts      string               `json:"gradle_opts"`
	Items           []ToolchainItem      `json:"items"`
	Hints           []string             `json:"hints"`
	CheckedAt       string               `json:"checked_at"`
}

// ToolchainProbeDeps injects OS lookups so DetectToolchainWithDeps can be tested deterministically.
type ToolchainProbeDeps struct {
	Getenv      func(string) string
	LookPath    func(string) (string, error)
	RunCombined func(exe string, args ...string) (string, error)
}

// PortableAndroidSDKDir returns <SLPRESS2APP_HOME>\runtimes\android-sdk.
func PortableAndroidSDKDir(paths config.Paths) string {
	if strings.TrimSpace(paths.RuntimesDir) == "" {
		return filepath.Join("runtimes", "android-sdk")
	}
	return filepath.Join(paths.RuntimesDir, "android-sdk")
}

// DetectToolchain checks JDK 17+, Android SDK API 36 (including portable <HOME>\runtimes\android-sdk\),
// and Node.js availability without forcing an Android Studio download.
func DetectToolchain(paths config.Paths) ToolchainStatus {
	return DetectToolchainWithDeps(paths, ToolchainProbeDeps{
		Getenv:   os.Getenv,
		LookPath: exec.LookPath,
		RunCombined: func(exe string, args ...string) (string, error) {
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			defer cancel()
			out, err := exec.CommandContext(ctx, exe, args...).CombinedOutput()
			return strings.TrimSpace(string(out)), err
		},
	})
}

// DetectToolchainWithDeps runs toolchain detection using injected environment and command probes.
func DetectToolchainWithDeps(paths config.Paths, deps ToolchainProbeDeps) ToolchainStatus {
	if deps.Getenv == nil {
		deps.Getenv = os.Getenv
	}
	if deps.LookPath == nil {
		deps.LookPath = exec.LookPath
	}
	if deps.RunCombined == nil {
		deps.RunCombined = func(exe string, args ...string) (string, error) {
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			defer cancel()
			out, err := exec.CommandContext(ctx, exe, args...).CombinedOutput()
			return strings.TrimSpace(string(out)), err
		}
	}

	portableSDK := PortableAndroidSDKDir(paths)
	st := ToolchainStatus{
		PortableSDKDir: portableSDK,
		SafeCaps:       SafeCapsSummary,
		GradleOpts:     GradleOptsSafe,
		Items:          make([]ToolchainItem, 0, 3),
		Hints:          []string{},
		CheckedAt:      time.Now().UTC().Format(time.RFC3339),
	}

	// 1. Detect JDK 17+ via JAVA_HOME or PATH java.
	javaItem, javaHome, javaVer, javaMajor := detectJDK(deps)
	st.JavaReady = javaItem.Ready
	st.JavaVersion = javaVer
	st.JavaMajor = javaMajor
	st.JavaHome = javaHome
	st.Items = append(st.Items, javaItem)
	if !javaItem.Ready && javaItem.InstallHint != "" {
		st.Hints = append(st.Hints, javaItem.InstallHint)
	}

	// 2. Detect Android SDK API 36 via portable <HOME>\runtimes\android-sdk\, ANDROID_HOME, ANDROID_SDK_ROOT, or standard AppData fallback.
	sdkItem, sdkComp := detectAndroidSDK(portableSDK, deps.Getenv)
	st.AndroidSDKReady = sdkItem.Ready
	st.AndroidSDKRoot = sdkComp.Root
	st.AndroidSDK = sdkComp
	st.Items = append(st.Items, sdkItem)
	if !sdkItem.Ready && sdkItem.InstallHint != "" {
		st.Hints = append(st.Hints, sdkItem.InstallHint)
	}

	// 3. Detect Node.js + npm for `expo prebuild --platform android`.
	nodeItem, nodeVer, nodePath := detectNode(deps)
	st.NodeReady = nodeItem.Ready
	st.NodeVersion = nodeVer
	st.NodePath = nodePath
	st.Items = append(st.Items, nodeItem)
	if !nodeItem.Ready && nodeItem.InstallHint != "" {
		st.Hints = append(st.Hints, nodeItem.InstallHint)
	}

	st.Ready = st.JavaReady && st.AndroidSDKReady && st.NodeReady
	if st.Ready {
		st.Summary = fmt.Sprintf("Offline local Android CLI ready (JDK %d · Android SDK API %d · Node %s).", st.JavaMajor, TargetAndroidAPI, nonEmptyOr(st.NodeVersion, "LTS"))
	} else {
		missingLabels := []string{}
		for _, it := range st.Items {
			if !it.Ready {
				missingLabels = append(missingLabels, it.Label)
			}
		}
		st.Summary = fmt.Sprintf("Missing %s for offline local builds. Free Cloud Build works immediately with 0 local installs.", strings.Join(missingLabels, ", "))
	}
	return st
}

// ParseJavaMajorVersion extracts the numeric major version and clean version string from `java -version` output.
// Handles modern releases ("17.0.12", "21.0.4", "23") as well as legacy "1.8.0_402" (major 8).
func ParseJavaMajorVersion(versionOutput string) (int, string) {
	if strings.TrimSpace(versionOutput) == "" {
		return 0, ""
	}
	if m := javaQuotedVersionRe.FindStringSubmatch(versionOutput); len(m) >= 2 {
		raw := strings.Trim(m[0], `"`)
		maj, err := strconv.Atoi(m[1])
		if err == nil {
			if maj == 1 && len(m) >= 3 && m[2] != "" {
				if legacyMaj, lErr := strconv.Atoi(m[2]); lErr == nil {
					return legacyMaj, raw
				}
			}
			return maj, raw
		}
	}
	if m := javaBareVersionRe.FindStringSubmatch(versionOutput); len(m) >= 2 {
		maj, err := strconv.Atoi(m[1])
		if err == nil {
			raw := m[1]
			if len(m) >= 3 && m[2] != "" {
				raw += "." + m[2]
				if len(m) >= 4 && m[3] != "" {
					raw += "." + m[3]
				}
			}
			if maj == 1 && len(m) >= 3 && m[2] != "" {
				if legacyMaj, lErr := strconv.Atoi(m[2]); lErr == nil {
					return legacyMaj, raw
				}
			}
			return maj, raw
		}
	}
	return 0, ""
}

func detectJDK(deps ToolchainProbeDeps) (ToolchainItem, string, string, int) {
	hint := "Install Eclipse Temurin JDK 17 LTS (~180 MB, no Android Studio needed): winget install EclipseAdoptium.Temurin.17.JDK"
	javaHome := strings.TrimSpace(deps.Getenv("JAVA_HOME"))
	var javaExe string

	if javaHome != "" {
		cand := filepath.Join(javaHome, "bin", "java.exe")
		if fi, err := os.Stat(cand); err == nil && !fi.IsDir() {
			javaExe = cand
		}
	}
	if javaExe == "" {
		if p, err := deps.LookPath("java"); err == nil && p != "" {
			javaExe = p
			if javaHome == "" {
				// Infer JAVA_HOME from <JAVA_HOME>\bin\java.exe if standard layout.
				binDir := filepath.Dir(p)
				if strings.EqualFold(filepath.Base(binDir), "bin") {
					javaHome = filepath.Dir(binDir)
				}
			}
		}
	}

	if javaExe == "" {
		return ToolchainItem{
			ID:          "jdk",
			Label:       "JDK 17+",
			Status:      "missing",
			Ready:       false,
			Detail:      "JAVA_HOME is not set and java was not found on PATH.",
			InstallHint: hint,
		}, "", "", 0
	}

	out, err := deps.RunCombined(javaExe, "-version")
	major, ver := ParseJavaMajorVersion(out)
	if err != nil && major == 0 {
		return ToolchainItem{
			ID:          "jdk",
			Label:       "JDK 17+",
			Status:      "missing",
			Ready:       false,
			Path:        javaHome,
			Detail:      fmt.Sprintf("Found %s but `java -version` failed.", javaExe),
			InstallHint: hint,
		}, javaHome, "", 0
	}
	if major < RequiredJavaMajor {
		return ToolchainItem{
			ID:          "jdk",
			Label:       "JDK 17+",
			Status:      "outdated",
			Ready:       false,
			Version:     ver,
			Path:        javaHome,
			Detail:      fmt.Sprintf("Detected Java %s (major %d). Android Gradle Plugin requires JDK %d or newer.", nonEmptyOr(ver, "unknown"), major, RequiredJavaMajor),
			InstallHint: hint,
		}, javaHome, ver, major
	}

	return ToolchainItem{
		ID:      "jdk",
		Label:   "JDK 17+",
		Status:  "ok",
		Ready:   true,
		Version: ver,
		Path:    javaHome,
		Detail:  fmt.Sprintf("JDK %s detected (%s).", ver, nonEmptyOr(javaHome, javaExe)),
	}, javaHome, ver, major
}

func detectAndroidSDK(portableSDK string, getenv func(string) string) (ToolchainItem, AndroidSDKComponents) {
	type sdkCandidate struct {
		root     string
		portable bool
	}
	candidates := []sdkCandidate{}
	seen := map[string]bool{}
	addCand := func(p string, portable bool) {
		p = strings.TrimSpace(p)
		if p == "" {
			return
		}
		clean := filepath.Clean(p)
		key := strings.ToLower(clean)
		if seen[key] {
			return
		}
		seen[key] = true
		candidates = append(candidates, sdkCandidate{root: clean, portable: portable})
	}

	// Prefer portable <HOME>\runtimes\android-sdk\, then ANDROID_HOME, ANDROID_SDK_ROOT, then default AppData SDK.
	addCand(portableSDK, true)
	addCand(getenv("ANDROID_HOME"), false)
	addCand(getenv("ANDROID_SDK_ROOT"), false)
	if localApp := strings.TrimSpace(getenv("LOCALAPPDATA")); localApp != "" {
		addCand(filepath.Join(localApp, "Android", "Sdk"), false)
	}

	var best AndroidSDKComponents
	bestScore := -1

	for _, cand := range candidates {
		fi, err := os.Stat(cand.root)
		if err != nil || !fi.IsDir() {
			continue
		}
		comp := inspectAndroidSDKDir(cand.root, cand.portable)
		score := sdkComponentScore(comp)
		if score > bestScore {
			best = comp
			bestScore = score
		}
		if len(comp.Missing) == 0 {
			break
		}
	}

	installHint := fmt.Sprintf(
		"No 15 GB Android Studio needed: unzip Google's ~150 MB Android Command-Line Tools into %s\\cmdline-tools\\latest and run `sdkmanager \"platform-tools\" \"platforms;android-%d\" \"build-tools;%d.0.0\" \"ndk;%s\"`.",
		portableSDK, CompileAndroidAPI, CompileAndroidAPI, TargetAndroidNDK,
	)

	if bestScore < 0 {
		comp := AndroidSDKComponents{
			Portable: true,
			Missing: []string{
				"platform-tools",
				"cmdline-tools",
				"build-tools",
				fmt.Sprintf("platforms/android-%d", CompileAndroidAPI),
				"ndk/" + TargetAndroidNDK,
			},
		}
		return ToolchainItem{
			ID:          "android_sdk",
			Label:       fmt.Sprintf("Android SDK API %d", CompileAndroidAPI),
			Status:      "missing",
			Ready:       false,
			Detail:      fmt.Sprintf("No Android SDK found in %s, ANDROID_HOME, or ANDROID_SDK_ROOT.", portableSDK),
			InstallHint: installHint,
		}, comp
	}

	if len(best.Missing) > 0 {
		return ToolchainItem{
			ID:          "android_sdk",
			Label:       fmt.Sprintf("Android SDK API %d", CompileAndroidAPI),
			Status:      "incomplete",
			Ready:       false,
			Version:     best.BuildToolsVer,
			Path:        best.Root,
			Detail:      fmt.Sprintf("SDK found at %s, missing: %s.", best.Root, strings.Join(best.Missing, ", ")),
			InstallHint: installHint,
		}, best
	}

	verLabel := fmt.Sprintf("API %d", CompileAndroidAPI)
	if best.BuildToolsVer != "" {
		verLabel = fmt.Sprintf("API %d · bt %s", CompileAndroidAPI, best.BuildToolsVer)
	}
	return ToolchainItem{
		ID:      "android_sdk",
		Label:   fmt.Sprintf("Android SDK API %d", CompileAndroidAPI),
		Status:  "ok",
		Ready:   true,
		Version: verLabel,
		Path:    best.Root,
		Detail:  fmt.Sprintf("Android SDK ready at %s (platform-tools, cmdline-tools, build-tools %s, android-%d, ndk %s).", best.Root, best.BuildToolsVer, CompileAndroidAPI, best.NDKVer),
	}, best
}

func inspectAndroidSDKDir(root string, portable bool) AndroidSDKComponents {
	comp := AndroidSDKComponents{
		Root:     root,
		Portable: portable,
		Missing:  []string{},
	}

	if dirExists(filepath.Join(root, "platform-tools")) {
		comp.HasPlatformTools = true
	} else {
		comp.Missing = append(comp.Missing, "platform-tools")
	}

	if dirExists(filepath.Join(root, "cmdline-tools")) {
		comp.HasCmdlineTools = true
	} else {
		comp.Missing = append(comp.Missing, "cmdline-tools")
	}

	if btVer := latestSubdirName(filepath.Join(root, "build-tools")); btVer != "" {
		comp.HasBuildTools = true
		comp.BuildToolsVer = btVer
	} else {
		comp.Missing = append(comp.Missing, "build-tools")
	}

	compilePlat := fmt.Sprintf("android-%d", CompileAndroidAPI)
	targetPlat := fmt.Sprintf("android-%d", TargetAndroidAPI)
	hasCompilePlat := dirExists(filepath.Join(root, "platforms", compilePlat))
	hasTargetPlat := dirExists(filepath.Join(root, "platforms", targetPlat))
	comp.HasPlatform37 = hasCompilePlat
	comp.HasPlatform36 = hasCompilePlat || hasTargetPlat
	if !hasCompilePlat {
		comp.Missing = append(comp.Missing, "platforms/"+compilePlat)
	}

	if dirExists(filepath.Join(root, "ndk", TargetAndroidNDK)) {
		comp.HasNDK = true
		comp.NDKVer = TargetAndroidNDK
	} else {
		comp.Missing = append(comp.Missing, "ndk/"+TargetAndroidNDK)
	}
	return comp
}

func sdkComponentScore(c AndroidSDKComponents) int {
	score := 0
	if c.HasPlatformTools {
		score++
	}
	if c.HasCmdlineTools {
		score++
	}
	if c.HasBuildTools {
		score++
	}
	if c.HasPlatform37 {
		score += 2
	} else if c.HasPlatform36 {
		score++
	}
	if c.HasNDK {
		score += 2
	}
	return score
}

func detectNode(deps ToolchainProbeDeps) (ToolchainItem, string, string) {
	hint := "Install Node.js LTS (https://nodejs.org/en/download) so `expo prebuild --platform android` can generate the Gradle project."
	nodePath, err := deps.LookPath("node")
	if err != nil || strings.TrimSpace(nodePath) == "" {
		return ToolchainItem{
			ID:          "node",
			Label:       "Node.js LTS",
			Status:      "missing",
			Ready:       false,
			Detail:      "node was not found on PATH (needed only for `expo prebuild --platform android` and live QR preview).",
			InstallHint: hint,
		}, "", ""
	}
	if _, npmErr := deps.LookPath("npm"); npmErr != nil {
		return ToolchainItem{
			ID:          "node",
			Label:       "Node.js LTS",
			Status:      "incomplete",
			Ready:       false,
			Path:        nodePath,
			Detail:      "Found node, but npm was not found on PATH.",
			InstallHint: hint,
		}, "", nodePath
	}

	out, _ := deps.RunCombined(nodePath, "--version")
	ver := strings.TrimSpace(out)
	if nl := strings.IndexAny(ver, "\r\n"); nl >= 0 {
		ver = strings.TrimSpace(ver[:nl])
	}
	return ToolchainItem{
		ID:      "node",
		Label:   "Node.js LTS",
		Status:  "ok",
		Ready:   true,
		Version: ver,
		Path:    nodePath,
		Detail:  fmt.Sprintf("Node %s ready for Expo prebuild.", nonEmptyOr(ver, "runtime")),
	}, ver, nodePath
}

func dirExists(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir()
}

func latestSubdirName(parent string) string {
	entries, err := os.ReadDir(parent)
	if err != nil {
		return ""
	}
	names := []string{}
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		return ""
	}
	sort.Strings(names)
	return names[len(names)-1]
}

func nonEmptyOr(val, fallback string) string {
	if strings.TrimSpace(val) != "" {
		return strings.TrimSpace(val)
	}
	return fallback
}
