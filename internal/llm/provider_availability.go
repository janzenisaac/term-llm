package llm

import (
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/term-llm/term-llm/internal/config"
	"github.com/term-llm/term-llm/internal/credentials"
	"github.com/term-llm/term-llm/internal/llm/providers/clibin"
	"github.com/term-llm/term-llm/internal/providerspec"
)

// Provider availability answers one question for every provider picker (web
// UI, `term-llm providers`, chat /model): is this provider configured? The
// policy, including provider_discovery, lives in config.ProviderConfiguredVia;
// this file supplies the local login probes it may consult.

// ProviderHasLocalCredentials reports whether a built-in provider has local
// login state: term-llm OAuth credentials on disk or a signed-in companion
// CLI. For agy-bin (safe by default), availability checks only that `agy` is
// on PATH; legacy credential probing runs only when safe: false or a proxy
// binding is configured via ProviderHasLocalCredentialsForConfig.
func ProviderHasLocalCredentials(name string) bool {
	if config.InferProviderType(name, "") == config.ProviderTypeAgyBin {
		_, err := availabilityLookPath("agy")
		return err == nil
	}
	return providerHasLocalCredentialsLegacy(name)
}

func providerHasLocalCredentialsLegacy(name string) bool {
	spec, ok := providerspec.Lookup(name)
	if !ok {
		return false
	}
	probe := availabilityProbes[spec.Availability]
	return probe != nil && probe()
}

// availabilityProbes is the single place each providerspec.Availability kind
// is turned into a local login check.
var availabilityProbes = map[providerspec.Availability]func() bool{
	// Claude Code keeps its login in the macOS keychain or its own config;
	// an installed CLI is the cheap, reliable signal.
	providerspec.AvailabilityClaude: func() bool {
		_, err := exec.LookPath("claude")
		return err == nil
	},
	providerspec.AvailabilityChatGPT: credentials.ChatGPTCredentialsExist,
	providerspec.AvailabilityGrok:    credentials.GrokCredentialsExist,
	providerspec.AvailabilityCopilot: credentials.CopilotCredentialsExist,
	providerspec.AvailabilityGrokBin: func() bool {
		path := clibin.GrokBinAuthPath(os.Getenv("GROK_AUTH_PATH"))
		_, err := os.Stat(path)
		return path != "" && err == nil
	},
	providerspec.AvailabilityCursorBin: clibin.CursorBinHasCredentials,
	providerspec.AvailabilityAgyBin:    clibin.AgyBinHasCredentials,
	// Vibe keeps its sign-in in its own home or the OS keyring; term-llm does
	// not inspect it, so an installed vibe-acp is the signal.
	providerspec.AvailabilityVibeBin: func() bool {
		_, err := exec.LookPath("vibe-acp")
		return err == nil
	},
}

// ProviderSelectable reports whether name may be offered for selection (for
// example in --provider completion) without running local login probes:
// any non-disabled provider under auto, otherwise only enabled ones. Missing
// or gated proxy routes are never suggested.
func ProviderSelectable(cfg *config.Config, name string) bool {
	return !cfg.ProviderDisabled(name) && !cfg.ProviderProxyUnavailable(name) && cfg.ProviderNotEnabledError(name) == nil
}

// ProviderCredentialCacheTTL bounds how long a sign-in or sign-out of a
// built-in provider takes to show up in provider pickers.
const ProviderCredentialCacheTTL = 30 * time.Second

// ProviderCredentialCache memoizes ProviderHasLocalCredentials for every
// built-in provider so pickers do not run the probes on every request. The
// zero value is ready to use.
type ProviderCredentialCache struct {
	// Detect overrides the probe (tests); nil uses ProviderHasLocalCredentials.
	Detect func(string) bool
	// Now overrides the clock (tests); nil uses time.Now.
	Now func() time.Time
	// Config scopes availability; safe agy profiles only probe the binary.
	Config *config.Config

	mu     sync.Mutex
	at     time.Time
	values map[string]bool
}

func (c *ProviderCredentialCache) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

// Has lazily probes only the requested provider, so discovering another provider
// never inspects Antigravity credentials as a side effect.
func (c *ProviderCredentialCache) Has(name string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hasLocked(c.Config, name)
}

