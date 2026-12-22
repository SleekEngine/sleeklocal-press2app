//go:build windows

package ipc

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	pipeRejectRemoteClients = 0x00000008
	maxPipeMessageBytes     = 8 * 1024 * 1024 // 8 MiB cap
	pipeBufferSize          = 64 * 1024
	maxConcurrentPipeConns  = 64 // cap concurrent pipe handlers
	pipeShutdownTimeout     = 3 * time.Second
)

var (
	modKernel32                     = windows.NewLazySystemDLL("kernel32.dll")
	procGetNamedPipeServerProcessId = modKernel32.NewProc("GetNamedPipeServerProcessId")
	procGetNamedPipeClientProcessId = modKernel32.NewProc("GetNamedPipeClientProcessId")
	procWaitNamedPipeW              = modKernel32.NewProc("WaitNamedPipeW")
)

// Handler handles one validated, typed RPC request over the Named Pipe.
type Handler func(ctx context.Context, callerPID uint32, req RPCRequest) (any, error)

// PipeServer listens on a user-only DACL Windows Named Pipe and dispatches fixed typed RPCs.
type PipeServer struct {
	pipeName      string
	handler       Handler
	stopEvent     windows.Handle
	firstHandle   windows.Handle
	sa            *windows.SecurityAttributes
	pipeNameUTF16 *uint16
	connSem       chan struct{}
	stopCh        chan struct{}
	closeOnce     sync.Once
	wg            sync.WaitGroup
}

// NewPipeServer constructs a hardened Windows Named Pipe server.
func NewPipeServer(pipeName string, handler Handler) (*PipeServer, error) {
	if pipeName == "" {
		pipeName = DefaultPipeName
	}
	ev, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return nil, fmt.Errorf("create pipe stop event: %w", err)
	}
	return &PipeServer{
		pipeName:  pipeName,
		handler:   handler,
		stopEvent: ev,
		connSem:   make(chan struct{}, maxConcurrentPipeConns),
		stopCh:    make(chan struct{}),
	}, nil
}

// ResolveUserPipeName derives the private Windows Named Pipe name scoped to the current user's SID.
func ResolveUserPipeName() string {
	sid, err := CurrentUserSIDString()
	if err != nil || strings.TrimSpace(sid) == "" {
		return DefaultPipeNamePrefix
	}
	return PipeNameForSID(sid)
}

// CurrentUserSIDString returns the SID string of the current process user.
func CurrentUserSIDString() (string, error) {
	tok, err := windows.OpenCurrentProcessToken()
	if err != nil {
		return "", fmt.Errorf("open current process token: %w", err)
	}
	defer tok.Close()
	tu, err := tok.GetTokenUser()
	if err != nil {
		return "", fmt.Errorf("get token user: %w", err)
	}
	return tu.User.Sid.String(), nil
}

// UserOnlyPipeSDDL returns an SDDL string granting GENERIC_ALL strictly to the current user.
func UserOnlyPipeSDDL() (string, error) {
	sidStr, err := CurrentUserSIDString()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("D:P(A;;GA;;;%s)", sidStr), nil
}

func buildUserOnlySecurityAttributes() (*windows.SecurityAttributes, error) {
	sddl, err := UserOnlyPipeSDDL()
	if err != nil {
		return nil, err
	}
	sd, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return nil, fmt.Errorf("build user-only security descriptor: %w", err)
	}
	return &windows.SecurityAttributes{
		Length:             uint32(unsafe.Sizeof(windows.SecurityAttributes{})),
		SecurityDescriptor: sd,
		InheritHandle:      0,
	}, nil
}

// Bind creates the initial Named Pipe instance with FILE_FLAG_FIRST_PIPE_INSTANCE.
func (s *PipeServer) Bind() error {
	if s.firstHandle != 0 {
		return nil
	}
	sa, err := buildUserOnlySecurityAttributes()
	if err != nil {
		return err
	}
	pipeNameUTF16, err := windows.UTF16PtrFromString(s.pipeName)
	if err != nil {
		return fmt.Errorf("encode pipe name: %w", err)
	}
	openMode := uint32(windows.PIPE_ACCESS_DUPLEX | windows.FILE_FLAG_OVERLAPPED | windows.FILE_FLAG_FIRST_PIPE_INSTANCE)
	pipeMode := uint32(windows.PIPE_TYPE_BYTE | windows.PIPE_READMODE_BYTE | windows.PIPE_WAIT | pipeRejectRemoteClients)
	h, err := windows.CreateNamedPipe(
		pipeNameUTF16,
		openMode,
		pipeMode,
		windows.PIPE_UNLIMITED_INSTANCES,
		pipeBufferSize,
		pipeBufferSize,
		5000,
		sa,
	)
	if err != nil {
		return fmt.Errorf("create named pipe %s (is another slpress2appd running?): %w", s.pipeName, err)
	}
	s.sa = sa
	s.pipeNameUTF16 = pipeNameUTF16
	s.firstHandle = h
	return nil
}

