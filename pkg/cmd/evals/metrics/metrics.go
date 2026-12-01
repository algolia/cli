package metrics

import (
	"github.com/algolia/cli/pkg/cmd/evals/metrics/list"
	"github.com/algolia/cli/pkg/cmdutil"
	"github.com/spf13/cobra"
)

// NewMetricsCmd returns the experimental evaluation metrics command group.
func NewMetricsCmd(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{Use: "metrics", Short: "Manage evaluation metrics (experimental)"}
	cmd.AddCommand(list.NewListCmd(f))
	return cmd
}
