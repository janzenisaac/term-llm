package llm

import (
	"testing"
	"time"

	"github.com/term-llm/term-llm/internal/config"
	"github.com/term-llm/term-llm/internal/providerspec"
)

func clearProviderEnv(t *testing.T) {
	t.Helper()
	for _, spec := range config.BuiltinProviders() {
		for _, v := range spec.EnablingEnv() {
			t.Setenv(v, "")
		}
	}
}

func TestProviderConfiguredVia(t *testing.T) {
	clearProviderEnv(t)
	t.Setenv("XAI_API_KEY", "xai-test")
	t.Setenv("VLLM_API_KEY", "vllm-test") // no default endpoint: not enough for vllm
	t.Setenv("AWS_PROFILE", "work")       // generic AWS state: not enough for bedrock

	enabled, disabled := true, false
	cfg := &config.Config{
		DefaultProvider: "zen",
		Providers: map[string]config.ProviderConfig{
			"openai":    {Model: "gpt-5"},
			"anthropic": {Model: "claude-sonnet-4-6", FromDefaults: true},
			"copilot":   {Enabled: &disabled},
			"corp-llm":  {Type: config.ProviderTypeOpenAICompat},
			"old-llm":   {Type: config.ProviderTypeOpenAICompat, Enabled: &disabled},
			"gemini":    {Enabled: &enabled},
		},
	}
	loggedIn := func(name string) bool { return name == "claude-bin" || name == "copilot" }

	for name, want := range map[string]string{
		"openai":     config.ConfiguredViaConfig,
		"gemini":     config.ConfiguredViaConfig,
		"corp-llm":   config.ConfiguredViaConfig,
		"zen":        config.ConfiguredViaDefault,
		"xai":        config.ConfiguredViaEnv,
		"claude-bin": config.ConfiguredViaLogin,
		"anthropic":  "", // only schema defaults
		"copilot":    "", // signed in but disabled
		"old-llm":    "",
		"vllm":       "",
		"bedrock":    "",
		"grok":       "",
		"unknown":    "",
	} {
		if got := cfg.ProviderConfiguredVia(name, loggedIn); got != want {
			t.Errorf("ProviderConfiguredVia(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestProviderCompletionsOmitGatedProxyBindings(t *testing.T) {
	cfg := &config.Config{
		DefaultProvider: "cursor-bin",
		Providers: map[string]config.ProviderConfig{
			"cursor-bin": {ProxyBinding: "gated:unsupported delegation"},
			"openai":     {ProxyBinding: "https://proxy.example.test/openai"},
		},
	}
	for _, prefix := range []string{"cursor", "cursor-bin:"} {
		if got := GetProviderCompletions(prefix, false, cfg); len(got) != 0 {
			t.Errorf("completion for %q = %v, want none", prefix, got)
		}
	}
	if !ProviderSelectable(cfg, "openai") {
		t.Fatal("advertised proxy route should still be selectable")
	}
}

func TestProviderCredentialCache_ReusesProbesUntilTTL(t *testing.T) {
	now := time.Unix(1_000, 0)
	calls := 0
	signedIn := false
	cache := ProviderCredentialCache{
		Now: func() time.Time { return now },
		Detect: func(name string) bool {
			if name == "chatgpt" {
				calls++
			}
			return name == "chatgpt" && signedIn
		},
	}

	if cache.Has("chatgpt") {
		t.Fatal("chatgpt reported signed in before login")
	}
	signedIn = true
	if cache.Has("chatgpt") || calls != 1 {
		t.Fatalf("cache refreshed early: calls = %d", calls)
	}
	now = now.Add(ProviderCredentialCacheTTL)
	if !cache.Has("chatgpt") || calls != 2 {
		t.Fatalf("cache did not refresh after TTL: calls = %d", calls)
	}
}

func TestCredentialCacheDoesNotProbeAgyIncidentally(t *testing.T) {
	calls := map[string]int{}
	cache := ProviderCredentialCache{Detect: func(name string) bool { calls[name]++; return true }}
	if !cache.Has("chatgpt") {
		t.Fatal("missing probe")
	}
	if calls["agy-bin"] != 0 {
		t.Fatal("other provider lookup inspected agy credentials")
	}
	yes := true
	cfg := &config.Config{Providers: map[string]config.ProviderConfig{"safe-work": {Type: config.ProviderTypeAgyBin, Safe: &yes}}}
	if !hasSafeAgyProvider(cfg) {
		t.Fatal("safe alias not recognized for credential-free warmup")
	}
}

func TestSafeAgyAvailabilityNeverProbesCredentials(t *testing.T) {
	yes := true
	old := availabilityLookPath
	availabilityLookPath = func(name string) (string, error) {
		if name != "agy" {
			t.Fatal(name)
		}
		return "/synthetic/agy", nil
	}
	defer func() { availabilityLookPath = old }()
	oldProbe := availabilityProbes[providerspec.AvailabilityAgyBin]
	availabilityProbes[providerspec.AvailabilityAgyBin] = func() bool { t.Fatal("legacy credential probe called"); return false }
	defer func() { availabilityProbes[providerspec.AvailabilityAgyBin] = oldProbe }()

	// Both explicit safe: true and default (nil/empty) configs check only PATH.
	for _, cfg := range []*config.Config{
		nil,
		{},
		{Providers: map[string]config.ProviderConfig{"agy-bin": {}}},
		{Providers: map[string]config.ProviderConfig{"agy-bin": {Safe: &yes}}},
	} {
		cache := ProviderCredentialCache{Config: cfg}
		if !cache.Has("agy-bin") || !cache.HasForConfig(cfg, "agy-bin") {
			t.Fatalf("installed binary not available for cfg=%+v", cfg)
		}
		if !ProviderHasLocalCredentialsForConfig(cfg, "agy-bin") {
			t.Fatalf("config-aware probe failed for cfg=%+v", cfg)
		}
	}
	if !ProviderHasLocalCredentials("agy-bin") {
		t.Fatal("default unscoped probe failed")
	}

	// Proxy-bound with unset safe defaults to legacy; explicit safe: true wins.
	proxyDefault := &config.Config{Providers: map[string]config.ProviderConfig{"agy-bin": {ProxyBinding: "https://proxy.example.test/agy"}}}
	if SafeAgyConfigured(proxyDefault, "agy-bin") {
		t.Fatal("proxy-bound agy-bin with unset safe must default to legacy")
	}
	proxySafe := &config.Config{Providers: map[string]config.ProviderConfig{"agy-bin": {Safe: &yes, ProxyBinding: "https://proxy.example.test/agy"}}}
	if !SafeAgyConfigured(proxySafe, "agy-bin") {
		t.Fatal("explicit safe: true must win over proxy binding")
	}
}

func TestExplicitLegacyAvailabilityDoesNotInheritCachedSafeMode(t *testing.T) {
	yes, no := true, false
	oldCfg := &config.Config{Providers: map[string]config.ProviderConfig{"agy-bin": {Safe: &yes}}}
	newCfg := &config.Config{Providers: map[string]config.ProviderConfig{"agy-bin": {Safe: &no}}}
	probes := 0
	cache := ProviderCredentialCache{Config: oldCfg, Detect: func(string) bool { probes++; return true }}
	if !cache.HasForConfig(newCfg, "agy-bin") || probes != 1 {
		t.Fatal("explicit legacy availability inherited stale safe config")
	}
}

func TestNamedSafeAgySuppressesUnconfiguredLegacyDiscovery(t *testing.T) {
	yes, no := true, false
	cfg := &config.Config{Providers: map[string]config.ProviderConfig{"safe-agy": {Type: config.ProviderTypeAgyBin, Safe: &yes}}}
	probes := 0
	cache := ProviderCredentialCache{Detect: func(name string) bool {
		if name == "agy-bin" {
			probes++
		}
		return true
	}}
	old := availabilityProbes[providerspec.AvailabilityAgyBin]
	availabilityProbes[providerspec.AvailabilityAgyBin] = func() bool { probes++; return true }
	t.Cleanup(func() { availabilityProbes[providerspec.AvailabilityAgyBin] = old })
	if cache.HasForConfig(cfg, "agy-bin") || ProviderHasLocalCredentialsForConfig(cfg, "agy-bin") || probes != 0 {
		t.Fatalf("named safe profile probed/discovered legacy agy: %d probes", probes)
	}
	// Even a previously cached login must not bypass safe-mode suppression.
	if !cache.Has("agy-bin") || !cache.HasForConfig(nil, "agy-bin") {
		t.Fatal("legacy probe fixture")
	}
	if cache.HasForConfig(cfg, "agy-bin") {
		t.Fatal("cached legacy login bypassed suppression")
	}
	cfg.Providers["agy-bin"] = config.ProviderConfig{Safe: &no}
	if !cache.HasForConfig(cfg, "agy-bin") || !ProviderHasLocalCredentialsForConfig(cfg, "agy-bin") {
		t.Fatal("explicit legacy entry suppressed")
	}
}

func TestNamedSafeAgySuppressesDisabledLegacyDiscovery(t *testing.T) {
	yes, no := true, false
	cfg := &config.Config{Providers: map[string]config.ProviderConfig{
		"safe-agy": {Type: config.ProviderTypeAgyBin, Safe: &yes},
		"agy-bin":  {Enabled: &no},
		"copilot":  {Enabled: &no},
	}}
	old := availabilityProbes[providerspec.AvailabilityAgyBin]
	availabilityProbes[providerspec.AvailabilityAgyBin] = func() bool {
		t.Error("config-aware lookup probed legacy agy credentials")
		return true
	}
	t.Cleanup(func() { availabilityProbes[providerspec.AvailabilityAgyBin] = old })
	if ProviderHasLocalCredentialsForConfig(cfg, "agy-bin") {
		t.Error("disabled legacy agy reported available")
	}
	cache := ProviderCredentialCache{Detect: func(name string) bool {
		t.Errorf("HasForConfig probed %s", name)
		return true
	}}
	if cache.HasForConfig(cfg, "agy-bin") {
		t.Error("disabled legacy agy was cached as available")
	}

	builtins := config.GetBuiltInProviderNames()
	last := builtins[len(builtins)-1] // Wait for warmup to reach the last enabled entry.
	if cfg.ProviderDisabled(last) {
		t.Fatalf("warmup sentinel %s is disabled", last)
	}
	probed := make(chan string, len(builtins))
	warm := ProviderCredentialCache{Detect: func(name string) bool {
		probed <- name
		return true
	}}
	warm.Warm(cfg)
	deadline := time.After(10 * time.Second)
	for {
		select {
		case name := <-probed:
			if cfg.ProviderDisabled(name) {
				t.Errorf("Warm probed disabled built-in %s", name)
			}
			if name == last {
				return
			}
		case <-deadline:
			t.Fatal("Warm did not finish probing enabled built-ins")
		}
	}
}
