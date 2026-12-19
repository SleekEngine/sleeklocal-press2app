package ipc

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func TestRedactSecretsAndWooKeys(t *testing.T) {
	in := "url=https://shop.test consumer_key=ck_1234567890abcdef1234567890abcdef12345678 consumer_secret=cs_abcdef1234567890abcdef1234567890abcdef12 api_key=sk-1234567890abcdefghij"
	if !ContainsWooAdminSecret(in) {
		t.Fatal("expected ContainsWooAdminSecret to detect ck_/cs_ keys")
	}
	redacted := RedactString(in)
	for _, forbidden := range []string{"ck_123456", "cs_abcdef", "sk-123456"} {
		if strings.Contains(redacted, forbidden) {
			t.Fatalf("secret %q leaked after RedactString: %s", forbidden, redacted)
		}
	}
	if !strings.Contains(redacted, RedactedPlaceholder) {
		t.Fatalf("expected placeholder %q in %s", RedactedPlaceholder, redacted)
	}

	obj := RedactAny(map[string]any{
		"name":            "Shop",
		"api_key":         "AIzaSyTestSecretKey1234567890abcdef",
		"consumer_secret": "cs_0123456789abcdef0123456789abcdef01234567",
		"nested": map[string]any{
			"authorization": "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.test.sig",
			"safe":          "Mint Cyan",
		},
	}).(map[string]any)

	if obj["api_key"] != RedactedPlaceholder {
		t.Fatalf("expected api_key redacted, got %v", obj["api_key"])
	}
	if obj["consumer_secret"] != RedactedPlaceholder {
		t.Fatalf("expected consumer_secret redacted, got %v", obj["consumer_secret"])
	}
	nested := obj["nested"].(map[string]any)
	if nested["authorization"] != RedactedPlaceholder {
		t.Fatalf("expected authorization redacted, got %v", nested["authorization"])
	}
	if nested["safe"] != "Mint Cyan" {
		t.Fatalf("safe field should remain untouched, got %v", nested["safe"])
	}
}

func TestPipeServerAndClientRoundTrip(t *testing.T) {
	pipeName := fmt.Sprintf(`\\.\pipe\sleeklocal-press2app-test-%d-%d`, os.Getpid(), time.Now().UnixNano())
	srv, err := NewPipeServer(pipeName, func(ctx context.Context, callerPID uint32, req RPCRequest) (any, error) {
		if req.Op == OpDaemonStatus {
			return DaemonStatusInfo{Running: true, PID: os.Getpid(), Version: "0.1.0-test"}, nil
		}
		return nil, NewError(CodeInvalidArgument, "unexpected op", "", false)
	})
	if err != nil {
		t.Fatalf("NewPipeServer: %v", err)
	}
	defer srv.Destroy()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ready := make(chan struct{})
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Serve(ctx, ready)
	}()
	<-ready

	var status DaemonStatusInfo
	ident, err := CallPipe(context.Background(), ClientOptions{
		PipeName:        pipeName,
		DialTimeout:     2 * time.Second,
		AllowSelfInTest: true,
	}, OpDaemonStatus, nil, &status)
	if err != nil {
		t.Fatalf("CallPipe: %v", err)
	}
	if !status.Running || status.PID != os.Getpid() {
		t.Fatalf("unexpected status: %+v", status)
	}
	if ident.PID != uint32(os.Getpid()) {
		t.Fatalf("expected verified PID %d, got %d", os.Getpid(), ident.PID)
	}

	cancel()
	srv.Close()
	if err := <-errCh; err != nil {
		t.Fatalf("Serve returned error: %v", err)
	}
}

// Mandatory Regression Test: Named Pipe name MUST be scoped per current Windows user SID.
func TestPipeNameScopedPerUserSID(t *testing.T) {
	sid, err := CurrentUserSIDString()
	if err != nil || strings.TrimSpace(sid) == "" {
		t.Fatalf("CurrentUserSIDString failed: %v", err)
	}
	want := PipeNameForSID(sid)
	if DefaultPipeName != want {
		t.Fatalf("expected DefaultPipeName=%q, got %q", want, DefaultPipeName)
	}
	if DefaultPipeName == DefaultPipeNamePrefix {
		t.Fatalf(" failure: DefaultPipeName must not be machine-global %q", DefaultPipeNamePrefix)
	}
	if !strings.HasPrefix(DefaultPipeName, DefaultPipeNamePrefix+"-") {
		t.Fatalf("expected SID-hashed suffix on %q", DefaultPipeName)
	}
	other := PipeNameForSID("S-1-5-21-999999999-888888888-777777777-1002")
	if other == want {
		t.Fatalf("distinct Windows SIDs must produce distinct pipe names: %q == %q", other, want)
	}
}
