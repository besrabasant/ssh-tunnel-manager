// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tui

import (
	"fmt"

	"charm.land/lipgloss/v2"
	"github.com/besrabasant/ssh-tunnel-manager/rpc"
)

func hostTrustPromptView(challenge rpc.HostKeyTrustChallenge) string {
	content := hostTrustPromptContent(challenge)
	return lipgloss.JoinVertical(lipgloss.Left, titleStyle.Render("Verify SSH Host Key"), borderStyle.Render(content))
}

func hostTrustPromptContent(challenge rpc.HostKeyTrustChallenge) string {
	content := fmt.Sprintf("SSH server: %s\nFingerprint: %s", challenge.Address, challenge.Fingerprint)
	if challenge.TrustedFingerprint != "" {
		content += fmt.Sprintf("\nCurrently trusted: %s", challenge.TrustedFingerprint)
	}
	return content + "\n\nVerify the fingerprint with the server administrator before approving it.\nY or Enter pins this key and retries. N or Esc cancels."
}
