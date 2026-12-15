package get_test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	agentStudio "github.com/algolia/algoliasearch-client-go/v4/algolia/agent-studio"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/algolia/cli/pkg/cmd/agents/get"
	"github.com/algolia/cli/pkg/httpmock"
	"github.com/algolia/cli/test"
)

const getAgentBody = `{
  "id": "agt_1",
  "name": "test-agent",
  "description": "d",
  "status": "draft",
  "providerId": "p1",
  "instructions": "You are helpful.",
  "config": {},
  "createdAt": "2026-01-01T00:00:00Z",
  "updatedAt": "2026-01-01T00:00:00Z",
  "lastUsedAt": null
}`

func TestGetAgent(t *testing.T) {
	r := &httpmock.Registry{}
	r.Register(
		httpmock.REST("GET", "agent-studio/1/agents/agt_1"),
		httpmock.StringResponse(getAgentBody),
	)

	f, out := test.NewFactory(false, r, nil, "")
	cmd := get.NewGetCmd(f)
	_, err := test.Execute(cmd, "agt_1", out)
	require.NoError(t, err)

	assert.JSONEq(t, getAgentBody, strings.TrimSpace(out.String()))
	r.Verify(t)
}

func TestGetAgent_MissingArg(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	cmd := get.NewGetCmd(f)
	_, err := test.Execute(cmd, "", out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "agentstudio agents get requires a <agent-id> argument")
}

func TestGetAgentPreservesToolDescription(t *testing.T) {
	const response = `{"id":"agt_1","name":"test-agent","description":null,"providerId":"p1","lastUsedAt":null,"instructions":"Hello","status":"draft","config":{},"createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z","tools":[{"type":"algolia_compare_products","name":"algolia_compare_products","description":"Compare selected products"}]}`
	for _, tt := range []struct{ name, args, expected string }{
		{"json", "agt_1", response},
		{"jsonpath", "agt_1 -o jsonpath={.tools[0].description}", "Compare selected products"},
		{"jsonpath name", "agt_1 -o jsonpath={.name}", "test-agent"},
		{"jsonpath Go field name", "agt_1 -o jsonpath={.Name}", "test-agent"},
		{"jsonpath Go identifier name", "agt_1 -o jsonpath={.Id}", "agt_1"},
		{"jsonpath Go provider identifier name", "agt_1 -o jsonpath={.ProviderId}", `"p1"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := &httpmock.Registry{}
			r.Register(httpmock.REST("GET", "agent-studio/1/agents/agt_1"), httpmock.StringResponse(response))
			f, out := test.NewFactory(false, r, nil, "")
			_, err := test.Execute(get.NewGetCmd(f), tt.args, out)
			require.NoError(t, err)
			if tt.name == "json" {
				assert.JSONEq(t, tt.expected, strings.TrimSpace(out.String()))
			} else {
				assert.Equal(t, tt.expected, strings.TrimSpace(out.String()))
			}
			r.Verify(t)
		})
	}
}

func TestGetAgentAPIError(t *testing.T) {
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("GET", "agent-studio/1/agents/agt_1"), func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 403, Header: http.Header{"Content-Type": []string{"application/json"}, "Correlation-Id": []string{"test-correlation"}}, Request: req, Body: io.NopCloser(strings.NewReader(`{"message":"access denied"}`))}, nil
	})
	f, out := test.NewFactory(false, r, nil, "")
	_, err := test.Execute(get.NewGetCmd(f), "agt_1", out)
	require.Error(t, err)
	var apiErr *agentStudio.APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, 403, apiErr.Status)
	assert.Equal(t, "access denied", apiErr.Message)
	assert.Equal(t, "test-correlation", apiErr.CorrelationID)
	assert.Empty(t, strings.TrimSpace(out.String()))
	r.Verify(t)
}

func TestGetAgentMalformedJSON(t *testing.T) {
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("GET", "agent-studio/1/agents/agt_1"), httpmock.StringResponse(`{"tools":`))
	f, out := test.NewFactory(false, r, nil, "")
	_, err := test.Execute(get.NewGetCmd(f), "agt_1", out)
	require.Error(t, err)
	assert.Empty(t, strings.TrimSpace(out.String()))
	r.Verify(t)
}

func TestGetAgentToolValues(t *testing.T) {
	for _, tt := range []struct {
		name, field string
		wantPresent bool
		expected    any
	}{
		{name: "omitted"},
		{name: "null", field: `,"tools":null`, wantPresent: true},
		{name: "empty", field: `,"tools":[]`, wantPresent: true, expected: []any{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			body := strings.TrimSuffix(getAgentBody, "}") + tt.field + "}"
			r := &httpmock.Registry{}
			r.Register(httpmock.REST("GET", "agent-studio/1/agents/agt_1"), httpmock.StringResponse(body))
			f, out := test.NewFactory(false, r, nil, "")
			_, err := test.Execute(get.NewGetCmd(f), "agt_1", out)
			require.NoError(t, err)
			var result map[string]any
			require.NoError(t, json.Unmarshal(out.OutBuf.Bytes(), &result))
			value, present := result["tools"]
			assert.Equal(t, tt.wantPresent, present)
			if tt.wantPresent {
				assert.Equal(t, tt.expected, value)
			}
			r.Verify(t)
		})
	}
}

func TestGetAgentJSONPathErrorDoesNotExposeToolData(t *testing.T) {
	const response = `{"id":"agt_1","name":"test-agent","instructions":"Hello","status":"draft","config":{},"createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z","tools":[{"type":"algolia_compare_products","name":"algolia_compare_products","description":"synthetic-sensitive-description"}]}`
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("GET", "agent-studio/1/agents/agt_1"), httpmock.StringResponse(response))
	f, out := test.NewFactory(false, r, nil, "")
	_, err := test.Execute(get.NewGetCmd(f), `agt_1 -o jsonpath={.tools[0].description[0]}`, out)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "synthetic-sensitive-description")
	assert.NotContains(t, out.String(), "synthetic-sensitive-description")
	r.Verify(t)
}

func TestGetAgentNestedJSONPathErrorDoesNotExposeToolData(t *testing.T) {
	const response = `{"id":"agt_1","name":"test-agent","instructions":"Hello","status":"draft","config":{},"createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z","tools":[{"type":"algolia_compare_products","name":"algolia_compare_products","description":"synthetic-sensitive-description"}]}`
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("GET", "agent-studio/1/agents/agt_1"), httpmock.StringResponse(response))
	f, out := test.NewFactory(false, r, nil, "")
	_, err := test.Execute(get.NewGetCmd(f), `agt_1 -o jsonpath={.tools[0][?(@.description>1)]}`, out)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "synthetic-sensitive-description")
	assert.NotContains(t, out.String(), "synthetic-sensitive-description")
	assert.NotContains(t, out.Stderr(), "synthetic-sensitive-description")
	r.Verify(t)
}
