package importrules

import (
	"bufio"
	"encoding/json"
	"fmt"

	"github.com/MakeNowJust/heredoc"
	"github.com/algolia/algoliasearch-client-go/v4/algolia/search"
	"github.com/spf13/cobra"

	"github.com/algolia/cli/pkg/cmdutil"
	"github.com/algolia/cli/pkg/config"
	"github.com/algolia/cli/pkg/iostreams"
	"github.com/algolia/cli/pkg/prompt"
	"github.com/algolia/cli/pkg/validators"
)

type ImportOptions struct {
	Config config.IConfig
	IO     *iostreams.IOStreams

	SearchClient func() (*search.APIClient, error)

	Index              string
	ForwardToReplicas  bool
	ClearExistingRules bool
	Wait               bool
	Scanner            *bufio.Scanner
	File               string
	DryRun             bool
	PrintFlags         *cmdutil.PrintFlags

	DoConfirm bool
}

// NewImportCmd creates and returns an import command for index rules
func NewImportCmd(f *cmdutil.Factory, runF func(*ImportOptions) error) *cobra.Command {
	opts := &ImportOptions{
		IO:           f.IOStreams,
		Config:       f.Config,
		SearchClient: f.SearchClient,
		PrintFlags:   cmdutil.NewPrintFlags(),
	}

	var confirm bool

	cmd := &cobra.Command{
		Use:               "import <index> -F <file>",
		Args:              validators.ExactArgs(1),
		ValidArgsFunction: cmdutil.IndexNames(opts.SearchClient),
		Annotations: map[string]string{
			"acls": "editSettings",
		},
		Short: "Import Rules into an index.",
		Long: heredoc.Doc(`
			Import Rules into an index.
			File imports must contain one JSON rule per line (newline delimited JSON objects - ndjson format: https://ndjson.org/).
		`),
		Example: heredoc.Doc(`
			# Import rules from the "rules.ndjson" file to the "MOVIES" index
			$ algolia rules import MOVIES -F rules.ndjson

			# Import rules from the standard input to the "MOVIES" index
			$ cat rules.ndjson | algolia rules import MOVIES -F -

			# Browse the rules in the "SERIES" index and import them to the "MOVIES" index
			$ algolia rules browse SERIES | algolia rules import MOVIES -F -

			# Import rules from the "rules.ndjson" file to the "MOVIES" index and don't forward them to the index replicas
			$ algolia rules import MOVIES -F rules.ndjson -f=false
		`),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.Index = args[0]

			if !confirm && opts.ClearExistingRules && !opts.DryRun {
				if !opts.IO.CanPrompt() {
					return cmdutil.FlagErrorf(
						"--confirm required when non-interactive shell is detected",
					)
				}
				opts.DoConfirm = true
			}

			scanner, err := cmdutil.ScanFile(opts.File, opts.IO.In)
			if err != nil {
				return err
			}
			opts.Scanner = scanner

			if runF != nil {
				return runF(opts)
			}

			return runImportCmd(opts)
		},
	}

	cmd.Flags().BoolVarP(&confirm, "confirm", "y", false, "Skip the confirmation prompt.")

	cmd.Flags().
		StringVarP(&opts.File, "file", "F", "", "Import rules from a `file` (use \"-\" to read from standard input)")
	_ = cmd.MarkFlagRequired("file")

	cmd.Flags().
		BoolVarP(&opts.ForwardToReplicas, "forward-to-replicas", "f", true, "Whether to add the rules to replica indices")
	cmd.Flags().
		BoolVarP(&opts.ClearExistingRules, "clear-existing-rules", "c", false, "Delete existing rules before importing new ones")
	cmd.Flags().BoolVarP(&opts.Wait, "wait", "w", false, "wait for the operation to complete")
	cmd.Flags().BoolVar(&opts.DryRun, "dry-run", false, "Validate and preview the import request without sending it")

	opts.PrintFlags.AddFlags(cmd)

	return cmd
}

