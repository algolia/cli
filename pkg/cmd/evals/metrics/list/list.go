package list

import (
	"github.com/algolia/cli/pkg/cmd/evals/internal/evalsapi"
	"github.com/algolia/cli/pkg/cmdutil"
	"github.com/spf13/cobra"
)

// NewListCmd returns the experimental metric catalog command.
func NewListCmd(f *cmdutil.Factory) *cobra.Command {
	printFlags := cmdutil.NewPrintFlags().WithDefaultOutput("json")
	cmd := &cobra.Command{
		Use: "list", Short: "List evaluation metrics (experimental)",
		Long: "List evaluation metrics using an experimental API. Availability, schema and stability are not guaranteed. Requires an explicit Agent Studio --base-url.",
		Args: cobra.NoArgs, Annotations: map[string]string{"acls": "settings", "requires-base-url": "true"},
		RunE: func(_ *cobra.Command, _ []string) error {
			printer, err := printFlags.ToPrinter()
			if err != nil {
				return err
			}
			f.IOStreams.StartProgressIndicatorWithLabel("Fetching evaluation metrics")
			result, err := evalsapi.Get(f, "1/evals/metrics", nil)
			f.IOStreams.StopProgressIndicator()
			if err != nil {
				return err
			}
			return printer.Print(f.IOStreams, result)
		},
	}
	printFlags.AddFlags(cmd)
	return cmd
}
