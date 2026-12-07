package factory

import (
	"strings"
	"testing"

	"github.com/term-llm/term-llm/internal/config"
	"github.com/term-llm/term-llm/internal/llm/core"
	"github.com/term-llm/term-llm/internal/llm/providers/agyacp"
)

func TestAgyModeDispatchAndForeignState(t *testing.T) {
	t.Setenv("TERM_LLM_AGY_PROXY_ROOT", "")
	t.Setenv("TERM_LLM_CLI_WIRE_TRACE", "")
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	yes, no := true, false
	for _, tc := range []struct {
		name    string
		cfg     *config.ProviderConfig
		wantACP bool
	}{
		{name: "nil config defaults safe", cfg: nil, wantACP: true},
		{name: "unset safe defaults safe", cfg: &config.ProviderConfig{}, wantACP: true},
		{name: "explicit true", cfg: &config.ProviderConfig{Safe: &yes}, wantACP: true},
		{name: "explicit false", cfg: &config.ProviderConfig{Safe: &no}, wantACP: false},
		{name: "proxy-bound defaults legacy", cfg: &config.ProviderConfig{ProxyBinding: "https://example.invalid/agy"}, wantACP: false},
		{name: "proxy-bound explicit false", cfg: &config.ProviderConfig{Safe: &no, ProxyBinding: "https://example.invalid/agy"}, wantACP: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := NewAgyProvider(tc.cfg)
			if err != nil {
				t.Fatal(err)
			}
			_, isACP := p.(*agyacp.Provider)
			if isACP != tc.wantACP {
				t.Fatalf("cfg=%+v provider=%T wantACP=%v", tc.cfg, p, tc.wantACP)
			}
			importer := p.(core.ProviderStateImporter)
			foreign := []byte(`{"format":"acp","sessionID":"foreign","sessionDir":"outside"}`)
			if isACP {
				foreign = []byte(`{"format":2,"agy_home":"legacy","conversation_id":"old"}`)
			}
			if err := importer.ImportProviderState(foreign); err != nil {
				t.Fatal(err)
			}
		})
	}
	// Explicit safe: true always wins over proxy binding and refuses it.
	_, err := NewAgyProvider(&config.ProviderConfig{Safe: &yes, ProxyBinding: "https://example.invalid/agy"})
	if err == nil || !strings.Contains(err.Error(), "safe: false") {
		t.Fatalf("%v", err)
	}
}
