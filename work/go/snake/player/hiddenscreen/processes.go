// processes.go finds the processes of a hidden screen, by their environment and by their parents, and stops them.
// A process that has left its parent and its group is found too, unless it has cleared its environment as well.

package hiddenscreen

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

const (
	// stopTimeout is how long a killed process may take to be gone.
	stopTimeout = 5 * time.Second

	// environmentReads is how many times a process that shows no environment is read.
	environmentReads = 5
	// environmentPause is the time between two such reads.
	environmentPause = 5 * time.Millisecond
)

// processStat is what the kernel says about one process.
type processStat struct {
	// state is one letter; Z and X mean the process has ended.
	state  string
	parent int
	// started tells the process apart from a later one with the same pid.
	started uint64
}

// follow counts the process pid, which has not been waited for, among the command's processes.
func (s *screen) follow(pid int) {
	process, _ := readProcessStat(pid)
	s.found[pid] = process.started
}

// commandProcesses returns the running processes of the command: those with the screen's variables,
// their descendants and those of the followed process, and those returned before that still run.
func (s *screen) commandProcesses() []int {
	marked := processesWith("XDG_RUNTIME_DIR="+s.runtimeDir, "SNAKE_START=1")
	table := readProcessTable()
	for pid, started := range s.found {
		if table[pid].started != started {
			delete(s.found, pid)
		}
	}
	for _, pid := range marked {
		if process, ok := table[pid]; ok {
			s.found[pid] = process.started
		}
	}
	for grown := true; grown; {
		grown = false
		for pid, process := range table {
			_, known := s.found[pid]
			_, childOfKnown := s.found[process.parent]
			if !known && childOfKnown {
				s.found[pid] = process.started
				grown = true
			}
		}
	}
	var running []int
	for pid := range s.found {
		if state := table[pid].state; state != "Z" && state != "X" {
			running = append(running, pid)
		}
	}
	return running
}

// allProcesses returns every running process of the screen whose environment can be read.
func (s *screen) allProcesses() []int {
	return processesWith("XDG_RUNTIME_DIR=" + s.runtimeDir)
}

// readProcessTable returns every process there is, by its pid.
func readProcessTable() map[int]processStat {
	table := map[int]processStat{}
	for _, pid := range processIDs("stat") {
		if process, ok := readProcessStat(pid); ok {
			table[pid] = process
		}
	}
	return table
}

// readProcessStat returns what the kernel says about process pid, and false when there is no such process.
func readProcessStat(pid int) (processStat, bool) {
	content, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return processStat{}, false
	}
	// The fields follow the program's name, which stands in parentheses and may hold spaces and parentheses.
	fields := bytes.Fields(content[bytes.LastIndexByte(content, ')')+1:])
	parent, err := strconv.Atoi(string(fields[1]))
	if err != nil {
		panic(err)
	}
	started, err := strconv.ParseUint(string(fields[19]), 10, 64)
	if err != nil {
		panic(err)
	}
	return processStat{state: string(fields[0]), parent: parent, started: started}, true
}

// processIDs returns the processes that have the file name under /proc.
func processIDs(name string) []int {
	paths, err := filepath.Glob("/proc/[0-9]*/" + name)
	if err != nil {
		panic(err)
	}
	var pids []int
	for _, path := range paths {
		pid, err := strconv.Atoi(filepath.Base(filepath.Dir(path)))
		if err != nil {
			panic(err)
		}
		pids = append(pids, pid)
	}
	return pids
}

// processesWith returns the processes that were started with every one of entries in their environment.
func processesWith(entries ...string) []int {
	var found []int
	unread := processIDs("environ")
	for read := range environmentReads {
		if read > 0 {
			time.Sleep(environmentPause)
		}
		var silent []int
		for _, pid := range unread {
			// For a moment during an exec, the kernel shows a running process's environment as empty or refuses the read.
			// It always does so for a process that has ended, and for another user's, so the reads are limited.
			content, err := os.ReadFile(fmt.Sprintf("/proc/%d/environ", pid))
			if err != nil || len(content) == 0 {
				silent = append(silent, pid)
			} else if hasEntries(content, entries) {
				found = append(found, pid)
			}
		}
		unread = silent
	}
	return found
}

// hasEntries reports whether environ, as the kernel gives it, holds every one of entries.
func hasEntries(environ []byte, entries []string) bool {
	padded := append([]byte{0}, environ...)
	for _, entry := range entries {
		if !bytes.Contains(padded, []byte("\x00"+entry+"\x00")) {
			return false
		}
	}
	return true
}

// stopProcesses asks the processes that list returns to end, and kills those that have not after killAfter.
func stopProcesses(list func() []int, killAfter time.Duration) error {
	signal := syscall.SIGTERM
	// A process of another user refuses the signal, which must not spare the rest.
	var refused error
	for _, wait := range []time.Duration{killAfter, stopTimeout} {
		for deadline := time.Now().Add(wait); time.Now().Before(deadline); time.Sleep(pollInterval) {
			pids := list()
			if len(pids) == 0 {
				return nil
			}
			for _, pid := range pids {
				if err := syscall.Kill(pid, signal); err != nil && !errors.Is(err, syscall.ESRCH) {
					refused = fmt.Errorf("stop process %d: %w", pid, err)
				}
			}
		}
		signal = syscall.SIGKILL
	}
	return errors.Join(fmt.Errorf("processes %v did not end", list()), refused)
}