func (c *ProviderCredentialCache) hasLocked(cfg *config.Config, name string) bool {
	if SuppressLegacyAgyDiscovery(cfg, name) {
		return false
	}
	safeAgy := SafeAgyConfigured(cfg, name)
	if safeAgy && c.Detect == nil {
		_, err := availabilityLookPath("agy")
		return err == nil
	}
	if c.values == nil || c.now().Sub(c.at) >= ProviderCredentialCacheTTL {
		c.values = make(map[string]bool)
		c.at = c.now()
	}
	cacheKey := name
	if safeAgy {
		cacheKey = "safe:" + name
	}
	if value, ok := c.values[cacheKey]; ok {
		return value
	}
	detect := c.Detect
	if detect == nil {
		detect = providerHasLocalCredentialsLegacy
	}
	value := detect(name)
	c.values[cacheKey] = value
	return value
}

// Warm refreshes the cache in the background so the first picker does not pay
// for the probes, without delaying startup. It does nothing unless cfg uses
// provider_discovery: auto, the only mode that consults local logins.
func (c *ProviderCredentialCache) Warm(cfg *config.Config) {
	c.mu.Lock()
	c.Config = cfg
	c.mu.Unlock()
	if cfg.ProviderDiscoveryMode() != config.ProviderDiscoveryAuto {
		return
	}
	go func() {
		for _, name := range config.GetBuiltInProviderNames() {
			if cfg.ProviderDisabled(name) || SuppressLegacyAgyDiscovery(cfg, name) {
				continue
			}
			c.HasForConfig(cfg, name)
		}
	}()
}

// DefaultProviderCredentials is the process-wide cache used by pickers that
// do not own one.
var DefaultProviderCredentials ProviderCredentialCache

// Safe profiles are available when the official CLI is on PATH; no credential
// probe is needed (configured profiles are already admitted by config discovery).
func hasSafeAgyProvider(cfg *config.Config) bool {
	if cfg == nil {
		return false
	}
	for name, pc := range cfg.Providers {
		if cfg.ProviderDisabled(name) {
			continue
		}
		if config.InferProviderType(name, pc.Type) == config.ProviderTypeAgyBin && pc.AgySafeEnabled() {
			return true
		}
	}
	return false
}

var availabilityLookPath = exec.LookPath

// SafeAgyConfigured reports whether name resolves to agy-bin safe mode under
// cfg (defaulting to true except for proxy-bound configs or explicit safe: false).
func SafeAgyConfigured(cfg *config.Config, name string) bool {
	var pc *config.ProviderConfig
	if cfg != nil {
		pc = cfg.GetProviderConfig(name)
	}
	if pc == nil {
		return config.InferProviderType(name, "") == config.ProviderTypeAgyBin
	}
	return config.InferProviderType(name, pc.Type) == config.ProviderTypeAgyBin && pc.AgySafeEnabled()
}
func ProviderHasLocalCredentialsForConfig(cfg *config.Config, name string) bool {
	if SuppressLegacyAgyDiscovery(cfg, name) {
		return false
	}
	if SafeAgyConfigured(cfg, name) {
		_, err := availabilityLookPath("agy")
		return err == nil
	}
	return providerHasLocalCredentialsLegacy(name)
}
func (c *ProviderCredentialCache) HasForConfig(cfg *config.Config, name string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hasLocked(cfg, name)
}

// SuppressLegacyAgyDiscovery reports whether a safe profile prevents implicit
// discovery of an unconfigured or disabled legacy agy-bin. An enabled, explicit
// agy-bin entry retains its own policy.
func SuppressLegacyAgyDiscovery(cfg *config.Config, name string) bool {
	return name == "agy-bin" && cfg != nil && (cfg.GetProviderConfig(name) == nil || cfg.ProviderDisabled(name)) && hasSafeAgyProvider(cfg)
}

// LocalCredentialsCheck binds picker credential checks to their current config,
// while preserving an optional injected probe for offline callers and tests.
func LocalCredentialsCheck(cfg *config.Config, override func(string) bool) func(string) bool {
	if override != nil {
		return override
	}
	return func(name string) bool { return DefaultProviderCredentials.HasForConfig(cfg, name) }
}
