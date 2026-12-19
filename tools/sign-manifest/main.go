// Command sign-manifest manages SleekLocal Press2App's dual Ed25519 Minisign release keys:
//   - `-keygen`: loads or creates current + spare Ed25519 keypairs in gitignored .local/keys/
//     and prints the two public keys to embed in internal/updater/minisign.go.
//   - `-sign-file <path>`: signs any release artifact (e.g. SHA256SUMS.txt) using
//     SLEEK_MINISIGN_KEY (in CI) or .local/keys/minisign-current.key, then self-verifies
//     against embedded updater.DefaultTrustedPublicKeys.
//   - `-verify-file <path>`: verifies a file against its .minisig signature using
//     embedded updater.DefaultTrustedPublicKeys.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/updater"
)

func main() {
	var (
		keysDir    string
		sigPath    string
		signFile   string
		verifyFile string
		keyFile    string
		versionTag string
		keygen     bool
		useSpare   bool
	)
	flag.StringVar(&keysDir, "keys-dir", filepath.Join(".local", "keys"), "Directory for offline private keys (must be gitignored)")
	flag.StringVar(&sigPath, "sig", "", "Signature path (default: <target>.minisig)")
	flag.StringVar(&signFile, "sign-file", "", "Sign a single file (e.g. SHA256SUMS.txt) -> <path>.minisig")
	flag.StringVar(&verifyFile, "verify-file", "", "Verify a single file against its .minisig using embedded DefaultTrustedPublicKeys")
	flag.StringVar(&keyFile, "key-file", "", "Optional explicit private key file path for -sign-file")
	flag.StringVar(&versionTag, "version", "", "Optional release version tag embedded into the Minisign trusted comment (e.g. v0.1.0)")
	flag.BoolVar(&keygen, "keygen", false, "Generate (or load existing) dual current + spare Ed25519 keypairs in -keys-dir")
	flag.BoolVar(&useSpare, "use-spare", false, "Sign with the spare rotation key instead of the current key")
	flag.Parse()

	switch {
	case verifyFile != "":
		if err := verifyFileWithKeys(verifyFile, sigPath, updater.DefaultTrustedPublicKeys); err != nil {
			fatalf("%v", err)
		}
	case signFile != "":
		if err := signFileWithKeys(signFile, sigPath, keysDir, keyFile, versionTag, useSpare, updater.DefaultTrustedPublicKeys); err != nil {
			fatalf("%v", err)
		}
	case keygen:
		currPub, sparePub, err := ensureDualKeypairs(keysDir)
		if err != nil {
			fatalf("%v", err)
		}
		fmt.Printf("Dual Ed25519 Minisign keys ready in %s (gitignored!):\n", keysDir)
		fmt.Printf("  Current pubkey: %s\n", currPub)
		fmt.Printf("  Spare pubkey:   %s\n", sparePub)
	default:
		flag.Usage()
		os.Exit(2)
	}
}

func ensureDualKeypairs(keysDir string) (currPub, sparePub string, err error) {
	if err := os.MkdirAll(keysDir, 0o700); err != nil {
		return "", "", fmt.Errorf("mkdir %s: %w", keysDir, err)
	}
	currKP, err := loadOrCreateKey(filepath.Join(keysDir, "minisign-current.key"))
	if err != nil {
		return "", "", err
	}
	spareKP, err := loadOrCreateKey(filepath.Join(keysDir, "minisign-spare.key"))
	if err != nil {
		return "", "", err
	}
	currPub = updater.FormatMinisignPublicKey(currKP.KeyID, currKP.PublicKey)
	sparePub = updater.FormatMinisignPublicKey(spareKP.KeyID, spareKP.PublicKey)

	if err := os.WriteFile(
		filepath.Join(keysDir, "minisign-current.pub"),
		[]byte("untrusted comment: SleekLocal Press2App current release public key\n"+currPub+"\n"),
		0o600,
	); err != nil {
		return "", "", err
	}
	if err := os.WriteFile(
		filepath.Join(keysDir, "minisign-spare.pub"),
		[]byte("untrusted comment: SleekLocal Press2App spare rotation public key\n"+sparePub+"\n"),
		0o600,
	); err != nil {
		return "", "", err
	}
	return currPub, sparePub, nil
}

