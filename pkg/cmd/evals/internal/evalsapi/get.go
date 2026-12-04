// Package evalsapi provides the experimental, explicitly routed evaluation transport.
package evalsapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	agentStudio "github.com/algolia/algoliasearch-client-go/v4/algolia/agent-studio"
	"github.com/algolia/cli/pkg/cmdutil"
)

// Get reads an experimental evaluation endpoint with the official SDK transport.
func Get(f *cmdutil.Factory, path string, parameters map[string]any) (any, error) {
	if f.AgentStudioBaseURL == "" {
		return nil, fmt.Errorf("experimental evaluations require an explicit --base-url")
	}
	if _, err := cmdutil.ParseAgentStudioURL(f.AgentStudioBaseURL); err != nil {
		return nil, err
	}
	client, err := f.AgentStudioClient()
	if err != nil {
		return nil, err
	}
	req := client.NewApiCustomGetRequest(path).WithParameters(parameters)
	response, body, err := client.CustomGetWithHTTPInfo(req)
	if err != nil {
		return nil, err
	}
	if response == nil {
		return nil, fmt.Errorf("evaluation API returned no response")
	}
	if response.Body != nil {
		defer response.Body.Close()
	}
	if response.StatusCode >= 300 {
		apiErr := &agentStudio.APIError{Status: response.StatusCode, Message: "evaluation request failed", CorrelationID: response.Header.Get("Correlation-ID")}
		if strings.Contains(response.Header.Get("Content-Type"), "application/json") {
			var parsed struct {
				Message *string `json:"message"`
				Detail  *string `json:"detail"`
			}
			if json.Unmarshal(body, &parsed) == nil {
				if parsed.Message != nil {
					apiErr.Message = *parsed.Message
				} else if parsed.Detail != nil {
					apiErr.Message = *parsed.Detail
				}
			}
		}
		if f.Config != nil {
			if key, keyErr := f.Config.Profile().GetAPIKey(); keyErr == nil {
				apiErr.Message = cmdutil.RedactCredential(apiErr.Message, key)
			}
		}
		return nil, apiErr
	}
	var output any
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	if err := decoder.Decode(&output); err != nil {
		return nil, fmt.Errorf("evaluation API returned invalid JSON")
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return nil, fmt.Errorf("evaluation API returned invalid JSON")
	}
	object, ok := output.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("evaluation API returned an unexpected JSON response")
	}
	return safeObject(object), nil
}

// safeObject wraps a decoded response so that error paths printing it with %#v
// (for example JSONPath errors) do not leak the full evaluation payload.
type safeObject map[string]any

// GoString prevents JSONPath error messages from printing the full response.
func (safeObject) GoString() string { return "EvaluationResponse{[REDACTED]}" }
