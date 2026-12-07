package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/term-llm/term-llm/internal/proxyprofile"
)

func TestAgySafeCompatibilityAndProxyMerge(t *testing.T) {
	yes, no := true, false
	for _, safe := range []*bool{&yes, &no} {
		if err := ValidateProviderCompatibility("work", &ProviderConfig{Type: ProviderTypeAgyBin, Safe: safe}); err != nil {
			t.Fatal(err)
		}
		if err := ValidateProviderCompatibility("work", &ProviderConfig{Type: ProviderTypeClaudeBin, Safe: safe}); err == nil {
			t.Fatal("safe accepted on claude-bin")
		}
	}
	for _, safe := range []*bool{nil, &yes, &no} {
		pc := ProviderConfig{Type: ProviderTypeAgyBin, Safe: safe}
		mergeDiscoveredProtocolFields(&pc, proxyprofile.ClientProviderConfig{}, func(string, bool) bool { return false })
		if pc.Safe != safe {
			t.Fatal("discovery changed local safe mode")
		}
	}
	pc := ProviderConfig{Type: ProviderTypeAgyBin, Safe: &yes, ProxyBinding: "bound"}
	for _, err := range []error{ValidateProviderCompatibility("work", &pc), pc.ResolveCredentials("work"), pc.ResolveForInference()} {
		if err == nil || !strings.Contains(err.Error(), "safe: false") {
			t.Fatalf("%v", err)
		}
	}
	// Proxy-bound configs with unset safe default to legacy (false) and remain valid.
	proxyDefault := ProviderConfig{Type: ProviderTypeAgyBin, ProxyBinding: "bound"}
	if proxyDefault.AgySafeEnabled() {
		t.Fatal("proxy-bound config with unset safe must default to false")
	}
	if err := ValidateProviderCompatibility("work", &proxyDefault); err != nil {
		t.Fatalf("proxy-bound unset safe rejected: %v", err)
	}
	// Explicit safe: true always wins over proxy bindings.
	if !pc.AgySafeEnabled() {
		t.Fatal("explicit safe: true must win even when proxy-bound")
	}
	// Non-proxy configs default to safe: true, including nil receiver.
	var nilPC *ProviderConfig
	if !nilPC.AgySafeEnabled() || !(&ProviderConfig{Type: ProviderTypeAgyBin}).AgySafeEnabled() {
		t.Fatal("non-proxy agy-bin must default to safe: true")
	}
	if (&ProviderConfig{Type: ProviderTypeAgyBin, Safe: &no}).AgySafeEnabled() {
		t.Fatal("explicit safe: false must disable safe mode")
	}
	if (&ProviderConfig{Type: ProviderTypeAgyBin, Env: map[string]string{"TERM_LLM_AGY_PROXY_ROOT": "https://proxy.example.test/agy"}}).AgySafeEnabled() {
		t.Fatal("env proxy root with unset safe must default to false")
	}
	if !(&ProviderConfig{Type: ProviderTypeAgyBin, Safe: &yes, Env: map[string]string{"TERM_LLM_AGY_PROXY_ROOT": "https://proxy.example.test/agy"}}).AgySafeEnabled() {
		t.Fatal("explicit safe: true must win over env proxy root")
	}
}

func TestAgySafeConfigLoadsOptInAndNilDefault(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	path, err := GetConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	data := `providers:
  agy-bin:
    safe: true
  legacy:
    type: agy-bin
    safe: false
  omitted:
    type: agy-bin
`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if value := cfg.Providers["agy-bin"].Safe; value == nil || !*value {
		t.Fatal("opt-in not loaded")
	}
	if value := cfg.Providers["legacy"].Safe; value == nil || *value {
		t.Fatal("explicit false not loaded")
	}
	omitted := cfg.Providers["omitted"]
	if omitted.Safe != nil {
		t.Fatal("nil default changed")
	}
	if !omitted.AgySafeEnabled() {
		t.Fatal("omitted safe must default to true for non-proxy config")
	}
	if err := Save(cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}
	reloaded, err := Load()
	if err != nil {
		t.Fatalf("reload after Save: %v", err)
	}
	if value := reloaded.Providers["legacy"].Safe; value == nil || *value {
		t.Fatal("Save lost explicit safe: false")
	}
	if value := reloaded.Providers["agy-bin"].Safe; value == nil || !*value {
		t.Fatal("Save lost explicit safe: true")
	}
	if reloaded.Providers["omitted"].Safe != nil {
		t.Fatal("Save materialized nil safe")
	}
}
