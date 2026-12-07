package factory

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/term-llm/term-llm/internal/cache"
	"github.com/term-llm/term-llm/internal/config"
	"github.com/term-llm/term-llm/internal/llm/core"
	"github.com/term-llm/term-llm/internal/llm/providers/agyacp"
	"github.com/term-llm/term-llm/internal/llm/providers/clibin"
)

// AgyProvider is the common surface for inference and account-specific catalog
// lookup. All app construction routes use NewAgyProvider to select the mode.
type AgyProvider interface {
	core.Provider
	ListModels(context.Context) ([]core.ModelInfo, error)
	ResolveModelShorthand(context.Context, string) (string, error)
}

func NewAgyProvider(cfg *config.ProviderConfig) (AgyProvider, error) {
	if cfg == nil {
		cfg = &config.ProviderConfig{}
	}
	if err := clibin.ValidateAgyBinModel(cfg.Model); err != nil {
		return nil, err
	}
	if cfg.AgySafeEnabled() {
		if strings.TrimSpace(cfg.ProxyBinding) != "" || cfg.Proxy != nil {
			return nil, fmt.Errorf("agy-bin safe mode refuses shared-login proxy bindings; remove the binding or configure safe: false")
		}
		return agyacp.New(cfg.Model, cfg.Env)
	}
	return &legacyAgyStateAdapter{clibin.NewAgyBinProvider(cfg.Model, cfg.Env)}, nil
}

// State compatibility belongs at dispatch, not in the unchanged legacy provider.
// Embedding preserves every optional legacy provider interface.
type legacyAgyStateAdapter struct{ *clibin.AgyBinProvider }

func (p *legacyAgyStateAdapter) ImportProviderState(data []byte) error {
	var envelope struct {
		Format json.RawMessage `json:"format"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		return p.AgyBinProvider.ImportProviderState(data)
	}
	var foreign string
	if json.Unmarshal(envelope.Format, &foreign) == nil && foreign != "" {
		p.ResetConversation()
		return nil
	}
	return p.AgyBinProvider.ImportProviderState(data)
}

// RefreshAgyModelsIfStale uses the same mode-aware constructor as inference.
// Legacy callers keep their existing cache/proxy semantics.
func RefreshAgyModelsIfStale(ctx context.Context, cfg config.ProviderConfig) error {
	if !cfg.AgySafeEnabled() {
		return clibin.RefreshAgyBinModelsIfStale(ctx, cfg.Model, cfg.Env)
	}
	p, err := NewAgyProvider(&cfg)
	if err != nil {
		return err
	}
	cached, err := cache.ReadModelCache(agyacp.ModelCacheKey)
	if err == nil && cache.IsCacheValid(cached) && (len(cached.Models) > 0 || len(cached.ModelInfos) > 0) {
		return nil
	}
	_, err = p.ListModels(ctx)
	return err
}
