// SPDX-License-Identifier: MIT
// Version: 1.0.0

package pluginapi

import (
	"strings"
	"testing"
)

func TestPluginEnvironmentFiltersAndOverridesValues(t *testing.T) {
	t.Setenv("SSHTM_TEST_PLUGIN_SECRET", "allowed-secret")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "ambient-secret")
	t.Setenv(pluginConfigDirEnv, "untrusted-config-dir")
	environment := strings.Join(pluginEnvironment("/private/plugin", []string{"SSHTM_TEST_PLUGIN_SECRET"}), "\n")
	assertContains(t, environment, "SSHTM_TEST_PLUGIN_SECRET=allowed-secret")
	assertContains(t, environment, pluginConfigDirEnv+"=/private/plugin")
	assertNotContains(t, environment, "ambient-secret")
	assertNotContains(t, environment, "untrusted-config-dir")
}

func assertContains(t *testing.T, value, expected string) {
	t.Helper()
	if !strings.Contains(value, expected) {
		t.Fatalf("environment does not contain %q", expected)
	}
}

func assertNotContains(t *testing.T, value, unexpected string) {
	t.Helper()
	if strings.Contains(value, unexpected) {
		t.Fatalf("environment unexpectedly contains %q", unexpected)
	}
}
