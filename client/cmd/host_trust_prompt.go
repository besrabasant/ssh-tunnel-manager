// SPDX-License-Identifier: MIT
// Version: 1.0.0

package cmd

import (
	"bufio"
	"context"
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
	// trustDefaultAnswer is the affirmative response used by the Y/n prompt.
	trustDefaultAnswer = "y"
)

// ErrHostTrustDeclined indicates the user rejected an untrusted SSH host key.
var ErrHostTrustDeclined = errors.New("SSH host key trust declined")

// startTunnelWithHostTrust prompts only on a terminal and retries after explicit approval.
func startTunnelWithHostTrust(cmd *cobra.Command, client pb.DaemonServiceClient, request *pb.StartTunnelRequest) (*pb.StartTunnelResponse, error) {
	response, err := startTunnelRequest(cmd.Context(), client, request)
	if err == nil || !terminalInput(cmd.InOrStdin()) {
		return response, err
	}
	challenge, ok := pb.HostKeyTrustChallengeFromError(err)
	if !ok {
		return nil, err
	}
	if err := confirmHostTrust(cmd, challenge); err != nil {
		return nil, err
	}
	if err := tunnelmanager.TrustSSHHostContext(cmd.Context(), configuredConfigDir(), challenge.Address, challenge.Fingerprint); err != nil {
		return nil, fmt.Errorf("pin SSH host key: %w", err)
	}
	return startTunnelRequest(cmd.Context(), client, request)
}

// startTunnelRequest makes one bounded tunnel-start request to the daemon.
func startTunnelRequest(parent context.Context, client pb.DaemonServiceClient, request *pb.StartTunnelRequest) (*pb.StartTunnelResponse, error) {
	ctx, cancel := context.WithTimeout(parent, config.TunnelOperationTimeout)
	defer cancel()
	return client.StartTunnel(ctx, request)
}

// terminalInput reports whether input comes from an interactive terminal.
func terminalInput(input io.Reader) bool {
	file, ok := input.(*os.File)
	return ok && term.IsTerminal(int(file.Fd()))
}

// confirmHostTrust displays the identity and reads the Y/n approval response.
func confirmHostTrust(cmd *cobra.Command, challenge pb.HostKeyTrustChallenge) error {
	if err := showHostTrustPrompt(cmd.ErrOrStderr(), challenge); err != nil {
		return err
	}
	answer, err := readHostTrustAnswer(cmd.InOrStdin())
	if err != nil {
		return fmt.Errorf("read host trust confirmation: %w", err)
	}
	if !trustAnswerApproved(answer) {
		return fmt.Errorf("%w for %s", ErrHostTrustDeclined, challenge.Address)
	}
	return nil
}

// trustAnswerApproved applies the Y/n prompt's default affirmative response.
func trustAnswerApproved(answer string) bool {
	answer = strings.TrimSpace(answer)
	return answer == "" || strings.EqualFold(answer, trustDefaultAnswer)
}

// showHostTrustPrompt explains the verification requirement before asking for approval.
func showHostTrustPrompt(output io.Writer, challenge pb.HostKeyTrustChallenge) error {
	if challenge.TrustedFingerprint != "" {
		if _, err := fmt.Fprintf(output, "Currently trusted fingerprint: %s\n", challenge.TrustedFingerprint); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(output, "SSH server %s is presenting untrusted key %s. Verify this fingerprint with the server administrator before trusting it.\nTrust this exact key and retry? [Y/n]: ", challenge.Address, challenge.Fingerprint)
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
