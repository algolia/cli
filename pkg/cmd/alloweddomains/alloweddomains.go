package alloweddomains

import (
	"github.com/spf13/cobra"

	"github.com/algolia/cli/pkg/cmd/alloweddomains/get"
	"github.com/algolia/cli/pkg/cmd/alloweddomains/list"
	"github.com/algolia/cli/pkg/cmdutil"
)

// NewAllowedDomainsCmd returns the allowed-domains command group.
func NewAllowedDomainsCmd(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{Use: "allowed-domains", Short: "Read Agent Studio allowed domains", Long: "List and get allowed domain patterns for an Agent Studio agent."}
	cmd.AddCommand(list.NewListCmd(f))
	cmd.AddCommand(get.NewGetCmd(f))
	return cmd
}