// Serve accepts client connections until ctx is canceled or Close is called.
func (s *PipeServer) Serve(ctx context.Context, ready chan<- struct{}) error {
	if err := s.Bind(); err != nil {
		return err
	}
	sa := s.sa
	pipeNameUTF16 := s.pipeNameUTF16

	stopWatch := make(chan struct{})
	watchDone := make(chan struct{})
	go func() {
		defer close(watchDone)
		select {
		case <-ctx.Done():
			_ = windows.SetEvent(s.stopEvent)
		case <-stopWatch:
		}
	}()
	defer func() {
		close(stopWatch)
		<-watchDone
	}()

	createInstance := func(first bool) (windows.Handle, error) {
		openMode := uint32(windows.PIPE_ACCESS_DUPLEX | windows.FILE_FLAG_OVERLAPPED)
		if first {
			openMode |= windows.FILE_FLAG_FIRST_PIPE_INSTANCE
		}
		pipeMode := uint32(windows.PIPE_TYPE_BYTE | windows.PIPE_READMODE_BYTE | windows.PIPE_WAIT | pipeRejectRemoteClients)
		return windows.CreateNamedPipe(
			pipeNameUTF16,
			openMode,
			pipeMode,
			windows.PIPE_UNLIMITED_INSTANCES,
			pipeBufferSize,
			pipeBufferSize,
			5000,
			sa,
		)
	}

	var cur windows.Handle
	if s.firstHandle != 0 {
		cur = s.firstHandle
		s.firstHandle = 0
	} else {
		var err error
		cur, err = createInstance(true)
		if err != nil {
			return fmt.Errorf("create named pipe %s: %w", s.pipeName, err)
		}
	}
	defer func() {
		if cur != 0 {
			_ = windows.CloseHandle(cur)
		}
	}()

	if ready != nil {
		close(ready)
	}

	for {
		if ctx.Err() != nil || isSignaled(s.stopEvent) {
			break
		}

		// Apply backpressure BEFORE accepting the next connection so we never accept and then
		// abruptly disconnect a client under burst load while still capping concurrency at 64.
		acquired := false
		select {
		case s.connSem <- struct{}{}:
			acquired = true
		case <-ctx.Done():
		case <-s.stopCh:
		}
		if !acquired {
			break
		}
		if ctx.Err() != nil || isSignaled(s.stopEvent) {
			<-s.connSem
			break
		}

		if cur == 0 {
			var err error
			cur, err = createInstance(false)
			if err != nil {
				<-s.connSem
				if isSignaled(s.stopEvent) || ctx.Err() != nil {
					break
				}
				time.Sleep(25 * time.Millisecond)
				continue
			}
		}

		h := cur
		connected, err := waitForPipeClient(h, s.stopEvent)
		if err != nil || !connected {
			<-s.connSem
			if isSignaled(s.stopEvent) || ctx.Err() != nil {
				cur = 0
				_ = windows.CloseHandle(h)
				break
			}
			// Pre-create replacement listening handle before closing failed `h` so the Named Pipe
			// namespace never transiently drops to 0 open instances under concurrent client bursts.
			nextH, nextErr := createInstance(false)
			if nextErr == nil {
				cur = nextH
			} else {
				cur = 0
			}
			_ = windows.CloseHandle(h)
			continue
		}

		// Pre-create the next listening pipe instance BEFORE handing off or closing `h` so the
		// Windows Named Pipe namespace never drops to 0 open instances under concurrent client bursts.
		nextH, nextErr := createInstance(false)
		if nextErr == nil {
			cur = nextH
		} else {
			cur = 0
		}

		s.wg.Add(1)
		go func(conn windows.Handle) {
			defer func() { <-s.connSem }()
			defer s.wg.Done()
			defer func() {
				// CloseHandle without DisconnectNamedPipe or unbounded FlushFileBuffers:
				// - Allows normal clients to finish reading buffered response bytes cleanly.
				// - Never blocks daemon shutdown if a client stalls and stops reading.
				_ = windows.CloseHandle(conn)
			}()
			s.handleConn(ctx, conn)
		}(h)
	}

	// Bound handler drain so daemon shutdown ALWAYS reaches Job Object teardown.
	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(pipeShutdownTimeout):
	}
	return nil
}

