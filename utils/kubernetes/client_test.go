package kubernetes

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDetectKubeConfigReturnsExplicitKubeconfigError(t *testing.T) {
	const invalidProxyURL = "://invalid-proxy"
	kubeconfig := []byte(`apiVersion: v1
kind: Config
clusters:
- name: test-cluster
  cluster:
    server: https://cluster.example.com
    proxy-url: "://invalid-proxy"
contexts:
- name: test-context
  context:
    cluster: test-cluster
    user: test-user
current-context: test-context
users:
- name: test-user
  user:
    token: test-token
`)

	kubeconfigPath := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(kubeconfigPath, kubeconfig, 0o600); err != nil {
		t.Fatalf("WriteFile(%q) error = %v", kubeconfigPath, err)
	}
	t.Setenv("KUBERNETES_SERVICE_HOST", "")
	t.Setenv("KUBERNETES_SERVICE_PORT", "")
	t.Setenv("KUBECONFIG", kubeconfigPath)

	_, _, err := detectKubeConfig(nil)
	if err == nil {
		t.Fatal("detectKubeConfig() error = nil, want invalid explicit kubeconfig error")
	}
	if !strings.Contains(err.Error(), invalidProxyURL) {
		t.Fatalf("detectKubeConfig() error = %q, want error for explicit proxy %q", err, invalidProxyURL)
	}
}

func TestProcessConfigUnsupportedType(t *testing.T) {
	cases := []struct {
		name       string
		input      interface{}
		wantSubstr string
	}{
		{name: "int", input: 42, wantSubstr: "unsupported kubeConfig type int"},
		{name: "nil", input: nil, wantSubstr: "unsupported kubeConfig type <nil>"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("ProcessConfig(%v, \"\") panicked: %v", tc.input, r)
				}
			}()

			cfg, cfgBytes, err := ProcessConfig(tc.input, "")
			if cfg != nil || cfgBytes != nil {
				t.Fatalf("ProcessConfig(%v, \"\") returned (%v, %v, %v), want (nil, nil, error)", tc.input, cfg, cfgBytes, err)
			}
			if err == nil {
				t.Fatalf("ProcessConfig(%v, \"\") error = nil, want %q", tc.input, tc.wantSubstr)
			}
			if !strings.Contains(err.Error(), tc.wantSubstr) {
				t.Fatalf("ProcessConfig(%v, \"\") error = %q, want substring %q", tc.input, err, tc.wantSubstr)
			}
		})
	}
}
