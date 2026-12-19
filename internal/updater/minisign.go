package updater

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/blake2b"
)

const (
	minisignAlgLegacy   = "Ed"
	minisignAlgPrehash  = "ED"
	minisignPubKeyLen   = 2 + 8 + ed25519.PublicKeySize  // 42 bytes
	minisignPrivKeyLen  = 2 + 8 + ed25519.PrivateKeySize // 74 bytes
	minisignSigBinLen   = 2 + 8 + ed25519.SignatureSize  // 74 bytes
	minisignTrustedPref = "trusted comment: "
)

// DefaultTrustedPublicKeys holds the dual-key (current + spare rotation) Minisign public keys
// embedded into SleekLocal Press2App release builds for SHA256SUMS.txt.minisig verification.
// Private keys live strictly offline / in gitignored .local/keys/ (never tracked in Git).
var DefaultTrustedPublicKeys = []string{
	// Current SleekEngine Press2App release signing key (Ed25519 / Minisign)
	"RWS4xO9Ldjod1Un16UtaZYbgCcsA5TwskG1n8a2drOX8KvCS/j3XujGz",
	// Spare rotation signing key (Ed25519 / Minisign)
	"RWT0GFw/FjJib0XOB6ozO8pQrNz2bZdGTmAalwyuwwULWm86axuRGn5c",
}

// MinisignPublicKey represents a decoded Minisign Ed25519 public key.
type MinisignPublicKey struct {
	KeyID     [8]byte
	PublicKey ed25519.PublicKey
	Raw       string
}

// MinisignPrivateKey holds an Ed25519 key pair in Minisign-compatible format (used in tests & CI signing).
type MinisignPrivateKey struct {
	KeyID      [8]byte
	PrivateKey ed25519.PrivateKey
	PublicKey  ed25519.PublicKey
}

// ParseMinisignPublicKey parses a single-line base64 Minisign public key (RW...) or 2-line .pub file.
func ParseMinisignPublicKey(input string) (MinisignPublicKey, error) {
	lines := splitNonEmptyLines(input)
	if len(lines) == 0 {
		return MinisignPublicKey{}, errors.New("empty minisign public key")
	}
	b64 := lines[len(lines)-1]
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
	if err != nil {
		return MinisignPublicKey{}, fmt.Errorf("decode minisign public key base64: %w", err)
	}
	if len(raw) != minisignPubKeyLen {
		return MinisignPublicKey{}, fmt.Errorf("invalid minisign public key length %d (want %d)", len(raw), minisignPubKeyLen)
	}
	if string(raw[0:2]) != minisignAlgLegacy {
		return MinisignPublicKey{}, fmt.Errorf("unsupported minisign public key algorithm %q", string(raw[0:2]))
	}
	var pk MinisignPublicKey
	copy(pk.KeyID[:], raw[2:10])
	pk.PublicKey = ed25519.PublicKey(append([]byte(nil), raw[10:42]...))
	pk.Raw = strings.TrimSpace(b64)
	return pk, nil
}

// FormatMinisignPublicKey encodes a public key into standard Minisign single-line RW... format.
func FormatMinisignPublicKey(keyID [8]byte, pub ed25519.PublicKey) string {
	buf := make([]byte, minisignPubKeyLen)
	copy(buf[0:2], minisignAlgLegacy)
	copy(buf[2:10], keyID[:])
	copy(buf[10:42], pub)
	return base64.StdEncoding.EncodeToString(buf)
}

// GenerateMinisignKeyPair generates a fresh Ed25519 key pair with a random 8-byte Minisign key ID.
func GenerateMinisignKeyPair() (MinisignPrivateKey, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return MinisignPrivateKey{}, err
	}
	var keyID [8]byte
	if _, err := rand.Read(keyID[:]); err != nil {
		return MinisignPrivateKey{}, err
	}
	return MinisignPrivateKey{
		KeyID:      keyID,
		PrivateKey: priv,
		PublicKey:  pub,
	}, nil
}

// EncodePrivateKey serializes an unencrypted Ed25519 Minisign signing key for offline / CI storage
// (e.g. gitignored .local/keys/minisign-current.key or GitHub Actions secret SLEEK_MINISIGN_KEY).
func EncodePrivateKey(kp MinisignPrivateKey) string {
	buf := make([]byte, minisignPrivKeyLen)
	copy(buf[0:2], minisignAlgLegacy)
	copy(buf[2:10], kp.KeyID[:])
	copy(buf[10:74], kp.PrivateKey)
	return "untrusted comment: sleeklocal-press2app minisign private key\n" + base64.StdEncoding.EncodeToString(buf) + "\n"
}

// ParsePrivateKey decodes a 1-line base64 or 2-line comment+base64 signing key produced by EncodePrivateKey.
func ParsePrivateKey(input string) (MinisignPrivateKey, error) {
	lines := splitNonEmptyLines(input)
	if len(lines) == 0 {
		return MinisignPrivateKey{}, errors.New("empty minisign private key")
	}
	b64 := strings.TrimSpace(lines[len(lines)-1])
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return MinisignPrivateKey{}, fmt.Errorf("decode minisign private key base64: %w", err)
	}
	if len(raw) != minisignPrivKeyLen {
		return MinisignPrivateKey{}, fmt.Errorf("invalid minisign private key length %d (want %d)", len(raw), minisignPrivKeyLen)
	}
	if string(raw[0:2]) != minisignAlgLegacy {
		return MinisignPrivateKey{}, fmt.Errorf("unsupported minisign private key algorithm %q", string(raw[0:2]))
	}
	var keyID [8]byte
	copy(keyID[:], raw[2:10])
	priv := ed25519.PrivateKey(append([]byte(nil), raw[10:74]...))
	pub := priv.Public().(ed25519.PublicKey)
	return MinisignPrivateKey{
		KeyID:      keyID,
		PrivateKey: priv,
		PublicKey:  pub,
	}, nil
}