// Close stops accepting new pipe connections.
func (s *PipeServer) Close() {
	s.closeOnce.Do(func() {
		if s.stopCh != nil {
			close(s.stopCh)
		}
		if s.stopEvent != 0 {
			_ = windows.SetEvent(s.stopEvent)
		}
	})
}

// Destroy closes any remaining handles after Serve returns.
func (s *PipeServer) Destroy() {
	s.Close()
	if s.firstHandle != 0 {
		_ = windows.CloseHandle(s.firstHandle)
		s.firstHandle = 0
	}
	if s.stopEvent != 0 {
		_ = windows.CloseHandle(s.stopEvent)
		s.stopEvent = 0
	}
}

func (s *PipeServer) handleConn(ctx context.Context, conn windows.Handle) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(os.Stderr, "[ipc] recovered panic in pipe handler: %v\n", r)
		}
	}()
	callerPID, pidErr := getNamedPipeClientProcessId(conn)
	if pidErr != nil || callerPID == 0 {
		return
	}
	readCtx, readCancel := context.WithTimeout(ctx, 15*time.Second)
	rawReq, err := readFramedMessage(readCtx, conn)
	readCancel()
	if err != nil {
		return
	}

	var req RPCRequest
	if err := json.Unmarshal(rawReq, &req); err != nil {
		wCtx, wCancel := context.WithTimeout(ctx, 10*time.Second)
		defer wCancel()
		_ = writeRPCResponse(wCtx, conn, RPCResponse{
			OK:    false,
			Error: NewError(CodeInvalidArgument, fmt.Sprintf("Malformed RPC request: %v", err), "Use the official slpress2app CLI or desktop client.", false),
		})
		return
	}

	if !IsAllowedOp(req.Op) {
		wCtx, wCancel := context.WithTimeout(ctx, 10*time.Second)
		defer wCancel()
		_ = writeRPCResponse(wCtx, conn, RPCResponse{
			OK:    false,
			Error: NewError(CodeInvalidArgument, fmt.Sprintf("RPC operation %q is not permitted.", req.Op), "Only fixed typed Press2App operations are accepted over IPC.", false),
		})
		return
	}

	reqCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	data, callErr := s.handler(reqCtx, callerPID, req)
	var resp RPCResponse
	if callErr != nil {
		resp = RPCResponse{
			OK:    false,
			Error: AsAPIError(callErr),
		}
	} else {
		var rawData json.RawMessage
		if data != nil {
			b, mErr := json.Marshal(data)
			if mErr != nil {
				_ = writeRPCResponse(reqCtx, conn, RPCResponse{
					OK:    false,
					Error: NewError(CodeInternalError, fmt.Sprintf("Failed to encode RPC response: %v", mErr), "Retry the command.", false),
				})
				return
			}
			rawData = b
		}
		resp = RPCResponse{OK: true, Data: rawData}
	}
	wCtx, wCancel := context.WithTimeout(ctx, 5*time.Second)
	defer wCancel()
	_ = writeRPCResponse(wCtx, conn, resp)
}

func writeRPCResponse(ctx context.Context, conn windows.Handle, resp RPCResponse) error {
	payload, err := json.Marshal(resp)
	if err != nil {
		return err
	}
	return writeFramedMessage(ctx, conn, payload)
}

// ClientOptions controls hardened Named Pipe connection and server identity verification.
type ClientOptions struct {
	PipeName           string
	ExpectedServerPath string
	DialTimeout        time.Duration
	AllowSelfInTest    bool
}

// ServerIdentity holds verified process identity of the Named Pipe server.
type ServerIdentity struct {
	PID     uint32
	ExePath string
	UserSID string
}

