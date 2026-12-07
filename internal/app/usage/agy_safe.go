package usage

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/term-llm/term-llm/internal/config"
	"github.com/term-llm/term-llm/internal/llm/factory"
)

func withSafeAgyUsage(ctx context.Context, pc *config.ProviderConfig, handle func(json.RawMessage, agyBinUsageReport, string) error) error {
	provider, err := newSafeAgyUsageProvider(pc)
	if err != nil {
		return err
	}
	p, ok := provider.(interface {
		ReadUsage(context.Context) ([]byte, error)
	})
	if !ok {
		return fmt.Errorf("safe agy provider %T does not support usage", provider)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	output, err := p.ReadUsage(ctx)
	if err != nil {
		return err
	}
	raw, report, err := parseAgyBinUsageOutput(output)
	if err != nil {
		return err
	}
	return handle(raw, report, "Live from agy (safe)")
}

var newSafeAgyUsageProvider = factory.NewAgyProvider
