package create

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/MakeNowJust/heredoc"
	agentStudio "github.com/algolia/algoliasearch-client-go/v4/algolia/agent-studio"
	"github.com/spf13/cobra"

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
	JSON              string
	File              string
}

// NewCreateCmd returns the `providers create` command.
func NewCreateCmd(f *cmdutil.Factory) *cobra.Command {
	opts := &CreateOptions{
		IO:                f.IOStreams,
		Config:            f.Config,
		AgentStudioClient: f.AgentStudioClient,
		PrintFlags:        cmdutil.NewPrintFlags().WithDefaultOutput("json"),
	}

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create an Agent Studio LLM provider",
		Long:  "Creates a provider from a JSON object. Anthropic keys must be scoped to a single workspace; Agent Studio does not send anthropic-workspace-id.",
		Annotations: map[string]string{
			"acls": "editSettings",
		},
		Example: heredoc.Doc(`
			# Create an Anthropic provider
			$ algolia agentstudio providers create --json '{"name":"anthropic-prod","providerName":"anthropic","input":{"apiKey":"<api-key>"}}'

			# Create an OpenAI provider
			$ algolia agentstudio providers create --json '{"name":"openai-prod","providerName":"openai","input":{"apiKey":"<api-key>"}}'

			# Create from a JSON file
			$ algolia agentstudio providers create --file provider.json
		`),
		RunE: func(cmd *cobra.Command, args []string) error {
			if opts.JSON == "" && opts.File == "" {
				return cmdutil.FlagErrorf("`--json` or `--file` is required")
			}
			return runCreateCmd(opts)
		},
	}

	cmd.Flags().
		StringVar(&opts.JSON, "json", "", "Provider JSON object (name, providerName, input)")
	cmd.Flags().StringVarP(&opts.File, "file", "f", "", "JSON file path (use - for stdin)")

	opts.PrintFlags.AddFlags(cmd)
	return cmd
}

type providerCreatePayload struct {
	Name         string                   `json:"name"`
	ProviderName agentStudio.ProviderName `json:"providerName"`
	Input        json.RawMessage          `json:"input"`
}

func buildProvider(opts *CreateOptions) (map[string]any, error) {
	raw, err := cmdutil.JSONPayload(opts.JSON, opts.File, opts.IO.In)
	if err != nil {
		return nil, err
	}

	var body providerCreatePayload
	if err := json.Unmarshal([]byte(raw), &body); err != nil {
		return nil, fmt.Errorf("parsing provider JSON: %w", err)
	}
	if body.Name == "" || !body.ProviderName.IsValid() {
		return nil, cmdutil.FlagErrorf("provider JSON requires `name` and a valid `providerName`")
	}
	trimmed := bytes.TrimSpace(body.Input)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, cmdutil.FlagErrorf("provider JSON requires `input`")
	}

	return map[string]any{
		"name":         body.Name,
		"providerName": body.ProviderName,
		"input":        body.Input,
	}, nil
}

func runCreateCmd(opts *CreateOptions) error {
	body, err := buildProvider(opts)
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

	opts.IO.StartProgressIndicatorWithLabel("Creating provider")

	// Use CustomPost so user-supplied input JSON is sent verbatim without SDK v4.56.0 InputUnion dropping keys.
	res, err := client.CustomPost(client.NewApiCustomPostRequest("1/providers").WithBody(body))
	if err != nil {
		opts.IO.StopProgressIndicator()
		return err
	}

	opts.IO.StopProgressIndicator()

	if opts.IO.IsStdoutTTY() {
		cs := opts.IO.ColorScheme()
		if id, ok := (*res)["id"].(string); ok && id != "" {
			fmt.Fprintf(opts.IO.Out, "%s Created provider %s\n", cs.SuccessIcon(), id)
		} else {
			fmt.Fprintf(opts.IO.Out, "%s Created provider\n", cs.SuccessIcon())
		}
	}

	return p.Print(opts.IO, res)
}
