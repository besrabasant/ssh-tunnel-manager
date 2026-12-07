// SPDX-License-Identifier: MIT
// Version: 1.0.0

package cmd

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/besrabasant/ssh-tunnel-manager/rpc"
	"github.com/spf13/cobra"
)

// testHostFingerprint is a valid SHA-256 SSH fingerprint used by parser tests.
const testHostFingerprint = "SHA256:02P0RCfg8/RrJXgR5ylWDb+Scd2xzd6s9GXbkoXn87k"

// TestConfirmHostTrustUsesYAndN checks the short approval choices and default response.
func TestConfirmHostTrustUsesYAndN(t *testing.T) {
	for _, answer := range []string{"y\n", "Y\n", "\n"} {
		command, output := trustPromptCommand(answer)
		challenge := rpc.HostKeyTrustChallenge{Address: "host:22", Fingerprint: testHostFingerprint, TrustedFingerprint: testHostFingerprint}
		if err := confirmHostTrust(command, challenge); err != nil {
			t.Fatalf("confirmHostTrust(%q) error = %v", answer, err)
		}
		if !strings.Contains(output.String(), testHostFingerprint) {
			t.Fatalf("prompt did not show fingerprint: %q", output.String())
		}
		if !strings.Contains(output.String(), "[Y/n]") {
			t.Fatalf("prompt did not show Y/n choices: %q", output.String())
		}
		if !strings.Contains(output.String(), "Currently trusted fingerprint: "+testHostFingerprint) {
			t.Fatalf("prompt did not show existing trusted fingerprint: %q", output.String())
		}
	}
	for _, answer := range []string{"n\n", "N\n", "yes\n", "no\n"} {
		command, _ := trustPromptCommand(answer)
		challenge := rpc.HostKeyTrustChallenge{Address: "host:22", Fingerprint: testHostFingerprint}
		if err := confirmHostTrust(command, challenge); !errors.Is(err, ErrHostTrustDeclined) {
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
