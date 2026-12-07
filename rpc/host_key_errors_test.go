// SPDX-License-Identifier: MIT
// Version: 1.0.0

package rpc

import (
	"fmt"
	"testing"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const testHostKeyFingerprint = "SHA256:02P0RCfg8/RrJXgR5ylWDb+Scd2xzd6s9GXbkoXn87k"

// TestHostKeyTrustChallengeFromErrorExtractsMetadata verifies the stable structured trust details.
func TestHostKeyTrustChallengeFromErrorExtractsMetadata(t *testing.T) {
	statusError, err := status.New(codes.Unknown, "untrusted host key").WithDetails(testHostKeyErrorInfo())
	if err != nil {
		t.Fatal(err)
	}
	challenge, ok := HostKeyTrustChallengeFromError(statusError.Err())
	if !ok || challenge.Address != "host:22" || challenge.Fingerprint != testHostKeyFingerprint || challenge.TrustedFingerprint != "" {
		t.Fatalf("challenge = %#v, valid = %v", challenge, ok)
	}
	wrapped, ok := HostKeyTrustChallengeFromError(fmt.Errorf("start tunnel: %w", statusError.Err()))
	if !ok || wrapped != challenge {
		t.Fatalf("wrapped challenge = %#v, valid = %v", wrapped, ok)
	}
}

// TestHostKeyTrustChallengeFromErrorRejectsUnrelatedAndMalformedDetails prevents false prompts.
func TestHostKeyTrustChallengeFromErrorRejectsUnrelatedAndMalformedDetails(t *testing.T) {
	for _, detail := range []*errdetails.ErrorInfo{{Reason: "OTHER", Domain: HostKeyErrorDomain}, {Reason: HostKeyUntrustedReason, Domain: HostKeyErrorDomain}} {
		statusError, err := status.New(codes.Unknown, "failure").WithDetails(detail)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := HostKeyTrustChallengeFromError(statusError.Err()); ok {
			t.Fatalf("unexpected host trust challenge from %#v", detail)
		}
	}
}

func testHostKeyErrorInfo() *errdetails.ErrorInfo {
	return &errdetails.ErrorInfo{
		Reason: HostKeyUntrustedReason, Domain: HostKeyErrorDomain,
		Metadata: map[string]string{HostKeyAddressMetadata: "host:22", HostKeyFingerprintMetadata: testHostKeyFingerprint},
	}
}
