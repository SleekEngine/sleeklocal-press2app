//go:build windows

package supervisor

import (
	"math"
	"os"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

type processMemoryCountersEx struct {
	CB                         uint32
	PageFaultCount             uint32
	PeakWorkingSetSize         uintptr
	WorkingSetSize             uintptr
	QuotaPeakPagedPoolUsage    uintptr
	QuotaPagedPoolUsage        uintptr
	QuotaPeakNonPagedPoolUsage uintptr
	QuotaNonPagedPoolUsage     uintptr
	PagefileUsage              uintptr
	PeakPagefileUsage          uintptr
	PrivateUsage               uintptr
}

type processMemoryCountersEx2 struct {
	CB                         uint32
	PageFaultCount             uint32
	PeakWorkingSetSize         uintptr
	WorkingSetSize             uintptr
	QuotaPeakPagedPoolUsage    uintptr
	QuotaPagedPoolUsage        uintptr
	QuotaPeakNonPagedPoolUsage uintptr
	QuotaNonPagedPoolUsage     uintptr
	PagefileUsage              uintptr
	PeakPagefileUsage          uintptr
	PrivateUsage               uintptr
	PrivateWorkingSetSize      uintptr
	SharedCommitUsage          uint64
}

var (
	modPsapi                 = windows.NewLazySystemDLL("psapi.dll")
	procGetProcessMemoryInfo = modPsapi.NewProc("GetProcessMemoryInfo")
)

func processPrivateWorkingSetBytes(handle windows.Handle) uint64 {
	var pmc2 processMemoryCountersEx2
	pmc2.CB = uint32(unsafe.Sizeof(pmc2))
	r1, _, _ := procGetProcessMemoryInfo.Call(
		uintptr(handle),
		uintptr(unsafe.Pointer(&pmc2)),
		uintptr(pmc2.CB),
	)
	if r1 != 0 && pmc2.PrivateWorkingSetSize > 0 {
		return uint64(pmc2.PrivateWorkingSetSize)
	}

	var pmc processMemoryCountersEx
	pmc.CB = uint32(unsafe.Sizeof(pmc))
	r2, _, _ := procGetProcessMemoryInfo.Call(
		uintptr(handle),
		uintptr(unsafe.Pointer(&pmc)),
		uintptr(pmc.CB),
	)
	if r2 == 0 {
		return 0
	}
	if pmc.WorkingSetSize > 0 {
		return uint64(pmc.WorkingSetSize)
	}
	return uint64(pmc.PrivateUsage)
}

func pidPrivateWorkingSetBytes(pid uint32) uint64 {
	if pid == uint32(os.Getpid()) {
		return processPrivateWorkingSetBytes(windows.CurrentProcess())
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.PROCESS_VM_READ, false, pid)
	if err != nil {
		h, err = windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
		if err != nil {
			return 0
		}
	}
	defer windows.CloseHandle(h)
	return processPrivateWorkingSetBytes(h)
}

// CurrentProcessMemoryMB returns the current process Private Working Set in MiB.
func CurrentProcessMemoryMB() float64 {
	bytes := processPrivateWorkingSetBytes(windows.CurrentProcess())
	if bytes == 0 {
		return 0
	}
	mb := float64(bytes) / (1024 * 1024)
	return math.Round(mb*10) / 10
}

// DesktopAndWebViewMemoryMB returns the combined Private Working Set in MiB of the
// current desktop process plus all descendant msedgewebview2.exe processes spawned by it.
func DesktopAndWebViewMemoryMB() float64 {
	selfPID := uint32(os.Getpid())
	totalBytes := processPrivateWorkingSetBytes(windows.CurrentProcess())

	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return math.Round((float64(totalBytes)/(1024*1024))*10) / 10
	}
	defer windows.CloseHandle(snap)

	type procNode struct {
		pid  uint32
		ppid uint32
		name string
	}
	childrenByPPID := map[uint32][]procNode{}

	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	if err := windows.Process32First(snap, &entry); err == nil {
		for {
			node := procNode{
				pid:  entry.ProcessID,
				ppid: entry.ParentProcessID,
				name: strings.ToLower(windows.UTF16ToString(entry.ExeFile[:])),
			}
			childrenByPPID[node.ppid] = append(childrenByPPID[node.ppid], node)
			if err := windows.Process32Next(snap, &entry); err != nil {
				break
			}
		}
	}

	// BFS from selfPID to collect all descendant msedgewebview2.exe processes.
	visited := map[uint32]bool{selfPID: true}
	queue := []uint32{selfPID}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, child := range childrenByPPID[cur] {
			if visited[child.pid] {
				continue
			}
			visited[child.pid] = true
			if child.name == "msedgewebview2.exe" {
				totalBytes += pidPrivateWorkingSetBytes(child.pid)
				queue = append(queue, child.pid)
			}
		}
	}

	mb := float64(totalBytes) / (1024 * 1024)
	return math.Round(mb*10) / 10
}
