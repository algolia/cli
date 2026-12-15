// Package agentoutput renders Agent Studio agent responses from the raw HTTP
// body so that fields the pinned SDK does not model (such as tool descriptions)
// are preserved in the printed output.
package agentoutput

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	agentStudio "github.com/algolia/algoliasearch-client-go/v4/algolia/agent-studio"
	"github.com/algolia/algoliasearch-client-go/v4/algolia/errs"

	"github.com/algolia/cli/pkg/iostreams"
	"github.com/algolia/cli/pkg/printers"
)

// Agent is a decoded agent response that keeps the original tools payload.
type Agent struct {
	// Response is the SDK-typed view of the agent, for fields the SDK models.
	Response  *agentStudio.AgentWithVersionResponse
	printable printableAgent
}

// Parse decodes the raw response of an agent call. It returns a nil Agent for
// an empty or null body, and an API error for a non-success status.
func Parse(res *http.Response, body []byte) (*Agent, error) {
	if res == nil {
		return nil, fmt.Errorf("res is nil")
	}
	if res.Body != nil {
		defer res.Body.Close()
	}
	if res.StatusCode >= 300 {
		return nil, apiError(res, body)
	}
	if len(body) == 0 || bytes.Equal(bytes.TrimSpace(body), []byte("null")) {
		return nil, nil
	}

	var typed agentStudio.AgentWithVersionResponse
	if err := json.Unmarshal(body, &typed); err != nil {
		return nil, errs.NewDeserializationError(
			fmt.Errorf("failed to unmarshal response body: %w", err),
			res.Header.Get("Correlation-ID"),
		)
	}
	encoded, err := json.Marshal(typed)
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil {
		return nil, err
	}
	var source map[string]json.RawMessage
	if err := json.Unmarshal(body, &source); err != nil {
		return nil, err
	}
	if tools, ok := source["tools"]; ok {
		fields["tools"] = tools
	}
	encoded, err = json.Marshal(fields)
	if err != nil {
		return nil, err
	}
	var outputTools any
	if rawTools, ok := source["tools"]; ok {
		decoder := json.NewDecoder(bytes.NewReader(rawTools))
		decoder.UseNumber()
		if err := decoder.Decode(&outputTools); err != nil {
			return nil, err
		}
	}
	return &Agent{
		Response: &typed,
		printable: printableAgent{
			Id: typed.Id, Name: typed.Name, Description: typed.Description, Status: typed.Status,
			ProviderId: typed.ProviderId, Model: typed.Model, Instructions: typed.Instructions,
			SystemPrompt: typed.SystemPrompt, Config: typed.Config, Tools: outputTools,
			TemplateType: typed.TemplateType, CreatedAt: typed.CreatedAt, UpdatedAt: typed.UpdatedAt,
			LastUsedAt: typed.LastUsedAt, json: encoded,
		},
	}, nil
}

// Print renders the agent with the printer. A nil Agent prints a null value.
func Print(ios *iostreams.IOStreams, p printers.Printer, a *Agent) error {
	if a == nil {
		return p.Print(ios, nil)
	}
	if err := p.Print(ios, a.printable); err != nil {
		if _, ok := p.(*printers.JSONPathPrinter); ok {
			// The JSONPath engine formats the values it fails on into its error
			// (for example a filter over a tool), which would expose tool
			// configuration. Report the failure without any agent data.
			return fmt.Errorf(
				"error executing jsonpath template against the agent (details omitted to avoid exposing agent data)",
			)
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
func apiError(res *http.Response, body []byte) error {
	apiErr := &agentStudio.APIError{
		Message:       string(body),
		Status:        res.StatusCode,
		CorrelationID: res.Header.Get("Correlation-ID"),
	}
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