func signFileWithKeys(targetPath, sigPath, keysDir, keyFile, versionTag string, useSpare bool, trustedPubKeys []string) error {
	if sigPath == "" {
		sigPath = targetPath + ".minisig"
	}
	kp, label, err := loadSigningKey(keysDir, keyFile, useSpare)
	if err != nil {
		return err
	}
	payload, err := os.ReadFile(targetPath)
	if err != nil {
		return fmt.Errorf("read %s: %w", targetPath, err)
	}
	base := filepath.Base(targetPath)
	trustedComment := fmt.Sprintf("timestamp:%d\tfile:%s\tkey:%s", time.Now().UTC().Unix(), base, label)
	if cleanVer := strings.TrimSpace(versionTag); cleanVer != "" {
		trustedComment += "\tversion:" + cleanVer
	}
	sigBytes, err := updater.SignMinisign(payload, kp, fmt.Sprintf("SleekLocal Press2App %s minisign signature", base), trustedComment)
	if err != nil {
		return fmt.Errorf("sign %s: %w", targetPath, err)
	}
	if err := os.WriteFile(sigPath, sigBytes, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", sigPath, err)
	}
	idx, comment, err := updater.VerifyMinisignAny(payload, sigBytes, trustedPubKeys)
	if err != nil {
		return fmt.Errorf("self-verify against embedded trusted public keys failed: %w", err)
	}
	fmt.Printf("Signed %s -> %s (verified against embedded key #%d: %s)\n", targetPath, sigPath, idx+1, comment)
	return nil
}

func verifyFileWithKeys(targetPath, sigPath string, trustedPubKeys []string) error {
	if sigPath == "" {
		sigPath = targetPath + ".minisig"
	}
	payload, err := os.ReadFile(targetPath)
	if err != nil {
		return fmt.Errorf("read %s: %w", targetPath, err)
	}
	sigBytes, err := os.ReadFile(sigPath)
	if err != nil {
		return fmt.Errorf("read %s: %w", sigPath, err)
	}
	idx, comment, err := updater.VerifyMinisignAny(payload, sigBytes, trustedPubKeys)
	if err != nil {
		return fmt.Errorf("verification failed for %s: %w", targetPath, err)
	}
	fmt.Printf("Verified %s with %s (embedded key #%d: %s)\n", targetPath, sigPath, idx+1, comment)
	return nil
}

func loadSigningKey(keysDir, keyFile string, useSpare bool) (updater.MinisignPrivateKey, string, error) {
	if envKey := strings.TrimSpace(os.Getenv("SLEEK_MINISIGN_KEY")); envKey != "" && keyFile == "" {
		kp, err := updater.ParsePrivateKey(envKey)
		if err != nil {
			return updater.MinisignPrivateKey{}, "", fmt.Errorf("parse SLEEK_MINISIGN_KEY env: %w", err)
		}
		return kp, "env", nil
	}
	label := "current"
	if keyFile == "" {
		if useSpare {
			keyFile = filepath.Join(keysDir, "minisign-spare.key")
			label = "spare"
		} else {
			keyFile = filepath.Join(keysDir, "minisign-current.key")
		}
	} else {
		label = filepath.Base(keyFile)
	}
	raw, err := os.ReadFile(keyFile)
	if err != nil {
		return updater.MinisignPrivateKey{}, "", fmt.Errorf("read private key %s: %w", keyFile, err)
	}
	kp, err := updater.ParsePrivateKey(string(raw))
	if err != nil {
		return updater.MinisignPrivateKey{}, "", fmt.Errorf("parse private key %s: %w", keyFile, err)
	}
	return kp, label, nil
}

func loadOrCreateKey(path string) (updater.MinisignPrivateKey, error) {
	if raw, err := os.ReadFile(path); err == nil {
		kp, pErr := updater.ParsePrivateKey(string(raw))
		if pErr != nil {
			return updater.MinisignPrivateKey{}, fmt.Errorf("parse %s: %w", path, pErr)
		}
		return kp, nil
	}
	kp, err := updater.GenerateMinisignKeyPair()
	if err != nil {
		return updater.MinisignPrivateKey{}, fmt.Errorf("generate keypair: %w", err)
	}
	if err := os.WriteFile(path, []byte(updater.EncodePrivateKey(kp)), 0o600); err != nil {
		return updater.MinisignPrivateKey{}, fmt.Errorf("write %s: %w", path, err)
	}
	return kp, nil
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "sign-manifest error: "+format+"\n", args...)
	os.Exit(1)
}
