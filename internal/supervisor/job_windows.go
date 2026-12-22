//go:build windows

package supervisor

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Job owns a Windows Job Object configured with JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE.
// Closing the Job Object (or exiting slpress2appd) terminates every child process tree cleanly.
type Job struct {
	mu     sync.Mutex
	handle windows.Handle
	closed bool
}

// NewJob creates a Windows Job Object with JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE.
func NewJob() (*Job, error) {
	return NewJobWithPriority(0)
}

// NewJobWithPriority creates a Windows Job Object with JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
// and optional Windows priority class enforcement (e.g. windows.BELOW_NORMAL_PRIORITY_CLASS)
// applied automatically to every process and descendant spawned inside the job.
func NewJobWithPriority(priorityClass uint32) (*Job, error) {
	h, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("CreateJobObject: %w", err)
	}
	var info windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if priorityClass != 0 {
		info.BasicLimitInformation.LimitFlags |= windows.JOB_OBJECT_LIMIT_PRIORITY_CLASS
		info.BasicLimitInformation.PriorityClass = priorityClass
	}
	if _, err := windows.SetInformationJobObject(
		h,
		windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)),
		uint32(unsafe.Sizeof(info)),
	); err != nil {
		_ = windows.CloseHandle(h)
		return nil, fmt.Errorf("SetInformationJobObject: %w", err)
	}
	return &Job{handle: h}, nil
}

// Close closes the Job Object, killing every child process inside it.
func (j *Job) Close() error {
	if j == nil {
		return nil
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.closed || j.handle == 0 {
		return nil
	}
	j.closed = true
	err := windows.CloseHandle(j.handle)
	j.handle = 0
	return err
}

// ProcessSpec describes a child process to launch suspended inside the Job Object.
type ProcessSpec struct {
	ExePath       string
	Args          []string
	Dir           string
	Env           []string
	Stdout        *os.File
	Stderr        *os.File
	PriorityClass uint32 // optional Windows priority class (e.g. windows.BELOW_NORMAL_PRIORITY_CLASS)
}

// ManagedProcess wraps a child process started atomically inside a Job Object.
type ManagedProcess struct {
	pid        uint32
	procHandle windows.Handle
	mu         sync.Mutex
	exited     atomic.Bool
	exitCode   atomic.Uint32
	done       chan error
}

// StartProcess spawns a process suspended, binds it to the Job Object before its first instruction, and resumes it.
func (j *Job) StartProcess(spec ProcessSpec) (*ManagedProcess, error) {
	j.mu.Lock()
	jobHandle := j.handle
	closed := j.closed
	j.mu.Unlock()
	if closed || jobHandle == 0 {
		return nil, errors.New("job object is closed")
	}

	appName, err := windows.UTF16PtrFromString(spec.ExePath)
	if err != nil {
		return nil, err
	}
	cmdLineUTF16, err := windows.UTF16FromString(buildCommandLine(spec.ExePath, spec.Args))
	if err != nil {
		return nil, err
	}
	var dirPtr *uint16
	if spec.Dir != "" {
		dirPtr, err = windows.UTF16PtrFromString(spec.Dir)
		if err != nil {
			return nil, err
		}
	}
	var envPtr *uint16
	var envBlock []uint16
	if len(spec.Env) > 0 {
		envBlock = buildEnvBlockUTF16(spec.Env)
		envPtr = &envBlock[0]
	}

	nulIn, err := os.OpenFile(os.DevNull, os.O_RDONLY, 0)
	if err != nil {
		return nil, err
	}
	defer nulIn.Close()

	stdoutFile := spec.Stdout
	stderrFile := spec.Stderr
	if stdoutFile == nil || stderrFile == nil {
		nulOut, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
		if err != nil {
			return nil, err
		}
		defer nulOut.Close()
		if stdoutFile == nil {
			stdoutFile = nulOut
		}
		if stderrFile == nil {
			stderrFile = nulOut
		}
	}

	curProc := windows.CurrentProcess()
	dupHandle := func(f *os.File) (windows.Handle, error) {
		var h windows.Handle
		if err := windows.DuplicateHandle(curProc, windows.Handle(f.Fd()), curProc, &h, 0, true, windows.DUPLICATE_SAME_ACCESS); err != nil {
			return 0, err
		}
		return h, nil
	}
	hIn, err := dupHandle(nulIn)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(hIn)
	hOut, err := dupHandle(stdoutFile)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(hOut)
	hErr, err := dupHandle(stderrFile)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(hErr)

	attrList, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		return nil, err
	}
	defer attrList.Delete()
	inheritList := []windows.Handle{hIn, hOut, hErr}
	if err := attrList.Update(
		windows.PROC_THREAD_ATTRIBUTE_HANDLE_LIST,
		unsafe.Pointer(&inheritList[0]),
		uintptr(len(inheritList))*unsafe.Sizeof(inheritList[0]),
	); err != nil {
		return nil, err
	}

	var si windows.StartupInfoEx
	si.Cb = uint32(unsafe.Sizeof(si))
	si.Flags = windows.STARTF_USESTDHANDLES | windows.STARTF_USESHOWWINDOW
	si.ShowWindow = windows.SW_HIDE
	si.StdInput = hIn
	si.StdOutput = hOut
	si.StdErr = hErr
	si.ProcThreadAttributeList = attrList.List()

	var pi windows.ProcessInformation
	flags := uint32(windows.CREATE_SUSPENDED | windows.CREATE_NO_WINDOW | windows.CREATE_UNICODE_ENVIRONMENT | windows.EXTENDED_STARTUPINFO_PRESENT)
	if spec.PriorityClass != 0 {
		flags |= spec.PriorityClass
	}
	if err := windows.CreateProcess(appName, &cmdLineUTF16[0], nil, nil, true, flags, envPtr, dirPtr, &si.StartupInfo, &pi); err != nil {
		return nil, fmt.Errorf("CreateProcess(%s): %w", spec.ExePath, err)
	}
	// Hold j.mu across checking j.closed and AssignProcessToJobObject so Job.Close() cannot
	// race and close/reuse the Windows handle mid-assignment.
	j.mu.Lock()
	if j.closed || j.handle == 0 {
		j.mu.Unlock()
		_ = windows.TerminateProcess(pi.Process, 1)
		_ = windows.CloseHandle(pi.Thread)
		_ = windows.CloseHandle(pi.Process)
		return nil, errors.New("job object is closed")
	}
	assignErr := windows.AssignProcessToJobObject(j.handle, pi.Process)
	j.mu.Unlock()
	if assignErr != nil {
		_ = windows.TerminateProcess(pi.Process, 1)
		_ = windows.CloseHandle(pi.Thread)
		_ = windows.CloseHandle(pi.Process)
		return nil, assignErr
	}
	if _, err := windows.ResumeThread(pi.Thread); err != nil {
		_ = windows.TerminateProcess(pi.Process, 1)
		_ = windows.CloseHandle(pi.Thread)
		_ = windows.CloseHandle(pi.Process)
		return nil, err
	}
	_ = windows.CloseHandle(pi.Thread)

	mp := &ManagedProcess{
		pid:        pi.ProcessId,
		procHandle: pi.Process,
		done:       make(chan error, 1),
	}
	go func() {
		_, waitErr := windows.WaitForSingleObject(pi.Process, windows.INFINITE)
		var code uint32
		if waitErr == nil {
			_ = windows.GetExitCodeProcess(pi.Process, &code)
		}
		mp.exitCode.Store(code)
		mp.exited.Store(true)
		mp.mu.Lock()
		h := mp.procHandle
		mp.procHandle = 0
		if h != 0 {
			_ = windows.CloseHandle(h)
		}
		mp.mu.Unlock()
		if waitErr != nil {
			mp.done <- waitErr
		} else if code != 0 {
			mp.done <- fmt.Errorf("process exited with code %d", code)
		} else {
			mp.done <- nil
		}
		close(mp.done)
	}()
	return mp, nil
}

