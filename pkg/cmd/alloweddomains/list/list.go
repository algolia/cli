package list

import (
	"github.com/MakeNowJust/heredoc"
	"github.com/spf13/cobra"

	"github.com/algolia/cli/pkg/cmdutil"
	"github.com/algolia/cli/pkg/validators"
)

// NewListCmd returns the allowed-domains list command.
func NewListCmd(f *cmdutil.Factory) *cobra.Command {
	printFlags := cmdutil.NewPrintFlags().WithDefaultOutput("json")
	cmd := &cobra.Command{
		Use:         "list <agent-id>",
		Short:       "List allowed domains for an Agent Studio agent",
		Args:        validators.ExactArgsWithMsg(1, "agentstudio allowed-domains list requires an <agent-id> argument."),
		Annotations: map[string]string{"acls": "editSettings"},
		Example: heredoc.Doc(`
   # List allowed domains for an agent
   $ algolia agentstudio allowed-domains list 11111111-1111-4111-8111-111111111111
  `),
		RunE: func(_ *cobra.Command, args []string) error {
			client, err := f.AgentStudioClient()
			if err != nil {
				return err
			}
			printer, err := printFlags.ToPrinter()
			if err != nil {
				return err
			}
			req := client.NewApiListAgentAllowedDomainsRequest(args[0])
			f.IOStreams.StartProgressIndicatorWithLabel("Fetching allowed domains")
			res, err := client.ListAgentAllowedDomains(req)
			f.IOStreams.StopProgressIndicator()
			if err != nil {
				return err
			}
			return printer.Print(f.IOStreams, res)
		},
	}
	printFlags.AddFlags(cmd)
	return cmd
}
