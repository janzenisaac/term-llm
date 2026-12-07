package cmd

import (
	"context"
	"strings"

	"github.com/term-llm/term-llm/internal/config"
	"github.com/term-llm/term-llm/internal/llm/factory"
)

func refreshModeAwareAgyCompletionCache(toComplete string, cfg *config.Config) {
	name, _, ok := strings.Cut(toComplete, ":")
	if !ok {
		return
	}
	pc := config.ProviderConfig{}
	if cfg != nil {
		pc = cfg.Providers[name]
	}
	if config.InferProviderType(name, pc.Type) != config.ProviderTypeAgyBin || len(pc.Models) > 0 {
		return
	}
	if !pc.AgySafeEnabled() {
		refreshCLIBinCompletionCache(toComplete, cfg, config.ProviderTypeAgyBin, agyBinCompletionRefreshTimeout, refreshAgyBinModelsForCompletion)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), agyBinCompletionRefreshTimeout)
	defer cancel()
	_ = factory.RefreshAgyModelsIfStale(ctx, pc)
}