// CallPipe connects to slpress2appd's Named Pipe, verifies server PID + executable path + same-user SID,
// sends one typed RPCRequest, and decodes the response data into out.
func CallPipe(ctx context.Context, opts ClientOptions, op string, params any, out any) (ServerIdentity, error) {
	if !IsAllowedOp(op) {
		return ServerIdentity{}, NewError(CodeInvalidArgument, "This action is not supported by the current version of Press2App.", "Update Press2App and try again.", false)
	}
	pipeName := opts.PipeName
	if pipeName == "" {
		pipeName = DefaultPipeName
	}
	dialTimeout := opts.DialTimeout
	if dialTimeout <= 0 {
		dialTimeout = 3 * time.Second
	}

	handle, err := dialNamedPipe(ctx, pipeName, dialTimeout)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) || errors.Is(err, windows.ERROR_PIPE_BUSY) {
			return ServerIdentity{}, NewError(CodeTimeout, "Press2App background helper is busy right now.", "Wait a moment and try again.", true)
		}
		return ServerIdentity{}, NewError(CodeDaemonUnreachable, "Could not reach the Press2App background helper.", "Please restart Press2App and try again.", true)
	}
	defer windows.CloseHandle(handle)

	ident, err := verifyPipeServerIdentity(handle, opts.ExpectedServerPath, opts.AllowSelfInTest)
	if err != nil {
		return ServerIdentity{}, NewError(CodeDaemonUnreachable, "Could not verify the Press2App background helper safely.", "Please restart Press2App cleanly.", false)
	}

	rawParams, err := MarshalParams(params)
	if err != nil {
		return ident, err
	}
	reqBytes, err := json.Marshal(RPCRequest{Op: op, Params: rawParams})
	if err != nil {
		return ident, err
	}
	if err := writeFramedMessage(ctx, handle, reqBytes); err != nil {
		return ident, NewError(CodeDaemonUnreachable, "Lost connection to the Press2App background helper.", "Please try again or restart Press2App.", true)
	}
	respBytes, err := readFramedMessage(ctx, handle)
	if err != nil {
		return ident, NewError(CodeDaemonUnreachable, "Lost connection while waiting for the Press2App background helper.", "Please try again or restart Press2App.", true)
	}

	var resp RPCResponse
	if err := json.Unmarshal(respBytes, &resp); err != nil {
		return ident, NewError(CodeInternalError, "Received an unreadable reply from the Press2App background helper.", "Restart Press2App so all components stay in sync.", false)
	}
	if !resp.OK {
		if resp.Error != nil {
			return ident, resp.Error
		}
		return ident, NewError(CodeInternalError, "The Press2App background helper reported an unexpected error.", "Please try again or restart Press2App.", false)
	}
	if out != nil && len(resp.Data) > 0 {
		if err := json.Unmarshal(resp.Data, out); err != nil {
			return ident, NewError(CodeInternalError, "Could not read the reply from the Press2App background helper.", "Restart Press2App so all components stay in sync.", false)
		}
	}
	return ident, nil
}

// NamedPipeExists reports whether pipeName currently exists in the Windows Named Pipe namespace.
func NamedPipeExists(pipeName string) bool {
	if pipeName == "" {
		pipeName = DefaultPipeName
	}
	pipeNamePtr, err := windows.UTF16PtrFromString(pipeName)
	if err != nil {
		return false
	}
	r1, _, callErr := procWaitNamedPipeW.Call(uintptr(unsafe.Pointer(pipeNamePtr)), uintptr(1))
	if r1 != 0 {
		return true
	}
	if errors.Is(callErr, windows.ERROR_FILE_NOT_FOUND) {
		return false
	}
	return errors.Is(callErr, windows.ERROR_SEM_TIMEOUT) || errors.Is(callErr, windows.ERROR_PIPE_BUSY) || errors.Is(callErr, windows.ERROR_ACCESS_DENIED)
}