// SignMinisign creates a standard 4-line prehashed ("ED") Minisign signature file.
func SignMinisign(data []byte, kp MinisignPrivateKey, untrustedComment, trustedComment string) ([]byte, error) {
	if untrustedComment == "" {
		untrustedComment = fmt.Sprintf("signature from sleeklocal-press2app key %X", binary.LittleEndian.Uint64(kp.KeyID[:]))
	}
	if trustedComment == "" {
		trustedComment = "sleeklocal-press2app-signed"
	}

	digest := blake2b.Sum512(data)
	sig := ed25519.Sign(kp.PrivateKey, digest[:])

	sigBin := make([]byte, minisignSigBinLen)
	copy(sigBin[0:2], minisignAlgPrehash)
	copy(sigBin[2:10], kp.KeyID[:])
	copy(sigBin[10:74], sig)

	globalPayload := make([]byte, len(sig)+len(trustedComment))
	copy(globalPayload, sig)
	copy(globalPayload[len(sig):], []byte(trustedComment))
	globalSig := ed25519.Sign(kp.PrivateKey, globalPayload)

	var out bytes.Buffer
	fmt.Fprintf(&out, "untrusted comment: %s\n", untrustedComment)
	fmt.Fprintf(&out, "%s\n", base64.StdEncoding.EncodeToString(sigBin))
	fmt.Fprintf(&out, "%s%s\n", minisignTrustedPref, trustedComment)
	fmt.Fprintf(&out, "%s\n", base64.StdEncoding.EncodeToString(globalSig))
	return out.Bytes(), nil
}

// VerifyMinisign verifies data against a standard 4-line Minisign signature using a single public key.
func VerifyMinisign(data, sigFile []byte, pk MinisignPublicKey) (string, error) {
	lines := splitNonEmptyLines(string(sigFile))
	if len(lines) != 4 {
		return "", fmt.Errorf("invalid minisign signature: expected 4 lines, got %d", len(lines))
	}
	if !strings.HasPrefix(lines[0], "untrusted comment:") {
		return "", errors.New("invalid minisign signature: missing untrusted comment")
	}
	if !strings.HasPrefix(lines[2], minisignTrustedPref) {
		return "", errors.New("invalid minisign signature: missing trusted comment")
	}
	trustedComment := strings.TrimPrefix(lines[2], minisignTrustedPref)

	sigBin, err := base64.StdEncoding.DecodeString(strings.TrimSpace(lines[1]))
	if err != nil {
		return "", fmt.Errorf("decode minisign signature: %w", err)
	}
	if len(sigBin) != minisignSigBinLen {
		return "", fmt.Errorf("invalid minisign signature length %d", len(sigBin))
	}
	alg := string(sigBin[0:2])
	if !bytes.Equal(sigBin[2:10], pk.KeyID[:]) {
		return "", errors.New("minisign key ID mismatch")
	}
	sig := sigBin[10:74]

	globalSig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(lines[3]))
	if err != nil {
		return "", fmt.Errorf("decode minisign global signature: %w", err)
	}
	if len(globalSig) != ed25519.SignatureSize {
		return "", fmt.Errorf("invalid minisign global signature length %d", len(globalSig))
	}

	var msgToVerify []byte
	switch alg {
	case minisignAlgPrehash:
		digest := blake2b.Sum512(data)
		msgToVerify = digest[:]
	case minisignAlgLegacy:
		msgToVerify = data
	default:
		return "", fmt.Errorf("unsupported minisign signature algorithm %q", alg)
	}

	if !ed25519.Verify(pk.PublicKey, msgToVerify, sig) {
		return "", errors.New("minisign content signature verification failed")
	}

	globalPayload := make([]byte, len(sig)+len(trustedComment))
	copy(globalPayload, sig)
	copy(globalPayload[len(sig):], []byte(trustedComment))
	if !ed25519.Verify(pk.PublicKey, globalPayload, globalSig) {
		return "", errors.New("minisign trusted comment global signature verification failed")
	}

	return trustedComment, nil
}

// VerifyMinisignAny verifies data against any of the embedded public keys (current + spare rotation key).
func VerifyMinisignAny(data, sigFile []byte, pubKeyStrings []string) (int, string, error) {
	if len(pubKeyStrings) == 0 {
		return -1, "", errors.New("no trusted minisign public keys configured")
	}
	var lastErr error
	for idx, rawKey := range pubKeyStrings {
		pk, err := ParseMinisignPublicKey(rawKey)
		if err != nil {
			lastErr = err
			continue
		}
		comment, err := VerifyMinisign(data, sigFile, pk)
		if err == nil {
			return idx, comment, nil
		}
		lastErr = err
	}
	return -1, "", fmt.Errorf("minisign verification failed against all %d trusted keys: %w", len(pubKeyStrings), lastErr)
}

func splitNonEmptyLines(s string) []string {
	rawLines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	out := make([]string, 0, len(rawLines))
	for _, l := range rawLines {
		trimmed := strings.TrimSpace(l)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
