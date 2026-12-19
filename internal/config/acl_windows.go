//go:build windows

package config

import (
	"fmt"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// ProtectHomeACL applies a protected DACL to homeDir so only the current user,
// LocalSystem (SY), and BUILTIN\Administrators (BA) have full access.
func ProtectHomeACL(homeDir string) error {
	cleanHome := filepath.Clean(homeDir)
	if cleanHome == "" || cleanHome == "." {
		return fmt.Errorf("invalid home directory %q", homeDir)
	}

	tok, err := windows.OpenCurrentProcessToken()
	if err != nil {
		return fmt.Errorf("open current process token: %w", err)
	}
	defer tok.Close()

	tu, err := tok.GetTokenUser()
	if err != nil {
		return fmt.Errorf("get token user SID: %w", err)
	}
	userSID := tu.User.Sid.String()
	if userSID == "" {
		return fmt.Errorf("empty current user SID")
	}

	sddl := fmt.Sprintf("D:P(A;OICI;FA;;;%s)(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)", userSID)
	if curSD, getErr := windows.GetNamedSecurityInfo(cleanHome, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION); getErr == nil && curSD != nil {
		curStr := curSD.String()
		wantAI := strings.Replace(sddl, "D:P(", "D:PAI(", 1)
		if curStr == sddl || curStr == wantAI {
			return nil
		}
	}
	sd, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return fmt.Errorf("build protected DACL: %w", err)
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return fmt.Errorf("extract DACL: %w", err)
	}
	if dacl == nil {
		return fmt.Errorf("nil DACL")
	}

	if err := windows.SetNamedSecurityInfo(
		cleanHome,
		windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
		nil,
		nil,
		dacl,
		nil,
	); err != nil {
		return fmt.Errorf("SetNamedSecurityInfo(%s): %w", cleanHome, err)
	}
	return nil
}