func dialNamedPipe(ctx context.Context, pipeName string, timeout time.Duration) (windows.Handle, error) {
	pipeNamePtr, err := windows.UTF16PtrFromString(pipeName)
	if err != nil {
		return 0, err
	}
	deadline := time.Now().Add(timeout)
	for {
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		h, err := windows.CreateFile(
			pipeNamePtr,
			windows.GENERIC_READ|windows.GENERIC_WRITE,
			0,
			nil,
			windows.OPEN_EXISTING,
			windows.FILE_FLAG_OVERLAPPED,
			0,
		)
		if err == nil {
			return h, nil
		}
		if errors.Is(err, windows.ERROR_PIPE_BUSY) && time.Now().Before(deadline) {
			rem := time.Until(deadline)
			waitMs := uint32(rem.Milliseconds())
			if waitMs > 250 {
				waitMs = 250
			}
			if waitMs == 0 {
				waitMs = 1
			}
			_, _, _ = procWaitNamedPipeW.Call(uintptr(unsafe.Pointer(pipeNamePtr)), uintptr(waitMs))
			continue
		}
		return 0, err
	}
}

func verifyPipeServerIdentity(pipeHandle windows.Handle, expectedServerPath string, allowSelf bool) (ServerIdentity, error) {
	serverPID, err := getNamedPipeServerProcessId(pipeHandle)
	if err != nil {
		return ServerIdentity{}, fmt.Errorf("GetNamedPipeServerProcessId: %w", err)
	}
	if serverPID == 0 {
		return ServerIdentity{}, errors.New("server PID is 0")
	}

	proc, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, serverPID)
	if err != nil {
		return ServerIdentity{}, fmt.Errorf("open server process PID %d: %w", serverPID, err)
	}
	defer windows.CloseHandle(proc)

	buf := make([]uint16, 1024)
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(proc, 0, &buf[0], &size); err != nil {
		return ServerIdentity{}, fmt.Errorf("query server exe path: %w", err)
	}
	serverExe := windows.UTF16ToString(buf[:size])

	var procTok windows.Token
	if err := windows.OpenProcessToken(proc, windows.TOKEN_QUERY, &procTok); err != nil {
		return ServerIdentity{}, fmt.Errorf("open server process token: %w", err)
	}
	defer procTok.Close()

	serverTU, err := procTok.GetTokenUser()
	if err != nil {
		return ServerIdentity{}, fmt.Errorf("read server token user: %w", err)
	}
	serverSID := serverTU.User.Sid.String()

	mySID, err := CurrentUserSIDString()
	if err != nil {
		return ServerIdentity{}, fmt.Errorf("read current user SID: %w", err)
	}
	if !strings.EqualFold(serverSID, mySID) {
		return ServerIdentity{}, fmt.Errorf("server SID %s does not match current user SID %s", serverSID, mySID)
	}

	ident := ServerIdentity{
		PID:     serverPID,
		ExePath: serverExe,
		UserSID: serverSID,
	}

	if strings.TrimSpace(expectedServerPath) != "" {
		cleanGot := normalizeWinPath(serverExe)
		cleanExp := normalizeWinPath(expectedServerPath)
		if !strings.EqualFold(cleanGot, cleanExp) {
			return ident, fmt.Errorf("server executable %q does not match expected %q", serverExe, expectedServerPath)
		}
	} else if !allowSelf {
		base := strings.ToLower(filepath.Base(serverExe))
		if base != "slpress2appd.exe" {
			return ident, fmt.Errorf("server executable %q is not slpress2appd.exe", serverExe)
		}
	}

	return ident, nil
}

func normalizeWinPath(p string) string {
	abs, err := filepath.Abs(p)
	if err == nil {
		p = abs
	}
	if eval, err := filepath.EvalSymlinks(p); err == nil {
		p = eval
	}
	return filepath.Clean(p)
}

func getNamedPipeServerProcessId(h windows.Handle) (uint32, error) {
	var pid uint32
	r1, _, err := procGetNamedPipeServerProcessId.Call(uintptr(h), uintptr(unsafe.Pointer(&pid)))
	if r1 == 0 {
		return 0, err
	}
	return pid, nil
}

func getNamedPipeClientProcessId(h windows.Handle) (uint32, error) {
	var pid uint32
	r1, _, err := procGetNamedPipeClientProcessId.Call(uintptr(h), uintptr(unsafe.Pointer(&pid)))
	if r1 == 0 {
		return 0, err
	}
	return pid, nil
}

func cancelOverlapped(h windows.Handle, ov *windows.Overlapped) {
	_ = windows.CancelIoEx(h, ov)
	var transferred uint32
	_ = windows.GetOverlappedResult(h, ov, &transferred, true)
}

