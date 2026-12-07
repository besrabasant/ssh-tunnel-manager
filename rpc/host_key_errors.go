// SPDX-License-Identifier: MIT
// Version: 1.0.0

package rpc

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/status"
)

const (
	sha256HostKeyPrefix = "SHA256:"
	// HostKeyUntrustedReason is the stable ErrorInfo reason sent for SSH trust challenges.
	HostKeyUntrustedReason = "SSH_HOST_KEY_UNTRUSTED"
	// HostKeyErrorDomain identifies SSH Tunnel Manager's structured error metadata.
	HostKeyErrorDomain = "ssh-tunnel-manager"
	// HostKeyAddressMetadata names the server address metadata field.
	HostKeyAddressMetadata = "address"
	// HostKeyFingerprintMetadata names the presented fingerprint metadata field.
	HostKeyFingerprintMetadata = "fingerprint"
	// HostKeyTrustedFingerprintMetadata names the currently pinned fingerprint field.
	HostKeyTrustedFingerprintMetadata = "trusted_fingerprint"
)

// HostKeyTrustChallenge contains the structured host identity data needed by clients.
type HostKeyTrustChallenge struct {
	Address            string
	Fingerprint        string
	TrustedFingerprint string
}

// HostKeyTrustChallengeFromError extracts a validated trust challenge from a gRPC status.
func HostKeyTrustChallengeFromError(err error) (HostKeyTrustChallenge, bool) {
	for current := err; current != nil; current = errors.Unwrap(current) {
		if challenge, ok := hostKeyTrustChallengeFromStatus(current); ok {
			return challenge, true
		}
	}
	return HostKeyTrustChallenge{}, false
}

func hostKeyTrustChallengeFromStatus(err error) (HostKeyTrustChallenge, bool) {
	statusError, ok := status.FromError(err)
	if !ok {
		return HostKeyTrustChallenge{}, false
	}
	return hostKeyChallengeFromDetails(statusError.Details())
}

func hostKeyChallengeFromDetails(details []any) (HostKeyTrustChallenge, bool) {
	for _, detail := range details {
		if challenge, ok := hostKeyChallengeFromDetail(detail); ok {
			return challenge, true
		}
	}
	return HostKeyTrustChallenge{}, false
}

func hostKeyChallengeFromDetail(detail any) (HostKeyTrustChallenge, bool) {
	info, ok := detail.(*errdetails.ErrorInfo)
	if !ok || info.Reason != HostKeyUntrustedReason || info.Domain != HostKeyErrorDomain {
		return HostKeyTrustChallenge{}, false
	}
	challenge := HostKeyTrustChallenge{
		Address:            info.Metadata[HostKeyAddressMetadata],
		Fingerprint:        info.Metadata[HostKeyFingerprintMetadata],
		TrustedFingerprint: info.Metadata[HostKeyTrustedFingerprintMetadata],
	}
	return challenge, validHostKeyChallenge(challenge)
}

func validHostKeyChallenge(challenge HostKeyTrustChallenge) bool {
	if challenge.Address == "" || !strings.HasPrefix(challenge.Fingerprint, sha256HostKeyPrefix) {
		return false
	}
	encoded := strings.TrimPrefix(challenge.Fingerprint, sha256HostKeyPrefix)
	decoded, err := base64.RawStdEncoding.DecodeString(encoded)
	return err == nil && len(decoded) == sha256.Size
}
