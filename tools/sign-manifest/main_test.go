package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestKeygenSignVerifyRoundtripAndTamperRejection(t *testing.T) {
	dir := t.TempDir()
	keysDir := filepath.Join(dir, "keys")

	currPub, sparePub, err := ensureDualKeypairs(keysDir)
	if err != nil {
		t.Fatalf("ensureDualKeypairs: %v", err)
	}
	if currPub == "" || sparePub == "" || currPub == sparePub {
		t.Fatalf("expected two distinct public keys, got curr=%q spare=%q", currPub, sparePub)
	}

	// Idempotent second call must preserve the exact same keys!
	currPub2, sparePub2, err := ensureDualKeypairs(keysDir)
	if err != nil {
		t.Fatalf("second ensureDualKeypairs: %v", err)
	}
	if currPub != currPub2 || sparePub != sparePub2 {
		t.Fatalf("keygen was not idempotent")
	}

	trusted := []string{currPub, sparePub}
	target := filepath.Join(dir, "SHA256SUMS.txt")
	content := []byte("0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef  SleekLocal-Press2App-v0.1.0-windows-amd64-setup.exe\n")
	if err := os.WriteFile(target, content, 0o644); err != nil {
		t.Fatal(err)
	}

	// Sign with current key and verify.
	if err := signFileWithKeys(target, "", keysDir, "", "v0.1.0", false, trusted); err != nil {
		t.Fatalf("signFileWithKeys current: %v", err)
	}
	if err := verifyFileWithKeys(target, "", trusted); err != nil {
		t.Fatalf("verifyFileWithKeys current: %v", err)
	}

	// Sign with spare rotation key and verify.
	if err := signFileWithKeys(target, "", keysDir, "", "v0.1.0", true, trusted); err != nil {
		t.Fatalf("signFileWithKeys spare: %v", err)
	}
	if err := verifyFileWithKeys(target, "", trusted); err != nil {
		t.Fatalf("verifyFileWithKeys spare: %v", err)
	}

	// Tampered file must fail verification!
	if err := os.WriteFile(target, append(content, []byte("tampered\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := verifyFileWithKeys(target, "", trusted); err == nil {
		t.Fatal("expected tampered file verification to fail")
	}
}
