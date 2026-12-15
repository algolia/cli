package agentstudio

import (
	"github.com/spf13/cobra"

	"github.com/algolia/cli/pkg/cmd/agents"
	"github.com/algolia/cli/pkg/cmd/alloweddomains"
	"github.com/algolia/cli/pkg/cmd/completions"
	"github.com/algolia/cli/pkg/cmd/conversations"
	"github.com/algolia/cli/pkg/cmd/evals"
	"github.com/algolia/cli/pkg/cmd/providers"
	"github.com/algolia/cli/pkg/cmdutil"
)

// NewAgentStudioCmd returns the agentstudio command group.
func NewAgentStudioCmd(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "agentstudio",
		Short: "Manage Algolia Agent Studio",
		Long: "Manage Algolia Agent Studio resources.\n\n" +
			"When --base-url is set, specify --search-hosts explicitly for the API key ACL preflight. " +
			"Both destinations receive the configured application credentials. " +
			"The base URL path replaces the SDK's /agent-studio prefix; use /agent-studio for a proxy that expects it.",
	}
	cmd.PersistentFlags().StringVar(&f.AgentStudioBaseURL, "base-url", "", "Agent Studio API base URL (HTTPS or loopback HTTP), including any proxy path prefix")

	cmd.AddCommand(agents.NewAgentsCmd(f))
	cmd.AddCommand(alloweddomains.NewAllowedDomainsCmd(f))
	cmd.AddCommand(conversations.NewConversationsCmd(f))
	cmd.AddCommand(completions.NewCompletionsCmd(f))
	cmd.AddCommand(evals.NewEvalsCmd(f))
	cmd.AddCommand(providers.NewProvidersCmd(f))
	return cmd
}
