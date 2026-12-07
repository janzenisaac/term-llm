package cmd

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/term-llm/term-llm/internal/cache"
	"github.com/term-llm/term-llm/internal/config"
	"github.com/term-llm/term-llm/internal/llm"
	"github.com/term-llm/term-llm/internal/llm/providers/agyacp"
)

func TestSafeCompletionRefreshUsesSeparateOfficialCatalog(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("TERM_LLM_AGY_PROXY_ROOT", "")
	t.Setenv("TERM_LLM_CLI_WIRE_TRACE", "")
	dir := t.TempDir()
	log := filepath.Join(dir, "args")
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" > \"$TERM_LLM_SAFE_COMPLETION_LOG\"\n[ \"$1\" = models ] || exit 23\nprintf 'safe-catalog-high\\tSafe Catalog (High)\\n'\n"
	if err := os.WriteFile(filepath.Join(dir, "agy"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TERM_LLM_SAFE_COMPLETION_LOG", log)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	cfg := &config.Config{Providers: map[string]config.ProviderConfig{"safe-work": {Type: config.ProviderTypeAgyBin}}}
	old := refreshAgyBinModelsForCompletion
	refreshAgyBinModelsForCompletion = func(context.Context, string, map[string]string) error {
		t.Fatal("safe refresh entered legacy")
		return nil
	}
	defer func() { refreshAgyBinModelsForCompletion = old }()
	refreshModeAwareAgyCompletionCache("safe-work:", cfg)
	args, err := os.ReadFile(log)
	if err != nil || strings.TrimSpace(string(args)) != "models" {
		t.Fatalf("%s %v", args, err)
	}
	// Built-in agy-bin with nil config also defaults to safe refresh.
	if err := os.Remove(log); err != nil {
		t.Fatal(err)
	}
	_ = os.RemoveAll(os.Getenv("XDG_CACHE_HOME"))
	refreshModeAwareAgyCompletionCache("agy-bin:", nil)
	args, err = os.ReadFile(log)
	if err != nil || strings.TrimSpace(string(args)) != "models" {
		t.Fatalf("nil-config agy-bin safe refresh: %s %v", args, err)
	}
	if _, err := cache.ReadModelCache("agy-bin"); err == nil {
		t.Fatal("legacy cache contaminated")
	}
	if _, err := cache.ReadModelCache(agyacp.ModelCacheKey); err != nil {
		t.Fatal(err)
	}
	ids := llm.ModelIDsForConfiguredProvider(cfg, "safe-work")
	if len(ids) != 1 || ids[0] != "safe-catalog" {
		t.Fatalf("safe picker IDs=%v", ids)
	}
}
