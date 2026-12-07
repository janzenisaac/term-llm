package usage

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/term-llm/term-llm/internal/config"
	"github.com/term-llm/term-llm/internal/llm/core"
	"github.com/term-llm/term-llm/internal/llm/factory"
)

//go:embed testdata/agy-usage-1.5.25.json
var safeUsageFixture []byte

type fakeSafeUsage struct{ factory.AgyProvider }

func (fakeSafeUsage) ReadUsage(context.Context) ([]byte, error) { return safeUsageFixture, nil }
func TestSafeUsageDispatchParsesOfficialEnvelope(t *testing.T) {
	old := newSafeAgyUsageProvider
	defer func() { newSafeAgyUsageProvider = old }()
	newSafeAgyUsageProvider = func(pc *config.ProviderConfig) (factory.AgyProvider, error) {
		if pc.Safe == nil || !*pc.Safe {
			t.Fatal("safe flag missing")
		}
		return fakeSafeUsage{}, nil
	}
	yes := true
	cfg := &config.Config{Providers: map[string]config.ProviderConfig{"safe-work": {Type: config.ProviderTypeAgyBin, Safe: &yes}}}
	called := false
	err := withAgyBinUsageWithConfig(context.Background(), cfg, "safe-work", func(raw json.RawMessage, report agyBinUsageReport, source string) error {
		called = true
		if len(report.Groups) != 2 || source != "Live from agy (safe)" || !strings.Contains(string(raw), "gemini-weekly") {
			t.Fatal("wrong official envelope")
		}
		return nil
	})
	if err != nil || !called {
		t.Fatalf("%v", err)
	}
	newSafeAgyUsageProvider = func(*config.ProviderConfig) (factory.AgyProvider, error) { return incompatibleUsage{}, nil }
	if err := withSafeAgyUsage(context.Background(), &config.ProviderConfig{}, nil); err == nil || !strings.Contains(err.Error(), "does not support usage") {
		t.Fatalf("unchecked provider assertion: %v", err)
	}
}

type incompatibleUsage struct{}

func (incompatibleUsage) Name() string                                              { return "fake" }
func (incompatibleUsage) Credential() string                                        { return "fake" }
func (incompatibleUsage) Capabilities() core.Capabilities                           { return core.Capabilities{} }
func (incompatibleUsage) Stream(context.Context, core.Request) (core.Stream, error) { return nil, nil }
func (incompatibleUsage) ListModels(context.Context) ([]core.ModelInfo, error)      { return nil, nil }
func (incompatibleUsage) ResolveModelShorthand(context.Context, string) (string, error) {
	return "", nil
}
func TestUsageLoadErrorPreservesLegacyPrefixAndSafeRefusal(t *testing.T) {
	old := loadProviderUsageConfig
	defer func() { loadProviderUsageConfig = old }()
	underlying := errors.New("agy-bin safe mode refuses shared-login proxy; configure safe: false")
	loadProviderUsageConfig = func() (*config.Config, error) { return nil, underlying }
	err := withAgyBinUsage(context.Background(), nil)
	if !errors.Is(err, underlying) || !strings.Contains(err.Error(), "could not load Antigravity proxy usage configuration") || !strings.Contains(err.Error(), "safe: false") {
		t.Fatalf("%v", err)
	}
}

func TestLiveReportAgyBinNilConfig(t *testing.T) {
	old := newSafeAgyUsageProvider
	t.Cleanup(func() { newSafeAgyUsageProvider = old })
	newSafeAgyUsageProvider = func(pc *config.ProviderConfig) (factory.AgyProvider, error) {
		if !pc.AgySafeEnabled() {
			t.Fatalf("nil-config usage did not default to safe mode: %+v", pc)
		}
		return fakeSafeUsage{}, nil
	}
	report, err := LiveReportWithConfig(context.Background(), nil, "agy-bin")
	if err != nil || report == nil || len(report.Limits) != 2 || report.Source != "Live from agy (safe)" {
		t.Fatalf("nil-config usage: %+v, %v", report, err)
	}
	// Proxy-bound config with unset safe defaults to legacy (fails closed on unregistered binding).
	proxyDefault := &config.Config{Providers: map[string]config.ProviderConfig{
		"agy-bin": {ProxyBinding: "https://unregistered.example.test/agy"},
	}}
	if _, err := LiveReportWithConfig(context.Background(), proxyDefault, "agy-bin"); err == nil || !strings.Contains(err.Error(), "no direct fallback") {
		t.Fatalf("proxy-bound default usage error = %v", err)
	}
	// Explicit safe: true always wins over proxy binding and refuses it.
	newSafeAgyUsageProvider = factory.NewAgyProvider
	yes := true
	proxySafe := &config.Config{Providers: map[string]config.ProviderConfig{
		"agy-bin": {Safe: &yes, ProxyBinding: "https://unregistered.example.test/agy"},
	}}
	if _, err := LiveReportWithConfig(context.Background(), proxySafe, "agy-bin"); err == nil || !strings.Contains(err.Error(), "safe: false") {
		t.Fatalf("explicit safe: true proxy refusal error = %v", err)
	}
}