func runImportCmd(opts *ImportOptions) error {
	if opts.DoConfirm && !opts.DryRun {
		var confirmed bool
		err := prompt.Confirm(
			fmt.Sprintf(
				"Are you sure you want to replace all the existing rules on %q?",
				opts.Index,
			),
			&confirmed,
		)
		if err != nil {
			return fmt.Errorf("failed to prompt: %w", err)
		}
		if !confirmed {
			return nil
		}
	}

	// Move the following code to another module?
	var (
		batchSize  = 1000
		rules      = make([]search.Rule, 0, batchSize)
		count      = 0
		totalCount = 0
	)

	clearExistingRules := opts.ClearExistingRules
	opts.IO.StartProgressIndicatorWithLabel("Importing rules")
	for opts.Scanner.Scan() {
		line := opts.Scanner.Text()
		if line == "" {
			continue
		}

		var rule search.Rule
		if err := json.Unmarshal([]byte(line), &rule); err != nil {
			opts.IO.StopProgressIndicator()
			return fmt.Errorf("failed to parse JSON rule on line %d: %s", count, err)
		}

		rules = append(rules, rule)
		count++

		// If requested, only clear existing rules the first time
		if count == batchSize {
			totalCount += count
			if opts.DryRun {
				rules = make([]search.Rule, 0, batchSize)
				opts.IO.UpdateProgressIndicatorLabel(fmt.Sprintf("Validated %d rules", totalCount))
				count = 0
				clearExistingRules = false
				continue
			}
			client, err := opts.SearchClient()
			if err != nil {
				opts.IO.StopProgressIndicator()
				return err
			}
			res, err := client.SaveRules(
				client.NewApiSaveRulesRequest(opts.Index, rules).
					WithClearExistingRules(clearExistingRules).
					WithForwardToReplicas(opts.ForwardToReplicas),
			)
			if err != nil {
				opts.IO.StopProgressIndicator()
				return err
			}
			if opts.Wait {
				_, err := client.WaitForTask(opts.Index, res.TaskID)
				if err != nil {
					opts.IO.StopProgressIndicator()
					return err
				}
			}
			opts.IO.UpdateProgressIndicatorLabel(fmt.Sprintf("Imported %d rules", totalCount))

			rules = make([]search.Rule, 0, batchSize)
			count = 0
			clearExistingRules = false
		}
	}

	if err := opts.Scanner.Err(); err != nil {
		opts.IO.StopProgressIndicator()
		return err
	}

	if count > 0 {
		totalCount += count
		if opts.DryRun {
			goto finish
		}
		client, err := opts.SearchClient()
		if err != nil {
			opts.IO.StopProgressIndicator()
			return err
		}
		request := client.NewApiSaveRulesRequest(opts.Index, rules).
			WithForwardToReplicas(opts.ForwardToReplicas)
		if clearExistingRules {
			request = request.WithClearExistingRules(true)
		}
		res, err := client.SaveRules(request)
		if err != nil {
			opts.IO.StopProgressIndicator()
			return err
		}
		if opts.Wait {
			_, err := client.WaitForTask(opts.Index, res.TaskID)
			if err != nil {
				opts.IO.StopProgressIndicator()
				return err
			}
		}
	}
	// Clear rules if 0 rules are imported and the clear existing is set
	if totalCount == 0 && opts.ClearExistingRules && !opts.DryRun {
		client, err := opts.SearchClient()
		if err != nil {
			opts.IO.StopProgressIndicator()
			return err
		}
		res, err := client.ClearRules(
			client.NewApiClearRulesRequest(opts.Index).
				WithForwardToReplicas(opts.ForwardToReplicas),
		)
		if err != nil {
			opts.IO.StopProgressIndicator()
			return err
		}
		if opts.Wait {
			_, err := client.WaitForTask(opts.Index, res.TaskID)
			if err != nil {
				opts.IO.StopProgressIndicator()
				return err
			}
		}
	}

finish:
	opts.IO.StopProgressIndicator()

	summary := map[string]any{
		"action":             "import_rules",
		"index":              opts.Index,
		"ruleCount":          totalCount,
		"clearExistingRules": opts.ClearExistingRules,
		"forwardToReplicas":  opts.ForwardToReplicas,
		"wait":               opts.Wait,
		"dryRun":             opts.DryRun,
		"source":             opts.File,
	}
	if opts.DryRun {
		return cmdutil.PrintRunSummary(
			opts.IO,
			opts.PrintFlags,
			summary,
			fmt.Sprintf("Dry run: would import %d rules to %s", totalCount, opts.Index),
		)
	}

	cs := opts.IO.ColorScheme()
	if opts.PrintFlags.HasStructuredOutput() {
		return opts.PrintFlags.Print(opts.IO, summary)
	}
	if opts.IO.IsStdoutTTY() {
		fmt.Fprintf(
			opts.IO.Out,
			"%s Successfully imported %s rules to %s\n",
			cs.SuccessIcon(),
			cs.Bold(fmt.Sprint(totalCount)),
			opts.Index,
		)
	}

	return nil
}
