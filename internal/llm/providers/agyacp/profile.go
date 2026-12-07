package agyacp

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/term-llm/term-llm/internal/appdata"
)

const agentDefinition = `---
name: term-llm
description: term-llm user interface and tools
mainAgent: true
subagent: false
tools: []
excludeDefaultComponents: false
inheritCustomizations: false
---
`

// Root resolves the durable, single-user safe-mode store. No credentials are
// inspected here or anywhere else in this package.
func Root() (string, error) {
	root, err := appdata.GetStateDir()
	if err != nil {
		return "", err
	}
	return filepath.Abs(filepath.Join(root, "agy-safe"))
}

// ValidateEnvironment rejects interception before starting any companion CLI.
func ValidateEnvironment(extra map[string]string) error {
	for _, key := range RefusedRouteEnvironmentNames() {
		if strings.TrimSpace(os.Getenv(key)) != "" || hasEnvFold(extra, key) {
			return fmt.Errorf("agy-bin safe mode refuses %s; remove it or explicitly configure safe: false", key)
		}
	}
	return nil
}

func inferenceEnv(extra map[string]string) ([]string, error) {
	if err := ValidateEnvironment(extra); err != nil {
		return nil, err
	}
	values := map[string]string{}
	for _, entry := range os.Environ() {
		k, v, ok := strings.Cut(entry, "=")
		if ok {
			values[k] = v
		}
	}
	for k, v := range extra {
		key := strings.ToUpper(k)
		if refusedProviderEnv(key) {
			return nil, fmt.Errorf("agy-bin safe mode refuses environment override %s; use safe: false for legacy environment routing", k)
		}
		// Environment is not another route to agy's configuration or login store.
		if key == "SSH_CLIENT" || strings.HasPrefix(key, "XDG_") || strings.HasPrefix(key, "GEMINI_") || strings.HasPrefix(key, "AGY_") {
			return nil, fmt.Errorf("agy-bin safe mode refuses environment override %s; use safe: false for legacy environment routing", k)
		}
		values[k] = v
	}
	delete(values, "SSH_CLIENT")
	// Git environment selectors must not redirect agy's repository boundary away
	// from neutral. This does not alter ambient HTTP/TLS network settings.
	for key := range values {
		if strings.HasPrefix(strings.ToUpper(key), "GIT_") {
			delete(values, key)
		}
	}
	// Do not overwrite HOME: keychain/keyring authentication belongs to agy.
	env := make([]string, 0, len(values))
	for k, v := range values {
		env = append(env, k+"="+v)
	}
	sort.Strings(env)
	return env, nil
}

func privateDir(path string) error {
	if err := os.MkdirAll(path, 0700); err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("safe-mode directory must be a real directory: %s", path)
	}
	return os.Chmod(path, 0700)
}

func prepareRoot(root string) error {
	for _, path := range []string{root, filepath.Join(root, "home"), filepath.Join(root, "home", ".gemini"), filepath.Join(root, "home", ".gemini", "antigravity-cli"), filepath.Join(root, "sessions"), filepath.Join(root, "neutral")} {
		if err := privateDir(path); err != nil {
			return fmt.Errorf("prepare safe-mode directory: %w", err)
		}
	}
	return prepareNeutral(filepath.Join(root, "neutral"))
}

func writeConfig(dir, url, token string) error {
	if err := privateDir(dir); err != nil {
		return err
	}
	if err := privateDir(filepath.Join(dir, "config")); err != nil {
		return err
	}
	agents := filepath.Join(dir, "config", "agents")
	if err := privateDir(agents); err != nil {
		return err
	}
	if err := writePrivate(filepath.Join(agents, "term-llm.md"), []byte(agentDefinition)); err != nil {
		return err
	}
	servers := map[string]any{}
	if url != "" {
		servers["term-llm"] = map[string]any{"serverUrl": url, "headers": map[string]string{"Authorization": "Bearer " + token}, "timeoutSeconds": 86400}
	}
	data, err := json.Marshal(map[string]any{"mcpServers": servers})
	if err != nil {
		return err
	}
	return writePrivate(filepath.Join(dir, "config", "mcp_config.json"), data)
}

