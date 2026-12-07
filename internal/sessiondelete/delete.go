// Package sessiondelete coordinates session deletion with best-effort cleanup
// of provider-owned native conversations, shared by CLI and terminal surfaces.
package sessiondelete

import (
	"context"

	"github.com/term-llm/term-llm/internal/llm/providers/agyacp"
	"github.com/term-llm/term-llm/internal/runtimeoutput"
)

type Store interface {
	Delete(context.Context, string) error
}

var cleanupNative = agyacp.DeleteSession

// Delete never prevents deleting term-llm history just because a companion CLI
// is missing, its conversation is already gone, or native cleanup is unavailable.
func Delete(ctx context.Context, store Store, id string) error {
	if err := cleanupNative(ctx, id); err != nil {
		runtimeoutput.Warn("could not clean native conversation while deleting session", "error", err)
	}
	return store.Delete(ctx, id)
}
