package config

import (
	"fmt"
	"strings"

	"github.com/term-llm/term-llm/internal/providerspec"
)

// ValidateProviderCompatibility rejects ambiguous legacy fields that a native
// provider would otherwise ignore silently.
func ValidateProviderCompatibility(name string, cfg *ProviderConfig) error {
	if cfg == nil {
		return nil
	}
	if cfg.Safe != nil && InferProviderType(name, cfg.Type) != ProviderTypeAgyBin {
		return fmt.Errorf("provider %q: safe is only supported for agy-bin", name)
	}
	if err := validateSafeProxy(cfg); err != nil {
		return err
	}
	if InferProviderType(name, cfg.Type) == ProviderTypeGrok && (strings.TrimSpace(cfg.APIKey) != "" || strings.TrimSpace(cfg.ResolvedAPIKey) != "" || strings.TrimSpace(cfg.URL) != "" || (strings.TrimSpace(cfg.BaseURL) != "" && cfg.Type != ProviderTypeGrok)) {
		return fmt.Errorf("provider %q now selects Grok subscription OAuth and cannot use api_key/url or a legacy implicit base_url; set explicit type: grok to override the subscription API; set explicit type: xai for the public xAI API or type: openai_compatible for a custom endpoint", name)
	}
	if len(cfg.Headers) > 0 {
		spec, ok := providerspec.ByType(InferProviderType(name, cfg.Type))
		if !ok || spec.HeaderPolicy != providerspec.HeaderPolicyHTTP {
			return fmt.Errorf("provider %q: headers is only supported for providers with a term-llm HTTP transport", name)
		}
	}
	return nil
}

// AgySafeEnabled reports whether an agy-bin provider config uses safe ACP mode.
// Explicit safe: true always wins; explicit safe: false always selects legacy.
// When unset (nil), safe mode is the default except for proxy-bound configs.
func (cfg *ProviderConfig) AgySafeEnabled() bool {
	if cfg == nil {
		return true
	}
	if cfg.Safe != nil {
		return *cfg.Safe
	}
	return !cfg.hasAgyProxy()
}

func (cfg *ProviderConfig) hasAgyProxy() bool {
	if cfg == nil {
		return false
	}
	if strings.TrimSpace(cfg.ProxyBinding) != "" || cfg.Proxy != nil {
		return true
	}
	for k, v := range cfg.Env {
		if strings.EqualFold(k, "TERM_LLM_AGY_PROXY_ROOT") && strings.TrimSpace(v) != "" {
			return true
		}
	}
	return false
}

func validateSafeProxy(cfg *ProviderConfig) error {
	if cfg != nil && cfg.Safe != nil && *cfg.Safe && (strings.TrimSpace(cfg.ProxyBinding) != "" || cfg.Proxy != nil) {
		return fmt.Errorf("agy-bin safe mode refuses shared-login proxy bindings; remove the binding or configure safe: false")
	}
	return nil
}
