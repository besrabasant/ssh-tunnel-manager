// SPDX-License-Identifier: MIT
// Version: 1.0.0

package main

import "testing"

func TestValidDaemonToken(t *testing.T) {
	if !validDaemonToken([]string{"Bearer secret"}, "secret") {
		t.Fatal("valid token was rejected")
	}
	if validDaemonToken([]string{"Bearer wrong", "Bearer secret"}, "secret") {
		t.Fatal("multiple authorization values were accepted")
	}
	if validDaemonToken([]string{"secret"}, "secret") {
		t.Fatal("authorization without the Bearer scheme was accepted")
	}
}
