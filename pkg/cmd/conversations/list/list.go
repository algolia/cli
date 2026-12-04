package list

import (
	"github.com/MakeNowJust/heredoc"
	agentStudio "github.com/algolia/algoliasearch-client-go/v4/algolia/agent-studio"
	"github.com/spf13/cobra"

	"github.com/algolia/cli/pkg/cmdutil"
	"github.com/algolia/cli/pkg/config"
	"github.com/algolia/cli/pkg/iostreams"
	"github.com/algolia/cli/pkg/validators"
)

// ListOptions holds the dependencies and flags for the list command.
type ListOptions struct {
	Config            config.IConfig
	IO                *iostreams.IOStreams
	AgentStudioClient func() (*agentStudio.APIClient, error)
	PrintFlags        *cmdutil.PrintFlags

	AgentID                string
	Page                   int32
	Limit                  int32
	StartDate              string
	EndDate                string
	IncludeFeedback        bool
	SetFeedback            bool
	IncludeImpactAnalytics bool
	SetImpactAnalytics     bool
	FeedbackVote           int32
	SetFeedbackVote        bool
	Clicked                bool
	SetClicked             bool
	Converted              bool
	SetConverted           bool
	HasAlgoliaSearch       bool
	SetHasAlgoliaSearch    bool
}

// NewListCmd returns the `conversations list` command.
func NewListCmd(f *cmdutil.Factory) *cobra.Command {
	opts := &ListOptions{
		IO:                f.IOStreams,
		Config:            f.Config,
		AgentStudioClient: f.AgentStudioClient,
		PrintFlags:        cmdutil.NewPrintFlags().WithDefaultOutput("json"),
	}

	cmd := &cobra.Command{
		Use:   "list <agent-id>",
		Short: "List Agent Studio conversations for an agent",
		Args: validators.ExactArgsWithMsg(
			1,
			"agentstudio conversations list requires a <agent-id> argument.",
		),
		Annotations: map[string]string{
			"acls": "logs",
		},
		Example: heredoc.Doc(`
			# List conversations for an agent
			$ algolia agentstudio conversations list 11111111-1111-4111-8111-111111111111

			# Filter by date range
			$ algolia agentstudio conversations list 11111111-1111-4111-8111-111111111111 --start-date 2026-01-01 --end-date 2026-01-31

			# Include impact analytics
			$ algolia agentstudio conversations list 11111111-1111-4111-8111-111111111111 --include-impact-analytics

			# Filter conversations by feedback and impact
			$ algolia agentstudio conversations list 11111111-1111-4111-8111-111111111111 --include-feedback --feedback-vote 1 --include-impact-analytics --clicked
		`),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.AgentID = args[0]
			opts.SetFeedback = cmd.Flags().Changed("include-feedback")
			opts.SetImpactAnalytics = cmd.Flags().Changed("include-impact-analytics")
			opts.SetFeedbackVote = cmd.Flags().Changed("feedback-vote")
			opts.SetClicked = cmd.Flags().Changed("clicked")
			opts.SetConverted = cmd.Flags().Changed("converted")
			opts.SetHasAlgoliaSearch = cmd.Flags().Changed("has-algolia-search")
			if opts.SetFeedbackVote && (opts.FeedbackVote < 0 || opts.FeedbackVote > 1) {
				return cmdutil.FlagErrorf("--feedback-vote must be 0 or 1")
			}
			if opts.SetFeedbackVote && !opts.IncludeFeedback {
				return cmdutil.FlagErrorf("--feedback-vote requires --include-feedback")
			}
			if (opts.SetClicked || opts.SetConverted || opts.SetHasAlgoliaSearch) && !opts.IncludeImpactAnalytics {
				return cmdutil.FlagErrorf("impact filters require --include-impact-analytics")
			}
			return runListCmd(opts)
		},
	}

	cmd.Flags().Int32Var(&opts.Page, "page", 0, "Page number")
	cmd.Flags().Int32Var(&opts.Limit, "limit", 0, "Items per page")
	cmd.Flags().StringVar(&opts.StartDate, "start-date", "", "Created after this date (YYYY-MM-DD)")
	cmd.Flags().StringVar(&opts.EndDate, "end-date", "", "Created before this date (YYYY-MM-DD)")
	cmd.Flags().
		BoolVar(&opts.IncludeFeedback, "include-feedback", false, "Include feedback per conversation")
	cmd.Flags().BoolVar(&opts.IncludeImpactAnalytics, "include-impact-analytics", false, "Include impact analytics per conversation")
	cmd.Flags().Int32Var(&opts.FeedbackVote, "feedback-vote", 0, "Filter by feedback vote (0 or 1; requires --include-feedback)")
	cmd.Flags().BoolVar(&opts.Clicked, "clicked", false, "Filter by item clicks (requires --include-impact-analytics)")
	cmd.Flags().BoolVar(&opts.Converted, "converted", false, "Filter by conversions (requires --include-impact-analytics)")
	cmd.Flags().BoolVar(&opts.HasAlgoliaSearch, "has-algolia-search", false, "Filter by search tool use (requires --include-impact-analytics)")

	opts.PrintFlags.AddFlags(cmd)
	return cmd
}

func runListCmd(opts *ListOptions) error {
	client, err := opts.AgentStudioClient()
	if err != nil {
		return err
	}

	p, err := opts.PrintFlags.ToPrinter()
	if err != nil {
		return err
	}

	req := client.NewApiListAgentConversationsRequest(opts.AgentID)
	if opts.Page > 0 {
		req = req.WithPage(opts.Page)
	}
	if opts.Limit > 0 {
		req = req.WithLimit(opts.Limit)
	}
	if opts.StartDate != "" {
		req = req.WithStartDate(opts.StartDate)
	}
	if opts.EndDate != "" {
		req = req.WithEndDate(opts.EndDate)
	}
	if opts.SetFeedback {
		req = req.WithIncludeFeedback(opts.IncludeFeedback)
	}
	if opts.SetImpactAnalytics {
		req = req.WithIncludeImpactAnalytics(opts.IncludeImpactAnalytics)
	}
	if opts.SetFeedbackVote {
		req = req.WithFeedbackVote(opts.FeedbackVote)
	}
	if opts.SetClicked {
		req = req.WithClicked(opts.Clicked)
	}
	if opts.SetConverted {
		req = req.WithConverted(opts.Converted)
	}
	if opts.SetHasAlgoliaSearch {
		req = req.WithHasAlgoliaSearch(opts.HasAlgoliaSearch)
	}

	opts.IO.StartProgressIndicatorWithLabel("Fetching conversations")

	res, err := client.ListAgentConversations(req)
	if err != nil {
		opts.IO.StopProgressIndicator()
		return err
	}

	opts.IO.StopProgressIndicator()

	return p.Print(opts.IO, res)
}
