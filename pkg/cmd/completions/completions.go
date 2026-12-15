package completions

import (
	"github.com/spf13/cobra"

	"github.com/algolia/cli/pkg/cmd/completions/create"
	"github.com/algolia/cli/pkg/cmdutil"
)

// NewCompletionsCmd returns the Agent Studio completions command group.
func NewCompletionsCmd(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{Use: "completions", Short: "Create Agent Studio completions"}
	cmd.AddCommand(create.NewCreateCmd(f))
	return cmd
}