func waitForPipeClient(h windows.Handle, stopEvent windows.Handle) (bool, error) {
	ev, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return false, err
	}
	defer windows.CloseHandle(ev)

	// Pin OVERLAPPED on the Go heap so goroutine stack growth (copystack) can NEVER relocate it while kernel I/O is pending.
	ov := new(windows.Overlapped)
	ov.HEvent = ev
	var pinner runtime.Pinner
	pinner.Pin(ov)
	defer pinner.Unpin()

	err = windows.ConnectNamedPipe(h, ov)
	if err == nil || errors.Is(err, windows.ERROR_PIPE_CONNECTED) {
		return true, nil
	}
	if !errors.Is(err, windows.ERROR_IO_PENDING) {
		return false, err
	}

	handles := []windows.Handle{ev, stopEvent}
	res, wErr := windows.WaitForMultipleObjects(handles, false, windows.INFINITE)
	if wErr != nil {
		cancelOverlapped(h, ov)
		return false, wErr
	}
	if res == windows.WAIT_OBJECT_0+1 {
		cancelOverlapped(h, ov)
		return false, nil
	}
	if res != windows.WAIT_OBJECT_0 {
		cancelOverlapped(h, ov)
		return false, fmt.Errorf("WaitForMultipleObjects returned %d", res)
	}
	var transferred uint32
	if err := windows.GetOverlappedResult(h, ov, &transferred, false); err != nil {
		if errors.Is(err, windows.ERROR_IO_INCOMPLETE) {
			cancelOverlapped(h, ov)
		}
		return false, err
	}
	return true, nil
}

func isSignaled(ev windows.Handle) bool {
	res, err := windows.WaitForSingleObject(ev, 0)
	return err == nil && res == windows.WAIT_OBJECT_0
}

func writeFramedMessage(ctx context.Context, h windows.Handle, payload []byte) error {
	if len(payload) > maxPipeMessageBytes {
		return fmt.Errorf("message size %d exceeds %d-byte limit", len(payload), maxPipeMessageBytes)
	}
	frame := make([]byte, 4+len(payload))
	binary.BigEndian.PutUint32(frame[:4], uint32(len(payload)))
	copy(frame[4:], payload)
	return writeAllOverlapped(ctx, h, frame)
}

const readFrameChunkSize = 64 * 1024

func readFramedMessage(ctx context.Context, h windows.Handle) ([]byte, error) {
	var hdr [4]byte
	if err := readFullOverlapped(ctx, h, hdr[:]); err != nil {
		return nil, err
	}
	length := binary.BigEndian.Uint32(hdr[:])
	if length == 0 || length > maxPipeMessageBytes {
		return nil, fmt.Errorf("invalid frame length %d", length)
	}
	target := int(length)
	chunkSize := target
	if chunkSize > readFrameChunkSize {
		chunkSize = readFrameChunkSize
	}
	out := make([]byte, 0, chunkSize)
	chunk := make([]byte, chunkSize)
	remaining := target
	for remaining > 0 {
		toRead := remaining
		if toRead > len(chunk) {
			toRead = len(chunk)
		}
		n, err := readSomeOverlapped(ctx, h, chunk[:toRead])
		if n > 0 {
			out = append(out, chunk[:n]...)
			remaining -= n
		}
		if err != nil {
			if remaining == 0 {
				return out, nil
			}
			return nil, err
		}
		if n == 0 {
			return nil, io.ErrUnexpectedEOF
		}
	}
	return out, nil
}

func readFullOverlapped(ctx context.Context, h windows.Handle, buf []byte) error {
	off := 0
	for off < len(buf) {
		n, err := readSomeOverlapped(ctx, h, buf[off:])
		off += n
		if err != nil {
			if off == len(buf) {
				return nil
			}
			return err
		}
		if n == 0 {
			return io.ErrUnexpectedEOF
		}
	}
	return nil
}

func writeAllOverlapped(ctx context.Context, h windows.Handle, buf []byte) error {
	off := 0
	for off < len(buf) {
		n, err := writeSomeOverlapped(ctx, h, buf[off:])
		off += n
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
	}
	return nil
}