func (p *ManagedProcess) PID() uint32 {
	if p == nil {
		return 0
	}
	return p.pid
}

func (p *ManagedProcess) Running() bool {
	return p != nil && !p.exited.Load()
}

func (p *ManagedProcess) WaitCh() <-chan error {
	return p.done
}

func (p *ManagedProcess) Terminate() error {
	if p == nil || p.exited.Load() {
		return nil
	}
	// Hold p.mu across TerminateProcess so the waiter cannot close/reuse procHandle concurrently.
	p.mu.Lock()
	defer p.mu.Unlock()
	h := p.procHandle
	if h == 0 || p.exited.Load() {
		return nil
	}
	err := windows.TerminateProcess(h, 1)
	if errors.Is(err, windows.ERROR_ACCESS_DENIED) && p.exited.Load() {
		return nil
	}
	return err
}

func buildCommandLine(exe string, args []string) string {
	parts := make([]string, 0, 1+len(args))
	parts = append(parts, windows.EscapeArg(exe))
	for _, a := range args {
		parts = append(parts, windows.EscapeArg(a))
	}
	return strings.Join(parts, " ")
}

func buildEnvBlockUTF16(env []string) []uint16 {
	var out []uint16
	for _, kv := range env {
		if kv == "" {
			continue
		}
		out = append(out, utf16.Encode([]rune(kv))...)
		out = append(out, 0)
	}
	if len(out) == 0 {
		out = append(out, 0)
	}
	out = append(out, 0)
	return out
}
