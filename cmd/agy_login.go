package cmd

import (
	"github.com/spf13/cobra"
	"github.com/term-llm/term-llm/internal/app/agylogin"
)

func init() {
	cmd := &cobra.Command{
		Use: "agy-login", Short: "Sign in with agy's official safe-profile login flow", Args: cobra.NoArgs,
		Annotations: map[string]string{"isolated-startup": "true"},
		RunE: func(cmd *cobra.Command, _ []string) error {
			purge, _ := cmd.Flags().GetBool("purge-legacy-copies")
			return agylogin.Run(cmd.Context(), cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr(), purge)
		},
	}
	cmd.Flags().Bool("purge-legacy-copies", false, "Remove legacy cached token copies and keychain links before logging in (never touches the original login)")
	rootCmd.AddCommand(cmd)
}
