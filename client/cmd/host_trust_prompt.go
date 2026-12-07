// SPDX-License-Identifier: MIT
// Version: 1.0.0

package cmd

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/besrabasant/ssh-tunnel-manager/config"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/tunnelmanager"
	pb "github.com/besrabasant/ssh-tunnel-manager/rpc"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

const (
	// untrustedHostMarker identifies the daemon's actionable host-key error.
	untrustedHostMarker = `SSH host key is not trusted for "`
	// presentedKeyMarker separates the SSH address from its presented fingerprint.
	presentedKeyMarker = `": presented `
	// fingerprintDelimiters terminate the displayed fingerprint in daemon errors.
	fingerprintDelimiters = "; ,"
	// trustDefaultAnswer is the affirmative response used by the Y/n prompt.
	trustDefaultAnswer = "y"
	// sha256Prefix identifies SHA-256 SSH host-key fingerprints.
	sha256Prefix = "SHA256:"
)

// ErrHostTrustDeclined indicates the user rejected an untrusted SSH host key.
var ErrHostTrustDeclined = errors.New("SSH host key trust declined")

// startTunnelWithHostTrust prompts only on a terminal and retries after explicit approval.
func startTunnelWithHostTrust(cmd *cobra.Command, client pb.DaemonServiceClient, request *pb.StartTunnelRequest) (*pb.StartTunnelResponse, error) {
	response, err := startTunnelRequest(client, request)
	if err == nil || !terminalInput(cmd.InOrStdin()) {
		return response, err
	}
	address, fingerprint, ok := untrustedHostFingerprint(err)
	if !ok {
		return nil, err
	}
	if err := confirmHostTrust(cmd, address, fingerprint); err != nil {
		return nil, err
	}
	if err := tunnelmanager.TrustSSHHost(configuredConfigDir(), address, fingerprint); err != nil {
		return nil, fmt.Errorf("pin SSH host key: %w", err)
	}
	return startTunnelRequest(client, request)
}

// startTunnelRequest makes one bounded tunnel-start request to the daemon.
func startTunnelRequest(client pb.DaemonServiceClient, request *pb.StartTunnelRequest) (*pb.StartTunnelResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), config.TunnelOperationTimeout)
	defer cancel()
	return client.StartTunnel(ctx, request)
}

// terminalInput reports whether input comes from an interactive terminal.
func terminalInput(input io.Reader) bool {
	file, ok := input.(*os.File)
	return ok && term.IsTerminal(int(file.Fd()))
}

// untrustedHostFingerprint extracts a validated address and SHA-256 fingerprint from an RPC error.
func untrustedHostFingerprint(err error) (string, string, bool) {
	message := err.Error()
	marker := strings.Index(message, untrustedHostMarker)
	if marker < 0 {
		return "", "", false
	}
	return parseUntrustedHostDetails(message[marker+len(untrustedHostMarker):])
}

// parseUntrustedHostDetails parses the server address and presented key after the error marker.
func parseUntrustedHostDetails(message string) (string, string, bool) {
	addressEnd := strings.Index(message, presentedKeyMarker)
	if addressEnd < 1 {
		return "", "", false
	}
	fingerprint := message[addressEnd+len(presentedKeyMarker):]
	if end := strings.IndexAny(fingerprint, fingerprintDelimiters); end >= 0 {
		fingerprint = fingerprint[:end]
	}
	if !validPresentedFingerprint(fingerprint) {
		return "", "", false
	}
	return message[:addressEnd], fingerprint, true
}

// validPresentedFingerprint validates the base64 payload and SHA-256 digest size.
func validPresentedFingerprint(fingerprint string) bool {
	encoded := strings.TrimPrefix(fingerprint, sha256Prefix)
	decoded, err := base64.RawStdEncoding.DecodeString(encoded)
	return strings.HasPrefix(fingerprint, sha256Prefix) && err == nil && len(decoded) == sha256.Size
}

// confirmHostTrust displays the identity and reads the Y/n approval response.
func confirmHostTrust(cmd *cobra.Command, address, fingerprint string) error {
	if err := showHostTrustPrompt(cmd.ErrOrStderr(), address, fingerprint); err != nil {
		return err
	}
	answer, err := readHostTrustAnswer(cmd.InOrStdin())
	if err != nil {
		return fmt.Errorf("read host trust confirmation: %w", err)
	}
	if !trustAnswerApproved(answer) {
		return fmt.Errorf("%w for %s", ErrHostTrustDeclined, address)
	}
	return nil
}

// trustAnswerApproved applies the Y/n prompt's default affirmative response.
func trustAnswerApproved(answer string) bool {
	answer = strings.TrimSpace(answer)
	return answer == "" || strings.EqualFold(answer, trustDefaultAnswer)
}

// showHostTrustPrompt explains the verification requirement before asking for approval.
func showHostTrustPrompt(output io.Writer, address, fingerprint string) error {
	_, err := fmt.Fprintf(output, "SSH server %s is presenting untrusted key %s. Verify this fingerprint with the server administrator before trusting it.\nTrust this exact key and retry? [Y/n]: ", address, fingerprint)
	return err
}

// readHostTrustAnswer reads one line, accepting a final line without a newline.
func readHostTrustAnswer(input io.Reader) (string, error) {
	answer, err := bufio.NewReader(input).ReadString('\n')
	if errors.Is(err, io.EOF) && answer != "" {
		return answer, nil
	}
	return answer, err
}
