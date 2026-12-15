package get

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/MakeNowJust/heredoc"
	agentStudio "github.com/algolia/algoliasearch-client-go/v4/algolia/agent-studio"
	"github.com/algolia/algoliasearch-client-go/v4/algolia/errs"
	"github.com/spf13/cobra"

	"github.com/algolia/cli/pkg/cmdutil"
	"github.com/algolia/cli/pkg/config"
	"github.com/algolia/cli/pkg/iostreams"
	"github.com/algolia/cli/pkg/printers"
	"github.com/algolia/cli/pkg/validators"
)

// GetOptions holds the dependencies and flags for the get command.
type GetOptions struct {
	Config            config.IConfig
	IO                *iostreams.IOStreams
	AgentStudioClient func() (*agentStudio.APIClient, error)
	AgentID           string
	PrintFlags        *cmdutil.PrintFlags
}

// NewGetCmd returns the `agents get` command.
func NewGetCmd(f *cmdutil.Factory) *cobra.Command {
	opts := &GetOptions{
		IO:                f.IOStreams,
		Config:            f.Config,
		AgentStudioClient: f.AgentStudioClient,
		PrintFlags:        cmdutil.NewPrintFlags().WithDefaultOutput("json"),
	}

	cmd := &cobra.Command{
		Use:   "get <agent-id>",
		Short: "Get an Agent Studio agent by ID",
		Args:  validators.ExactArgsWithMsg(1, "agentstudio agents get requires a <agent-id> argument."),
		Annotations: map[string]string{
			"acls": "settings",
		},
		Example: heredoc.Doc(`
			# Get an agent by ID
			$ algolia agentstudio agents get 11111111-1111-4111-8111-111111111111
		`),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.AgentID = args[0]
			return runGetCmd(opts)
		},
	}

	opts.PrintFlags.AddFlags(cmd)
	return cmd
}

func runGetCmd(opts *GetOptions) error {
	client, err := opts.AgentStudioClient()
	if err != nil {
		return err
	}

	p, err := opts.PrintFlags.ToPrinter()
	if err != nil {
		return err
	}

	opts.IO.StartProgressIndicatorWithLabel("Fetching agent")

	res, body, err := client.GetAgentWithHTTPInfo(client.NewApiGetAgentRequest(opts.AgentID))
	opts.IO.StopProgressIndicator()
	if err != nil {
		return err
	}
	if res == nil {
		return fmt.Errorf("res is nil")
	}
	if res.Body != nil {
		defer res.Body.Close()
	}
	if res.StatusCode >= 300 {
		return agentAPIError(res, body)
	}
	if len(body) == 0 || bytes.Equal(bytes.TrimSpace(body), []byte("null")) {
		return p.Print(opts.IO, nil)
	}

	var typed agentStudio.AgentWithVersionResponse
	if err := json.Unmarshal(body, &typed); err != nil {
		return errs.NewDeserializationError(fmt.Errorf("failed to unmarshal response body: %w", err), res.Header.Get("Correlation-ID"))
	}
	encoded, err := json.Marshal(typed)
	if err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil {
		return err
	}
	var source map[string]json.RawMessage
	if err := json.Unmarshal(body, &source); err != nil {
		return err
	}
	if tools, ok := source["tools"]; ok {
		fields["tools"] = tools
	}
	encoded, err = json.Marshal(fields)
	if err != nil {
		return err
	}
	var outputTools any
	if rawTools, ok := source["tools"]; ok {
		decoder := json.NewDecoder(bytes.NewReader(rawTools))
		decoder.UseNumber()
		if err := decoder.Decode(&outputTools); err != nil {
			return err
		}
	}
	output := printableAgent{
		Id: typed.Id, Name: typed.Name, Description: typed.Description, Status: typed.Status,
		ProviderId: typed.ProviderId, Model: typed.Model, Instructions: typed.Instructions,
		SystemPrompt: typed.SystemPrompt, Config: typed.Config, Tools: outputTools,
		TemplateType: typed.TemplateType, CreatedAt: typed.CreatedAt, UpdatedAt: typed.UpdatedAt,
		LastUsedAt: typed.LastUsedAt, json: encoded,
	}
	if err := p.Print(opts.IO, output); err != nil {
		if _, ok := p.(*printers.JSONPathPrinter); ok {
			// The JSONPath engine formats the values it fails on into its error
			// (for example a filter over a tool), which would expose tool
			// configuration. Report the failure without any agent data.
			return fmt.Errorf("error executing jsonpath template against the agent (details omitted to avoid exposing agent data)")
		}
		return err
	}
	return nil
}

// Keep SDK field names and JSON tags available to JSONPath while rendering the
// original tools payload in JSON and JSONPath output.
type printableAgent struct {
	// Id and ProviderId keep the SDK's Go field names so existing JSONPath
	// templates such as {.Id} keep working.
	Id           any `json:"id"` //nolint:stylecheck
	Name         any `json:"name"`
	Description  any `json:"description"`
	Status       any `json:"status"`
	ProviderId   any `json:"providerId"` //nolint:stylecheck
	Model        any `json:"model"`
	Instructions any `json:"instructions"`
	SystemPrompt any `json:"systemPrompt"`
	Config       any `json:"config"`
	Tools        any `json:"tools"`
	TemplateType any `json:"templateType"`
	CreatedAt    any `json:"createdAt"`
	UpdatedAt    any `json:"updatedAt"`
	LastUsedAt   any `json:"lastUsedAt"`
	json         []byte
}

func (a printableAgent) MarshalJSON() ([]byte, error) { return a.json, nil }

// JSONPath errors format their input with %#v; avoid exposing agent data there.
func (a printableAgent) GoString() string { return "AgentWithVersionResponse{[REDACTED]}" }

// Match the SDK's error decoding for the raw response path.
func agentAPIError(res *http.Response, body []byte) error {
	apiErr := &agentStudio.APIError{Message: string(body), Status: res.StatusCode, CorrelationID: res.Header.Get("Correlation-ID")}
	if strings.Contains(res.Header.Get("Content-Type"), "application/json") {
		var base agentStudio.ErrorBase
		if len(body) > 0 {
			if err := json.Unmarshal(body, &base); err != nil {
				apiErr.Message = fmt.Sprintf("failed to unmarshal response body: %v", err)
				return apiErr
			}
		}
		if base.Message != nil {
			apiErr.Message = *base.Message
		}
		apiErr.AdditionalProperties = base.AdditionalProperties
	} else if strings.Contains(res.Header.Get("Content-Type"), "text/html") {
		apiErr.Message = http.StatusText(res.StatusCode)
	}
	return apiErr
}
