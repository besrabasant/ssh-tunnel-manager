// SPDX-License-Identifier: MIT
// Version: 1.0.0

package application

import (
	"context"
	"errors"
	"testing"
)

func TestProfileLockSerializesSameProfileAndAllowsIndependentProfiles(t *testing.T) {
	locks := newProfileLocks()
	release, err := locks.acquire(context.Background(), "same")
	if err != nil {
		t.Fatal(err)
	}
	other, err := locks.acquire(context.Background(), "other")
	if err != nil {
		t.Fatal(err)
	}
	defer other()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := locks.acquire(ctx, "same"); !errors.Is(err, context.Canceled) {
		t.Fatalf("acquire error = %v", err)
	}
	release()
	if next, err := locks.acquire(context.Background(), "same"); err != nil {
		t.Fatal(err)
	} else {
		next()
	}
}
