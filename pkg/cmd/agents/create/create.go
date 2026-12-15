package create

import (
	"encoding/json"
	"fmt"

	"github.com/MakeNowJust/heredoc"
	agentStudio "github.com/algolia/algoliasearch-client-go/v4/algolia/agent-studio"
	"github.com/spf13/cobra"

	"github.com/algolia/cli/pkg/cmd/agents/agentoutput"
	"github.com/algolia/cli/pkg/cmdutil"
	"github.com/algolia/cli/pkg/config"
	"github.com/algolia/cli/pkg/iostreams"
)

// CreateOptions holds the dependencies and flags for the create command.
type CreateOptions struct {
	Config            config.IConfig
	IO                *iostreams.IOStreams
	AgentStudioClient func() (*agentStudio.APIClient, error)
	PrintFlags        *cmdutil.PrintFlags

	JSON         string
	File         string
	Name         string
	Instructions string
	RawTools     json.RawMessage
}

// NewCreateCmd returns the `agents create` command.
func NewCreateCmd(f *cmdutil.Factory) *cobra.Command {
	opts := &CreateOptions{
		IO:                f.IOStreams,
		Config:            f.Config,
		AgentStudioClient: f.AgentStudioClient,
		PrintFlags:        cmdutil.NewPrintFlags().WithDefaultOutput("json"),
	}

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create an Agent Studio agent",
		Annotations: map[string]string{
			"acls": "editSettings",
		},
		Example: heredoc.Doc(`
			# Create a draft from flags (not publishable until it has a provider and model)
			$ algolia agentstudio agents create --name "support-bot" --instructions "You are a helpful assistant."

			# Create from a JSON object
			$ algolia agentstudio agents create --json '{"name":"support-bot","instructions":"You are a helpful assistant."}'

			# Create from a JSON file
			$ algolia agentstudio agents create --file agent.json

			# Create from stdin
			$ cat agent.json | algolia agentstudio agents create --file -

			# Create with a provider and model so the agent can be published
			$ algolia agentstudio agents create --json '{"name":"support-bot","instructions":"You are a helpful assistant.","providerId":"22222222-2222-4222-8222-222222222222","model":"gpt-4o"}'
		`),
		RunE: func(cmd *cobra.Command, args []string) error {
			hasPayload := opts.JSON != "" || opts.File != ""
			hasFlags := opts.Name != "" || opts.Instructions != ""
			if hasPayload && hasFlags {
				return cmdutil.FlagErrorf(
					"--json and --file cannot be combined with --name or --instructions",
				)
			}
			if !hasPayload && (opts.Name == "" || opts.Instructions == "") {
				return cmdutil.FlagErrorf(
					"`--json`, `--file`, or both `--name` and `--instructions` are required",
				)
			}

			return runCreateCmd(opts)
		},
	}

	cmd.Flags().
		StringVar(&opts.JSON, "json", "", "Agent JSON object (include providerId and model to publish later)")
	cmd.Flags().StringVarP(&opts.File, "file", "f", "", "JSON file path (use - for stdin)")
	cmd.Flags().StringVar(&opts.Name, "name", "", "Agent name")
	cmd.Flags().StringVar(&opts.Instructions, "instructions", "", "Agent prompt")

	opts.PrintFlags.AddFlags(cmd)
	return cmd
}

func buildAgent(opts *CreateOptions) (*agentStudio.AgentConfigCreate, error) {
	opts.RawTools = nil
	raw, err := cmdutil.JSONPayload(opts.JSON, opts.File, opts.IO.In)
	if err != nil {
		return nil, err
	}
	if opts.JSON == "" && opts.File == "" {
		return agentStudio.NewEmptyAgentConfigCreate().
			SetName(opts.Name).
			SetInstructions(opts.Instructions), nil
	}

	var body agentStudio.AgentConfigCreate
	if err := json.Unmarshal([]byte(raw), &body); err != nil {
		return nil, fmt.Errorf("parsing agent JSON: %w", err)
	}
	if body.Name == "" || body.Instructions == "" {
		return nil, cmdutil.FlagErrorf("agent JSON requires `name` and `instructions`")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &fields); err != nil {
		return nil, fmt.Errorf("parsing agent JSON: %w", err)
	}
	opts.RawTools = fields["tools"]

	return &body, nil
}

func runCreateCmd(opts *CreateOptions) error {
	body, err := buildAgent(opts)
	if err != nil {
		return err
	}

	client, err := opts.AgentStudioClient()
	if err != nil {
		return err
	}

	p, err := opts.PrintFlags.ToPrinter()
	if err != nil {
		return err
	}

	opts.IO.StartProgressIndicatorWithLabel("Creating agent")

	var requestOptions []agentStudio.RequestOption
	if opts.RawTools != nil {
		// Preserve tool variants and fields not yet modeled by the pinned SDK.
		requestOptions = append(requestOptions, agentStudio.WithBodyParam("tools", opts.RawTools))
	}
	res, rawBody, err := client.CreateAgentWithHTTPInfo(client.NewApiCreateAgentRequest(body), requestOptions...)
	opts.IO.StopProgressIndicator()
	if err != nil {
		return err
	}
	agent, err := agentoutput.Parse(res, rawBody)
	if err != nil {
		return err
	}

	if opts.IO.IsStdoutTTY() {
		cs := opts.IO.ColorScheme()
		fmt.Fprintf(opts.IO.Out, "%s Created agent %s\n", cs.SuccessIcon(), agentID(agent))
	}

	return agentoutput.Print(opts.IO, p, agent)
}

func agentID(a *agentoutput.Agent) string {
	if a == nil || a.Response == nil {
		return ""
	}
	return a.Response.Id
}
