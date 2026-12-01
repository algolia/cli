package datasets

import (
	"fmt"
	"math"

	"github.com/algolia/cli/pkg/cmd/evals/internal/evalsapi"
	"github.com/algolia/cli/pkg/cmdutil"
	"github.com/algolia/cli/pkg/validators"
	"github.com/google/uuid"
	"github.com/spf13/cobra"
)

// NewDatasetsCmd creates experimental read-only dataset commands.
func NewDatasetsCmd(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{Use: "datasets", Short: "Read experimental Agent Studio evaluation datasets"}
	cmd.AddCommand(newListCmd(f), newGetCmd(f), newListCasesCmd(f))
	return cmd
}

type pageOptions struct{ limit, offset int }

func (o *pageOptions) flags(cmd *cobra.Command) {
	cmd.Flags().IntVar(&o.limit, "limit", 50, "Page size (1–200; default 50)")
	cmd.Flags().IntVar(&o.offset, "offset", 0, "Starting offset (default 0)")
}

func (o *pageOptions) parameters(cmd *cobra.Command) (map[string]any, error) {
	if o.limit < 1 || o.limit > 200 {
		return nil, cmdutil.FlagErrorf("--limit must be between 1 and 200")
	}
	if o.offset < 0 {
		return nil, cmdutil.FlagErrorf("--offset must be non-negative")
	}
	params := map[string]any{}
	if cmd.Flags().Changed("limit") {
		params["limit"] = o.limit
	}
	if cmd.Flags().Changed("offset") {
		params["offset"] = o.offset
	}
	return params, nil
}

func read(f *cmdutil.Factory, flags *cmdutil.PrintFlags, path string, params map[string]any) error {
	printer, err := flags.ToPrinter()
	if err != nil {
		return err
	}
	res, err := evalsapi.Get(f, path, params)
	if err != nil {
		return err
	}
	return printer.Print(f.IOStreams, res)
}

func datasetPath(raw string) (string, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return "", cmdutil.FlagErrorf("dataset ID must be a UUID")
	}
	return "1/evals/datasets/" + id.String(), nil
}

func newListCmd(f *cmdutil.Factory) *cobra.Command {
	var page pageOptions
	printFlags := cmdutil.NewPrintFlags().WithDefaultOutput("json")
	cmd := &cobra.Command{Use: "list", Short: "List evaluation datasets (experimental)", Args: validators.ExactArgsWithMsg(0, "evals datasets list takes no arguments."), Annotations: map[string]string{"acls": "settings"}, RunE: func(cmd *cobra.Command, _ []string) error {
		params, err := page.parameters(cmd)
		if err != nil {
			return err
		}
		return read(f, printFlags, "1/evals/datasets", params)
	}}
	page.flags(cmd)
	printFlags.AddFlags(cmd)
	return cmd
}

func newGetCmd(f *cmdutil.Factory) *cobra.Command {
	printFlags := cmdutil.NewPrintFlags().WithDefaultOutput("json")
	cmd := &cobra.Command{Use: "get <dataset-id>", Short: "Get an evaluation dataset (experimental)", Args: validators.ExactArgsWithMsg(1, "evals datasets get requires a <dataset-id>."), Annotations: map[string]string{"acls": "settings"}, RunE: func(_ *cobra.Command, args []string) error {
		path, err := datasetPath(args[0])
		if err != nil {
			return err
		}
		return read(f, printFlags, path, nil)
	}}
	printFlags.AddFlags(cmd)
	return cmd
}

func newListCasesCmd(f *cmdutil.Factory) *cobra.Command {
	var page pageOptions
	var status, metric, difficulty string
	var minQuality float64
	var hasFlags bool
	printFlags := cmdutil.NewPrintFlags().WithDefaultOutput("json")
	cmd := &cobra.Command{Use: "list-cases <dataset-id>", Short: "List evaluation dataset cases (experimental)", Args: validators.ExactArgsWithMsg(1, "evals datasets list-cases requires a <dataset-id>."), Annotations: map[string]string{"acls": "editSettings"}, RunE: func(cmd *cobra.Command, args []string) error {
		path, err := datasetPath(args[0])
		if err != nil {
			return err
		}
		params, err := page.parameters(cmd)
		if err != nil {
			return err
		}
		if cmd.Flags().Changed("status") {
			params["status"] = status
		}
		if cmd.Flags().Changed("metric-slug") {
			params["metricSlug"] = metric
		}
		if cmd.Flags().Changed("difficulty") {
			params["difficulty"] = difficulty
		}
		if cmd.Flags().Changed("min-quality") {
			if math.IsNaN(minQuality) || math.IsInf(minQuality, 0) {
				return cmdutil.FlagErrorf("--min-quality must be finite")
			}
			params["minQuality"] = minQuality
		}
		if cmd.Flags().Changed("has-flags") {
			params["hasFlags"] = hasFlags
		}
		return read(f, printFlags, fmt.Sprintf("%s/cases", path), params)
	}}
	page.flags(cmd)
	cmd.Flags().StringVar(&status, "status", "", "Filter case status")
	cmd.Flags().StringVar(&metric, "metric-slug", "", "Filter metric slug")
	cmd.Flags().StringVar(&difficulty, "difficulty", "", "Filter difficulty")
	cmd.Flags().Float64Var(&minQuality, "min-quality", 0, "Minimum quality score")
	cmd.Flags().BoolVar(&hasFlags, "has-flags", false, "Filter whether quality flags are present")
	printFlags.AddFlags(cmd)
	return cmd
}
