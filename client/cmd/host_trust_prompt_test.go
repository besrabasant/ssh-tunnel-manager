// SPDX-License-Identifier: MIT
// Version: 1.0.0

package cmd

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// testHostFingerprint is a valid SHA-256 SSH fingerprint used by parser tests.
const testHostFingerprint = "SHA256:02P0RCfg8/RrJXgR5ylWDb+Scd2xzd6s9GXbkoXn87k"

// TestUntrustedHostFingerprintExtractsRPCError verifies that only the expected RPC error prompts.
func TestUntrustedHostFingerprintExtractsRPCError(t *testing.T) {
	err := errors.New(`rpc error: code = Unknown desc = failed to start tunnel: SSH host key is not trusted for "160.30.146.244:22": presented ` + testHostFingerprint + `; verify it independently`)
	address, fingerprint, ok := untrustedHostFingerprint(err)
	if !ok || address != "160.30.146.244:22" || fingerprint != testHostFingerprint {
		t.Fatalf("untrustedHostFingerprint() = %q, %q, %v", address, fingerprint, ok)
	}
}

// TestUntrustedHostFingerprintRejectsOtherOrMalformedErrors avoids prompting on unrelated failures.
func TestUntrustedHostFingerprintRejectsOtherOrMalformedErrors(t *testing.T) {
	for _, message := range []string{"connection refused", `SSH host key is not trusted for "host:22": presented SHA256:bad`} {
		if _, _, ok := untrustedHostFingerprint(errors.New(message)); ok {
			t.Fatalf("unexpected host trust prompt for %q", message)
		}
	}
}

// TestConfirmHostTrustUsesYAndN checks the short approval choices and default response.
func TestConfirmHostTrustUsesYAndN(t *testing.T) {
	for _, answer := range []string{"y\n", "Y\n", "\n"} {
		command, output := trustPromptCommand(answer)
		if err := confirmHostTrust(command, "host:22", testHostFingerprint); err != nil {
			t.Fatalf("confirmHostTrust(%q) error = %v", answer, err)
		}
		if !strings.Contains(output.String(), testHostFingerprint) {
			t.Fatalf("prompt did not show fingerprint: %q", output.String())
		}
		if !strings.Contains(output.String(), "[Y/n]") {
			t.Fatalf("prompt did not show Y/n choices: %q", output.String())
		}
	}
	for _, answer := range []string{"n\n", "N\n", "yes\n", "no\n"} {
		command, _ := trustPromptCommand(answer)
		if err := confirmHostTrust(command, "host:22", testHostFingerprint); !errors.Is(err, ErrHostTrustDeclined) {
			t.Fatalf("confirmHostTrust(%q) error = %v", answer, err)
		}
	}
}

// TestTerminalInputRejectsPipedInput prevents automation from consuming a queued answer.
func TestTerminalInputRejectsPipedInput(t *testing.T) {
	if terminalInput(strings.NewReader("yes\n")) {
		t.Fatal("piped input was treated as an interactive terminal")
	}
}

// trustPromptCommand prepares a Cobra command with test input and captured error output.
func trustPromptCommand(answer string) (*cobra.Command, *bytes.Buffer) {
	command := &cobra.Command{}
	output := new(bytes.Buffer)
	command.SetIn(strings.NewReader(answer))
	command.SetErr(output)
	return command, output
}
