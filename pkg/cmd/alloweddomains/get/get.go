package get

import (
	"github.com/MakeNowJust/heredoc"
	"github.com/spf13/cobra"

	"github.com/algolia/cli/pkg/cmdutil"
	"github.com/algolia/cli/pkg/validators"
)

// NewGetCmd returns the allowed-domains get command.
func NewGetCmd(f *cmdutil.Factory) *cobra.Command {
	printFlags := cmdutil.NewPrintFlags().WithDefaultOutput("json")
	cmd := &cobra.Command{
		Use:         "get <agent-id> <domain-id>",
		Short:       "Get an allowed domain for an Agent Studio agent",
		Args:        validators.ExactArgsWithMsg(2, "agentstudio allowed-domains get requires <agent-id> and <domain-id> arguments."),
		Annotations: map[string]string{"acls": "editSettings"},
		Example: heredoc.Doc(`
   # Get an allowed domain
   $ algolia agentstudio allowed-domains get 11111111-1111-4111-8111-111111111111 22222222-2222-4222-8222-222222222222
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
			req := client.NewApiGetAllowedDomainRequest(args[1], args[0])
			f.IOStreams.StartProgressIndicatorWithLabel("Fetching allowed domain")
			res, err := client.GetAllowedDomain(req)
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
