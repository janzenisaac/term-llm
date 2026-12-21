// Package sidebarbadge projects sidebar badges from conversation metadata.
package sidebarbadge

import (
	"context"
	"log"

	"github.com/term-llm/term-llm/internal/session"
)

func DotChats(ctx context.Context, source session.Store, ids []string) map[string]bool {
	if logging, ok := source.(*session.LoggingStore); ok {
		source = logging.Store
	}
	store, ok := source.(interface {
		SessionsWithDirectSkill(context.Context, []string, string) (map[string]bool, error)
	})
	if !ok || len(ids) == 0 {
		return nil
	}
	matches, err := store.SessionsWithDirectSkill(ctx, ids, "dot")
	if err != nil {
		log.Printf("[serve] Dot chat projection unavailable: %v", err)
	}
	return matches
}
