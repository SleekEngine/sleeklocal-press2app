//go:build windows

package ipc

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// Regression test for PipeServer.Serve MUST shut down cleanly within its bounded deadline
// even when a client sends a request and stops reading the response (no blocking FlushFileBuffers hang).
func TestDaemonStopWithNonReadingClient(t *testing.T) {
	pipeName := fmt.Sprintf(`\\.\pipe\sleeklocal-press2app-shutdown-%d-%d`, os.Getpid(), time.Now().UnixNano())
	handled := make(chan struct{}, 1)
	srv, err := NewPipeServer(pipeName, func(ctx context.Context, callerPID uint32, req RPCRequest) (any, error) {
		select {
		case handled <- struct{}{}:
		default:
		}
		return map[string]any{"ok": true, "blob": make([]byte, 32*1024)}, nil
	})
	if err != nil {
		t.Fatalf("NewPipeServer: %v", err)
	}
	defer srv.Destroy()

	srvCtx, srvCancel := context.WithCancel(context.Background())
	ready := make(chan struct{})
	serveDone := make(chan error, 1)
	go func() {
		serveDone <- srv.Serve(srvCtx, ready)
	}()
	<-ready

	// Dial pipe raw, send a valid framed RPCRequest, and deliberately NEVER read the response!
	h, err := dialNamedPipe(context.Background(), pipeName, 2*time.Second)
	if err != nil {
		t.Fatalf("dialNamedPipe: %v", err)
	}
	defer windows.CloseHandle(h)

	reqBytes, _ := json.Marshal(RPCRequest{Op: OpDaemonStatus})
	if err := writeFramedMessage(context.Background(), h, reqBytes); err != nil {
		t.Fatalf("writeFramedMessage: %v", err)
	}

	select {
	case <-handled:
	case <-time.After(3 * time.Second):
		t.Fatal("handler was not invoked")
	}

	// Trigger daemon shutdown while client is holding pipe open and not reading.
	start := time.Now()
	srvCancel()
	select {
	case err := <-serveDone:
		if err != nil {
			t.Fatalf("Serve returned error: %v", err)
		}
		if elapsed := time.Since(start); elapsed > 4500*time.Millisecond {
			t.Fatalf("Serve shutdown took too long (%v)", elapsed)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("PipeServer.Serve hung on shutdown with a non-reading client")
	}
}

// Regression test for cancelled overlapped reads await GetOverlappedResult before closing event handles.
func TestPipeReadTimeoutStress(t *testing.T) {
	pipeName := fmt.Sprintf(`\\.\pipe\sleeklocal-press2app-cancel-%d-%d`, os.Getpid(), time.Now().UnixNano())
	srv, err := NewPipeServer(pipeName, func(ctx context.Context, callerPID uint32, req RPCRequest) (any, error) {
		// Deliberately sleep so the client's read times out and cancels overlapped I/O.
		select {
		case <-time.After(2 * time.Second):
		case <-ctx.Done():
		}
		return map[string]any{"ok": true}, nil
	})
	if err != nil {
		t.Fatalf("NewPipeServer: %v", err)
	}
	defer srv.Destroy()

	srvCtx, srvCancel := context.WithCancel(context.Background())
	defer srvCancel()
	ready := make(chan struct{})
	go func() { _ = srv.Serve(srvCtx, ready) }()
	<-ready

	for i := 0; i < 6; i++ {
		cCtx, cCancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
		var out map[string]any
		_, err := CallPipe(cCtx, ClientOptions{
			PipeName:        pipeName,
			DialTimeout:     1 * time.Second,
			AllowSelfInTest: true,
		}, OpDaemonStatus, nil, &out)
		cCancel()
		if err == nil {
			t.Fatalf("iteration %d: expected timeout error", i)
		}
	}
}

// Regression test for 25 concurrent clients x 40 RPCs (1,000 total RPCs) over overlapped
// Windows Named Pipes must complete with 0 crashes, 0 handle-reuse races, and 0 errors (even under GODEBUG=invalidptr=1).
func TestPipeConcurrent25ClientStress(t *testing.T) {
	pipeName := fmt.Sprintf(`\\.\pipe\sleeklocal-press2app-stress-%d-%d`, os.Getpid(), time.Now().UnixNano())
	srv, err := NewPipeServer(pipeName, func(ctx context.Context, callerPID uint32, req RPCRequest) (any, error) {
		return map[string]any{
			"ok":         true,
			"op":         req.Op,
			"caller_pid": callerPID,
		}, nil
	})
	if err != nil {
		t.Fatalf("NewPipeServer: %v", err)
	}
	defer srv.Destroy()

	srvCtx, srvCancel := context.WithCancel(context.Background())
	ready := make(chan struct{})
	serveDone := make(chan error, 1)
	go func() {
		serveDone <- srv.Serve(srvCtx, ready)
	}()
	<-ready

	const (
		clients       = 25
		rpcsPerClient = 40
	)
	var (
		wg        sync.WaitGroup
		succeeded atomic.Int64
		errCh     = make(chan error, clients*rpcsPerClient)
	)
	for c := 0; c < clients; c++ {
		wg.Add(1)
		go func(clientID int) {
			defer wg.Done()
			for r := 0; r < rpcsPerClient; r++ {
				reqCtx, reqCancel := context.WithTimeout(context.Background(), 10*time.Second)
				var out map[string]any
				_, callErr := CallPipe(reqCtx, ClientOptions{
					PipeName:        pipeName,
					DialTimeout:     5 * time.Second,
					AllowSelfInTest: true,
				}, OpDaemonStatus, nil, &out)
				reqCancel()
				if callErr != nil {
					errCh <- fmt.Errorf("client %d rpc %d: %w", clientID, r, callErr)
					return
				}
				if ok, _ := out["ok"].(bool); !ok {
					errCh <- fmt.Errorf("client %d rpc %d: unexpected response %+v", clientID, r, out)
					return
				}
				succeeded.Add(1)
			}
		}(c)
	}
	wg.Wait()
	close(errCh)

	srvCancel()
	select {
	case sErr := <-serveDone:
		if sErr != nil {
			t.Fatalf("Serve error: %v", sErr)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve did not exit cleanly after stress test")
	}

	var firstErr error
	errCount := 0
	for e := range errCh {
		if firstErr == nil {
			firstErr = e
		}
		errCount++
	}
	if errCount > 0 {
		t.Fatalf("%d/%d RPCs failed (succeeded=%d, firstErr=%v)", errCount, clients*rpcsPerClient, succeeded.Load(), firstErr)
	}
	if got := succeeded.Load(); got != clients*rpcsPerClient {
		t.Fatalf("expected %d successful RPCs, got %d", clients*rpcsPerClient, got)
	}
}

func TestPipeServerRecoversHandlerPanicWithoutCrashing(t *testing.T) {
	pipeName := fmt.Sprintf(`\\.\pipe\sleeklocal-press2app-panic-%d-%d`, os.Getpid(), time.Now().UnixNano())
	var calls atomic.Int32
	srv, err := NewPipeServer(pipeName, func(ctx context.Context, callerPID uint32, req RPCRequest) (any, error) {
		if calls.Add(1) == 1 {
			panic("simulated handler panic")
		}
		return map[string]any{"recovered": true}, nil
	})
	if err != nil {
		t.Fatalf("NewPipeServer: %v", err)
	}
	defer srv.Destroy()

	srvCtx, srvCancel := context.WithCancel(context.Background())
	defer srvCancel()
	ready := make(chan struct{})
	go func() { _ = srv.Serve(srvCtx, ready) }()
	<-ready

	// First request triggers a handler panic; connection closes cleanly without crashing server.
	var first map[string]any
	_, _ = CallPipe(context.Background(), ClientOptions{
		PipeName:        pipeName,
		DialTimeout:     2 * time.Second,
		AllowSelfInTest: true,
	}, OpDaemonStatus, nil, &first)

	// Second request MUST succeed cleanly on the same live PipeServer.
	var second map[string]any
	if _, err := CallPipe(context.Background(), ClientOptions{
		PipeName:        pipeName,
		DialTimeout:     2 * time.Second,
		AllowSelfInTest: true,
	}, OpDaemonStatus, nil, &second); err != nil {
		t.Fatalf("PipeServer failed after recovering handler panic: %v", err)
	}
	if ok, _ := second["recovered"].(bool); !ok {
		t.Fatalf("expected recovered=true on subsequent request, got %+v", second)
	}
}
