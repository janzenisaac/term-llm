package agylogin

import (
	"context"
	"fmt"
	"io"

	"github.com/term-llm/term-llm/internal/llm/providers/agyacp"
)

// Run attaches agy's own interactive authentication flow to the caller's terminal.
// term-llm never handles the resulting token or keychain entry.
func Run(ctx context.Context, in io.Reader, out, stderr io.Writer, purge bool) error {
	command, err := agyacp.LoginCommand(ctx)
	if err != nil {
		return err
	}
	if purge {
		if err := PurgeLegacyCopies(); err != nil {
			return err
		}
	}
	command.Stdin = in
	command.Stdout = out
	command.Stderr = stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("agy login: %w", err)
	}
	return nil
}
