// SPDX-License-Identifier: MIT
// Version: 1.0.0

package application

import (
	"context"
	"sync"
)

const profileLockCapacity = 1

type profileLock struct {
	permit chan struct{}
	refs   int
}

type profileLocks struct {
	mu      sync.Mutex
	entries map[string]*profileLock
}

func newProfileLocks() *profileLocks {
	return &profileLocks{entries: make(map[string]*profileLock)}
}

func (locks *profileLocks) acquire(ctx context.Context, name string) (func(), error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	entry := locks.retain(name)
	select {
	case <-entry.permit:
		if err := ctx.Err(); err != nil {
			entry.permit <- struct{}{}
			locks.release(name, entry)
			return nil, err
		}
		return locks.releaseFunc(name, entry), nil
	case <-ctx.Done():
		locks.release(name, entry)
		return nil, ctx.Err()
	}
}

func (locks *profileLocks) retain(name string) *profileLock {
	locks.mu.Lock()
	defer locks.mu.Unlock()
	entry := locks.entries[name]
	if entry == nil {
		entry = &profileLock{permit: make(chan struct{}, profileLockCapacity)}
		entry.permit <- struct{}{}
		locks.entries[name] = entry
	}
	entry.refs++
	return entry
}

func (locks *profileLocks) releaseFunc(name string, entry *profileLock) func() {
	return func() { entry.permit <- struct{}{}; locks.release(name, entry) }
}

func (locks *profileLocks) release(name string, entry *profileLock) {
	locks.mu.Lock()
	defer locks.mu.Unlock()
	entry.refs--
	if entry.refs == 0 {
		delete(locks.entries, name)
	}
}
