package evals

import (
	"github.com/algolia/cli/pkg/cmd/evals/datasets"
	"github.com/algolia/cli/pkg/cmd/evals/metrics"
	"github.com/algolia/cli/pkg/cmdutil"
	"github.com/spf13/cobra"
)

// NewEvalsCmd returns the experimental evaluations command group.
func NewEvalsCmd(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{Use: "evals", Short: "Experimental Agent Studio evaluations", Long: "Experimental evaluation API: availability, schema and stability are not guaranteed. An explicit Agent Studio --base-url is required."}
	cmd.AddCommand(metrics.NewMetricsCmd(f))
	cmd.AddCommand(datasets.NewDatasetsCmd(f))
	return cmd
}