func readSomeOverlapped(ctx context.Context, h windows.Handle, buf []byte) (int, error) {
	if len(buf) == 0 {
		return 0, nil
	}
	ev, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return 0, err
	}
	defer windows.CloseHandle(ev)

	// Pin OVERLAPPED and I/O buffer on the Go heap so goroutine stack growth (copystack) can NEVER move
	// either memory address while asynchronous Win32 kernel I/O holds raw pointers to them.
	ov := new(windows.Overlapped)
	ov.HEvent = ev
	var pinner runtime.Pinner
	pinner.Pin(ov)
	pinner.Pin(&buf[0])
	defer pinner.Unpin()
	var done uint32

	// Win32 FILE_FLAG_OVERLAPPED contract: lpNumberOfBytesRead MUST be nil; retrieve count via GetOverlappedResult.
	err = windows.ReadFile(h, buf, nil, ov)
	if err == nil {
		if rErr := windows.GetOverlappedResult(h, ov, &done, true); rErr != nil {
			return int(done), rErr
		}
		return int(done), nil
	}
	if !errors.Is(err, windows.ERROR_IO_PENDING) {
		return 0, err
	}
	if err := waitOverlapped(ctx, h, ev, ov); err != nil {
		return 0, err
	}
	if err := windows.GetOverlappedResult(h, ov, &done, false); err != nil {
		if errors.Is(err, windows.ERROR_IO_INCOMPLETE) {
			cancelOverlapped(h, ov)
		}
		return int(done), err
	}
	return int(done), nil
}

func writeSomeOverlapped(ctx context.Context, h windows.Handle, buf []byte) (int, error) {
	if len(buf) == 0 {
		return 0, nil
	}
	ev, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return 0, err
	}
	defer windows.CloseHandle(ev)

	// Pin OVERLAPPED and I/O buffer on the Go heap so goroutine stack growth (copystack) can NEVER move
	// either memory address while asynchronous Win32 kernel I/O holds raw pointers to them.
	ov := new(windows.Overlapped)
	ov.HEvent = ev
	var pinner runtime.Pinner
	pinner.Pin(ov)
	pinner.Pin(&buf[0])
	defer pinner.Unpin()
	var done uint32

	// Win32 FILE_FLAG_OVERLAPPED contract: lpNumberOfBytesWritten MUST be nil; retrieve count via GetOverlappedResult.
	err = windows.WriteFile(h, buf, nil, ov)
	if err == nil {
		if rErr := windows.GetOverlappedResult(h, ov, &done, true); rErr != nil {
			return int(done), rErr
		}
		return int(done), nil
	}
	if !errors.Is(err, windows.ERROR_IO_PENDING) {
		return 0, err
	}
	if err := waitOverlapped(ctx, h, ev, ov); err != nil {
		return 0, err
	}
	if err := windows.GetOverlappedResult(h, ov, &done, false); err != nil {
		if errors.Is(err, windows.ERROR_IO_INCOMPLETE) {
			cancelOverlapped(h, ov)
		}
		return int(done), err
	}
	return int(done), nil
}

func waitOverlapped(ctx context.Context, h windows.Handle, ev windows.Handle, ov *windows.Overlapped) error {
	if ctx.Done() == nil {
		res, err := windows.WaitForSingleObject(ev, windows.INFINITE)
		if err != nil || res != windows.WAIT_OBJECT_0 {
			cancelOverlapped(h, ov)
			if err != nil {
				return err
			}
			return fmt.Errorf("WaitForSingleObject returned %d", res)
		}
		return nil
	}
	cancelEv, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		cancelOverlapped(h, ov)
		return err
	}

	stopWatch := make(chan struct{})
	watchDone := make(chan struct{})
	go func() {
		defer close(watchDone)
		select {
		case <-ctx.Done():
			_ = windows.SetEvent(cancelEv)
		case <-stopWatch:
		}
	}()
	// Join watcher goroutine strictly BEFORE closing cancelEv so SetEvent can never race with handle reuse.
	defer func() {
		close(stopWatch)
		<-watchDone
		_ = windows.CloseHandle(cancelEv)
	}()

	handles := []windows.Handle{ev, cancelEv}
	res, wErr := windows.WaitForMultipleObjects(handles, false, windows.INFINITE)
	if wErr != nil {
		cancelOverlapped(h, ov)
		return wErr
	}
	if res == windows.WAIT_OBJECT_0+1 {
		cancelOverlapped(h, ov)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return context.Canceled
	}
	if res != windows.WAIT_OBJECT_0 {
		cancelOverlapped(h, ov)
		return fmt.Errorf("WaitForMultipleObjects returned %d", res)
	}
	return nil
}
