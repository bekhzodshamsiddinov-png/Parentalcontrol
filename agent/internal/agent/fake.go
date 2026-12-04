package agent

import (
	"sync"

	"qalqon/internal/config"
	"qalqon/internal/policy"
)

// FakePlatform — testlar va Linuxda ishlab chiqish rejimi uchun.
type FakePlatform struct {
	mu        sync.Mutex
	Procs     []policy.Proc
	Killed    []uint32
	Sess      *Session
	Disc      int
	Enforced  int
	Flushed   int
	Helpers   int
	EnforceW  []string
}

func (f *FakePlatform) Enforce(c config.Config) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Enforced++
	return f.EnforceW
}

func (f *FakePlatform) Processes() ([]policy.Proc, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]policy.Proc(nil), f.Procs...), nil
}

func (f *FakePlatform) Kill(pid uint32) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Killed = append(f.Killed, pid)
	out := f.Procs[:0]
	for _, p := range f.Procs {
		if p.PID != pid {
			out = append(out, p)
		}
	}
	f.Procs = out
	return nil
}

func (f *FakePlatform) ActiveSession() (Session, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Sess == nil {
		return Session{}, false
	}
	return *f.Sess, true
}

func (f *FakePlatform) EnsureHelper(uint32) { f.mu.Lock(); f.Helpers++; f.mu.Unlock() }
func (f *FakePlatform) Disconnect(uint32) error {
	f.mu.Lock()
	f.Disc++
	f.mu.Unlock()
	return nil
}
func (f *FakePlatform) FlushDNS() { f.mu.Lock(); f.Flushed++; f.mu.Unlock() }
