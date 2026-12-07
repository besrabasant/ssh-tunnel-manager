// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

const hostKeyScanTimeout = 5 * time.Second
const sha256FingerprintPrefix = "SHA256:"

// TrustSSHHost saves an offered key only when its fingerprint was independently verified.
func TrustSSHHost(configDir, address, fingerprint string) error {
	return TrustSSHHostContext(context.Background(), configDir, address, fingerprint)
}

// TrustSSHHostContext enrolls a verified key while honoring the caller's cancellation.
func TrustSSHHostContext(ctx context.Context, configDir, address, fingerprint string) error {
	canonical, err := ensureServerAddress(address)
	if err != nil {
		return err
	}
	if err := validateHostFingerprint(fingerprint); err != nil {
		return err
	}
	key, err := scanForFingerprint(ctx, canonical, fingerprint)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	pin := hostKeyPin{Address: canonical, KeyType: key.Type(), Fingerprint: fingerprint}
	return (&hostKeyPinStore{configDir: configDir}).save(pin)
}

func scanForFingerprint(ctx context.Context, address, fingerprint string) (ssh.PublicKey, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(host, "-") {
		return nil, fmt.Errorf("invalid SSH host %q", host)
	}
	output, err := scanHostKeys(ctx, host, port)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	if err != nil && len(output) == 0 {
		return nil, fmt.Errorf("scan SSH host keys for %q: %w", address, err)
	}
	return findScannedFingerprint(address, fingerprint, output)
}

func scanHostKeys(parent context.Context, host, port string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(parent, hostKeyScanTimeout)
	defer cancel()
	seconds := strconv.Itoa(int(hostKeyScanTimeout / time.Second))
	return exec.CommandContext(ctx, "ssh-keyscan", "-T", seconds, "-p", port, host).Output()
}

func findScannedFingerprint(address, fingerprint string, data []byte) (ssh.PublicKey, error) {
	key, err := parseScannedFingerprint(data, fingerprint)
	if err != nil {
		return nil, fmt.Errorf("%w for %q: %s", err, address, fingerprint)
	}
	return key, nil
}

func parseScannedFingerprint(data []byte, fingerprint string) (ssh.PublicKey, error) {
	for len(data) > 0 {
		_, _, key, _, rest, err := ssh.ParseKnownHosts(data)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		if key != nil && ssh.FingerprintSHA256(key) == fingerprint {
			return key, nil
		}
		data = rest
	}
	return nil, ErrSSHHostKeyUntrusted
}

func validateHostFingerprint(fingerprint string) error {
	encoded := strings.TrimPrefix(fingerprint, sha256FingerprintPrefix)
	decoded, err := base64.RawStdEncoding.DecodeString(encoded)
	if !strings.HasPrefix(fingerprint, sha256FingerprintPrefix) || err != nil || len(decoded) != sha256.Size {
		return fmt.Errorf("%w: expected SHA256:<base64>", ErrInvalidSSHHostFingerprint)
	}
	return nil
}
