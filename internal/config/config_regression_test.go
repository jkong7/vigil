package config

import "testing"

func TestRejectsNegativeRuntimeSettings(t *testing.T) {
	const monitor = "monitors:\n  - name: api\n    target: https://example.com\n"
	cases := map[string]string{
		"interval":   monitor + "    interval: -1s\n    timeout: -2s\n",
		"timeout":    monitor + "    timeout: -1s\n",
		"fail_after": monitor + "    fail_after: -1\n",
		"refresh":    "workbench:\n  enabled: true\n  refresh: -1s\n",
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse([]byte(raw)); err == nil {
				t.Fatal("accepted a negative runtime setting")
			}
		})
	}
}
