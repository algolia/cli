package create_test

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/algolia/cli/pkg/cmd/agents/create"
	"github.com/algolia/cli/pkg/httpmock"
	"github.com/algolia/cli/test"
)

const createdAgentBody = `{
  "id": "agt_1",
  "name": "cli-test-agent",
  "description": null,
  "status": "draft",
  "providerId": null,
  "instructions": "You are a helpful assistant.",
  "config": {},
  "createdAt": "2026-01-01T00:00:00Z",
  "updatedAt": "2026-01-01T00:00:00Z",
  "lastUsedAt": null
}`

func TestCreateAgent_FromFlags(t *testing.T) {
	r := &httpmock.Registry{}
	var gotBody []byte
	r.Register(
		httpmock.REST("POST", "agent-studio/1/agents"),
		func(req *http.Request) (*http.Response, error) {
			gotBody, _ = io.ReadAll(req.Body)
			return httpmock.StringResponse(createdAgentBody)(req)
		},
	)

	f, out := test.NewFactory(false, r, nil, "")
	cmd := create.NewCreateCmd(f)
	_, err := test.Execute(
		cmd,
		`--name cli-test-agent --instructions "You are a helpful assistant."`,
		out,
	)
	require.NoError(t, err)

	assert.JSONEq(t, createdAgentBody, strings.TrimSpace(out.String()))
	assert.JSONEq(
		t,
		`{"name":"cli-test-agent","instructions":"You are a helpful assistant."}`,
		string(gotBody),
	)
	r.Verify(t)
}

func TestCreateAgent_FromJSON(t *testing.T) {
	r := &httpmock.Registry{}
	var gotBody []byte
	r.Register(
		httpmock.REST("POST", "agent-studio/1/agents"),
		func(req *http.Request) (*http.Response, error) {
			gotBody, _ = io.ReadAll(req.Body)
			return httpmock.StringResponse(createdAgentBody)(req)
		},
	)

	f, out := test.NewFactory(false, r, nil, "")
	cmd := create.NewCreateCmd(f)
	_, err := test.Execute(
		cmd,
		`--json '{"name":"cli-test-agent","instructions":"You are a helpful assistant.","model":"gpt-4o"}'`,
		out,
	)
	require.NoError(t, err)

	assert.JSONEq(t, createdAgentBody, strings.TrimSpace(out.String()))
	assert.JSONEq(
		t,
		`{"name":"cli-test-agent","instructions":"You are a helpful assistant.","model":"gpt-4o"}`,
		string(gotBody),
	)
	r.Verify(t)
}

func TestCreateAgent_FromFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agent.json")
	require.NoError(
		t,
		os.WriteFile(
			path,
			[]byte(
				`{"name":"cli-test-agent","instructions":"You are a helpful assistant.","model":"gpt-4o"}`,
			),
			0o600,
		),
	)

	r := &httpmock.Registry{}
	var gotBody []byte
	r.Register(
		httpmock.REST("POST", "agent-studio/1/agents"),
		func(req *http.Request) (*http.Response, error) {
			gotBody, _ = io.ReadAll(req.Body)
			return httpmock.StringResponse(createdAgentBody)(req)
		},
	)

	f, out := test.NewFactory(false, r, nil, "")
	cmd := create.NewCreateCmd(f)
	_, err := test.Execute(cmd, "--file "+path, out)
	require.NoError(t, err)

	assert.JSONEq(t, createdAgentBody, strings.TrimSpace(out.String()))
	assert.JSONEq(
		t,
		`{"name":"cli-test-agent","instructions":"You are a helpful assistant.","model":"gpt-4o"}`,
		string(gotBody),
	)
	r.Verify(t)
}

func TestCreateAgent_FromStdin(t *testing.T) {
	r := &httpmock.Registry{}
	var gotBody []byte
	r.Register(
		httpmock.REST("POST", "agent-studio/1/agents"),
		func(req *http.Request) (*http.Response, error) {
			gotBody, _ = io.ReadAll(req.Body)
			return httpmock.StringResponse(createdAgentBody)(req)
		},
	)

	f, out := test.NewFactory(
		false,
		r,
		nil,
		`{"name":"cli-test-agent","instructions":"You are a helpful assistant."}`,
	)
	cmd := create.NewCreateCmd(f)
	_, err := test.Execute(cmd, "--file -", out)
	require.NoError(t, err)

	assert.JSONEq(t, createdAgentBody, strings.TrimSpace(out.String()))
	assert.JSONEq(
		t,
		`{"name":"cli-test-agent","instructions":"You are a helpful assistant."}`,
		string(gotBody),
	)
	r.Verify(t)
}

func TestCreateAgent_MissingInput(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	cmd := create.NewCreateCmd(f)
	_, err := test.Execute(cmd, "", out)
	require.Error(t, err)
	assert.Contains(
		t,
		err.Error(),
		"`--json`, `--file`, or both `--name` and `--instructions` are required",
	)
}