// LoginCommand leaves authentication entirely to agy on the caller's terminal.
func LoginCommand(ctx context.Context) (*exec.Cmd, error) {
	if err := ValidateEnvironment(nil); err != nil {
		return nil, err
	}
	root, err := Root()
	if err != nil {
		return nil, err
	}
	if err := prepareRoot(root); err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, "agy", "acp", "--login", "--gemini-dir", filepath.Join(root, "home", ".gemini"))
	cmd.Dir = filepath.Join(root, "neutral")
	cmd.Env, err = inferenceEnv(nil)
	return cmd, err
}

// ReadUsage invokes agy's supported command, never a quota API or a model turn.
func (p *Provider) ReadUsage(ctx context.Context) ([]byte, error) {
	cmd, err := p.auxiliaryCommand(ctx, "usage", "--json")
	if err != nil {
		return nil, err
	}
	p.useAccountHome(cmd)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("agy usage: %w", err)
	}
	return out, nil
}

// The catalog and quota subcommands have no --gemini-dir switch. On file-token
// platforms their home directory must select the same agy-owned login as inference.
func (p *Provider) useAccountHome(cmd *exec.Cmd) {
	if runtime.GOOS != "darwin" {
		cmd.Env = replaceHomeEnv(cmd.Env, filepath.Join(p.root, "home"), runtime.GOOS)
	}
}

func replaceHomeEnv(env []string, home, goos string) []string {
	if goos == "windows" {
		return append(stripEnv(env, goos, "HOME", "USERPROFILE", "HOMEDRIVE", "HOMEPATH"), "HOME="+home, "USERPROFILE="+home)
	}
	return append(stripEnv(env, goos, "HOME"), "HOME="+home)
}

func stripEnv(env []string, goos string, keys ...string) []string {
	result := make([]string, 0, len(env))
entries:
	for _, entry := range env {
		name, _, ok := strings.Cut(entry, "=")
		if ok {
			for _, key := range keys {
				if name == key || (goos == "windows" && strings.EqualFold(name, key)) {
					continue entries
				}
			}
		}
		result = append(result, entry)
	}
	return result
}

func (p *Provider) auxiliaryCommand(ctx context.Context, args ...string) (*exec.Cmd, error) {
	env, err := inferenceEnv(p.env)
	if err != nil {
		return nil, err
	}
	if err := prepareRoot(p.root); err != nil {
		return nil, err
	}
	cmd := p.auxiliary(ctx, "agy", args...)
	cmd.Env = env
	cmd.Dir = filepath.Join(p.root, "neutral")
	return cmd, nil
}

func refusedProviderEnv(key string) bool {
	if strings.HasPrefix(key, "ANTIGRAVITY_") || strings.HasPrefix(key, "GIT_") {
		return true
	}
	switch key {
	case "HOME", "USERPROFILE", "HOMEDRIVE", "HOMEPATH",
		"HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "NO_PROXY", "SSL_CERT_FILE", "SSL_CERT_DIR", "NODE_EXTRA_CA_CERTS", "NODE_TLS_REJECT_UNAUTHORIZED", "NODE_OPTIONS":
		return true
	}
	return false
}

// RefusedRouteEnvironmentNames exposes the boundary names for cross-package
// compatibility guards without importing legacy proxy/wire packages here.
func RefusedRouteEnvironmentNames() []string {
	return []string{"TERM_LLM_AGY_PROXY_ROOT", "TERM_LLM_CLI_WIRE_TRACE"}
}
func hasEnvFold(env map[string]string, key string) bool {
	for k, v := range env {
		if strings.EqualFold(k, key) && strings.TrimSpace(v) != "" {
			return true
		}
	}
	return false
}
