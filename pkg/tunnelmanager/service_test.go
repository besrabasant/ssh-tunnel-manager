// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"errors"
	"testing"
)

func TestCollectStartResultReadsFailureAfterClosedResultChannel(t *testing.T) {
	wantErr := errors.New("startup failed")
	results := make(chan string, 1)
	failures := make(chan error, 1)
	results <- "starting"
	failures <- wantErr
	close(results)
	close(failures)
	output, err := collectStartResult(results, failures)
	if output != "starting\n" || !errors.Is(err, wantErr) {
		t.Fatalf("output = %q, err = %v", output, err)
	}
}