func TestCreateAgent_JSONAndFlagsConflict(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	cmd := create.NewCreateCmd(f)
	_, err := test.Execute(
		cmd,
		`--json '{"name":"x","instructions":"y"}' --name x --instructions y`,
		out,
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot be combined with --name or --instructions")
}

func TestCreateAgent_JSONAndFileConflict(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	cmd := create.NewCreateCmd(f)
	_, err := test.Execute(cmd, `--json '{"name":"x","instructions":"y"}' --file agent.json`, out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--json cannot be combined with --file")
}

func TestCreateAgent_InvalidJSON(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	cmd := create.NewCreateCmd(f)
	_, err := test.Execute(cmd, "--json not-json", out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "parsing agent JSON")
}

func TestCreateAgent_JSONMissingRequiredFields(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	cmd := create.NewCreateCmd(f)
	_, err := test.Execute(cmd, `--json '{"name":"only-name"}'`, out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "requires `name` and `instructions`")
}

func TestCreateAgent_EmptyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.json")
	require.NoError(t, os.WriteFile(path, []byte("  \n"), 0o600))

	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	cmd := create.NewCreateCmd(f)
	_, err := test.Execute(cmd, "--file "+path, out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "parsing agent JSON")
	r.Verify(t)
}

func TestCreateAgent_EmptyStdin(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	cmd := create.NewCreateCmd(f)
	_, err := test.Execute(cmd, "--file -", out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "parsing agent JSON")
	r.Verify(t)
}

func TestCreateAgent_PreservesPublicCompareToolFromFile(t *testing.T) {
	payload := `{"name":"bot","instructions":"help","tools":[{"type":"algolia_compare_products","name":"algolia_compare_products","description":"Compare products carefully"}]}`
	path := filepath.Join(t.TempDir(), "agent.json")
	require.NoError(t, os.WriteFile(path, []byte(payload), 0o600))
	r := &httpmock.Registry{}
	var body []byte
	r.Register(httpmock.REST("POST", "agent-studio/1/agents"), func(req *http.Request) (*http.Response, error) {
		body, _ = io.ReadAll(req.Body)
		return httpmock.StringResponse(createdAgentBody)(req)
	})
	f, out := test.NewFactory(false, r, nil, "")
	_, err := test.Execute(create.NewCreateCmd(f), "--file "+path, out)
	require.NoError(t, err)
	assert.JSONEq(t, payload, string(body))
	r.Verify(t)
}

func TestCreateAgent_ToolsPresenceAndOtherFields(t *testing.T) {
	for _, tt := range []struct{ name, payload string }{
		{"omitted", `{"name":"bot","instructions":"help","description":"other","config":{"temperature":0.7}}`},
		{"empty", `{"name":"bot","instructions":"help","tools":[],"config":{"temperature":0.7}}`},
		{"null", `{"name":"bot","instructions":"help","tools":null,"config":{"temperature":0.7}}`},
		{"mixed", `{"name":"bot","instructions":"help","systemPrompt":"rules","tools":[{"type":"algolia_compare_products","name":"algolia_compare_products","description":"compare"},{"type":"client_side","name":"show","description":"display","inputSchema":{"type":"object","properties":{},"required":[]},"isTerminal":true}],"config":{"max_tokens":100}}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := &httpmock.Registry{}
			var body []byte
			r.Register(httpmock.REST("POST", "agent-studio/1/agents"), func(req *http.Request) (*http.Response, error) {
				body, _ = io.ReadAll(req.Body)
				return httpmock.StringResponse(createdAgentBody)(req)
			})
			f, out := test.NewFactory(false, r, nil, tt.payload)
			_, err := test.Execute(create.NewCreateCmd(f), "--file -", out)
			require.NoError(t, err)
			assert.JSONEq(t, tt.payload, string(body))
			r.Verify(t)
		})
	}
}

func TestCreateAgent_RejectsInvalidToolsBeforeRequest(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, `{"name":"bot","instructions":"help","tools":"invalid"}`)
	_, err := test.Execute(create.NewCreateCmd(f), "--file -", out)
	require.Error(t, err)
	assert.Empty(t, r.Requests)
}

func TestCreateAgent_InvalidToolsDoesNotExposePayload(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, `{"name":"bot","instructions":"help","tools":"sensitive-tool-secret"}`)
	_, err := test.Execute(create.NewCreateCmd(f), "--file -", out)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "sensitive-tool-secret")
	assert.NotContains(t, out.Stderr(), "sensitive-tool-secret")
	assert.Empty(t, r.Requests)
}

func TestCreateAgent_PreservesToolsFromJSONFlag(t *testing.T) {
	const payload = `{"name":"bot","instructions":"help","tools":[{"type":"algolia_compare_products","name":"algolia_compare_products","description":"compare"}]}`
	r := &httpmock.Registry{}
	var body []byte
	r.Register(httpmock.REST("POST", "agent-studio/1/agents"), func(req *http.Request) (*http.Response, error) {
		body, _ = io.ReadAll(req.Body)
		return httpmock.StringResponse(createdAgentBody)(req)
	})
	f, out := test.NewFactory(false, r, nil, "")
	_, err := test.Execute(create.NewCreateCmd(f), "--json '"+payload+"'", out)
	require.NoError(t, err)
	assert.JSONEq(t, payload, string(body))
	r.Verify(t)
}

func TestCreateAgent_PrintsUnmodeledToolFieldsFromResponse(t *testing.T) {
	const response = `{"id":"agt_1","name":"bot","instructions":"help","status":"draft","config":{},"createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z","tools":[{"type":"algolia_compare_products","name":"algolia_compare_products","description":"Compare selected products"}]}`
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("POST", "agent-studio/1/agents"), httpmock.StringResponse(response))
	f, out := test.NewFactory(false, r, nil, "")
	_, err := test.Execute(create.NewCreateCmd(f), `--name bot --instructions help -o jsonpath={.tools[0].description}`, out)
	require.NoError(t, err)
	assert.Equal(t, "Compare selected products", strings.TrimSpace(out.String()))
	r.Verify(t)
}
