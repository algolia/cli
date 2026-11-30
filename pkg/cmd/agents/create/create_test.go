package create_test

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	agentStudio "github.com/algolia/algoliasearch-client-go/v4/algolia/agent-studio"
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
	r.Register(httpmock.REST("POST", "agent-studio/1/agents"), func(req *http.Request) (*http.Response, error) {
		gotBody, _ = io.ReadAll(req.Body)
		return httpmock.StringResponse(createdAgentBody)(req)
	})

	f, out := test.NewFactory(false, r, nil, "")
	cmd := create.NewCreateCmd(f)
	_, err := test.Execute(cmd, `--name cli-test-agent --instructions "You are a helpful assistant."`, out)
	require.NoError(t, err)

	assert.JSONEq(t, createdAgentBody, strings.TrimSpace(out.String()))
	assert.JSONEq(t, `{"name":"cli-test-agent","instructions":"You are a helpful assistant."}`, string(gotBody))
	r.Verify(t)
}

func TestCreateAgent_FromJSON(t *testing.T) {
	r := &httpmock.Registry{}
	var gotBody []byte
	r.Register(httpmock.REST("POST", "agent-studio/1/agents"), func(req *http.Request) (*http.Response, error) {
		gotBody, _ = io.ReadAll(req.Body)
		return httpmock.StringResponse(createdAgentBody)(req)
	})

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

func TestCreateAgent_FromJSONFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "agent.json")
	require.NoError(t, os.WriteFile(file, []byte(`{"name":"cli-test-agent","instructions":"Hello","providerId":"22222222-2222-4222-8222-222222222222","model":"gpt-4o","config":{"temperature":0.2}}`), 0600))
	r := &httpmock.Registry{}
	var gotBody []byte
	r.Register(httpmock.REST("POST", "agent-studio/1/agents"), func(req *http.Request) (*http.Response, error) {
		gotBody, _ = io.ReadAll(req.Body)
		return httpmock.StringResponse(createdAgentBody)(req)
	})
	f, out := test.NewFactory(false, r, nil, "")
	_, err := test.Execute(create.NewCreateCmd(f), "--json-file "+file, out)
	require.NoError(t, err)
	assert.JSONEq(t, `{"name":"cli-test-agent","instructions":"Hello","providerId":"22222222-2222-4222-8222-222222222222","model":"gpt-4o","config":{"temperature":0.2}}`, string(gotBody))
	r.Verify(t)
}

func TestCreateAgent_FromStdin(t *testing.T) {
	r := &httpmock.Registry{}
	var gotBody []byte
	r.Register(httpmock.REST("POST", "agent-studio/1/agents"), func(req *http.Request) (*http.Response, error) {
		gotBody, _ = io.ReadAll(req.Body)
		return httpmock.StringResponse(createdAgentBody)(req)
	})
	f, out := test.NewFactory(false, r, nil, "")
	f.IOStreams.In = io.NopCloser(strings.NewReader(`{"name":"cli-test-agent","instructions":"Hello"}`))
	_, err := test.Execute(create.NewCreateCmd(f), "--json-file -", out)
	require.NoError(t, err)
	assert.JSONEq(t, `{"name":"cli-test-agent","instructions":"Hello"}`, string(gotBody))
	r.Verify(t)
}

func TestCreateAgent_MissingInput(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	cmd := create.NewCreateCmd(f)
	_, err := test.Execute(cmd, "", out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "`--json` or both `--name` and `--instructions` are required")
}

func TestCreateAgent_JSONAndFlagsConflict(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	cmd := create.NewCreateCmd(f)
	_, err := test.Execute(cmd, `--json '{"name":"x","instructions":"y"}' --name x --instructions y`, out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--json cannot be combined")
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

func TestCreateAgent_JSONFileValidationBeforeClient(t *testing.T) {
	valid := filepath.Join(t.TempDir(), "valid.json")
	empty := filepath.Join(t.TempDir(), "empty.json")
	invalid := filepath.Join(t.TempDir(), "invalid.json")
	missingFields := filepath.Join(t.TempDir(), "missing-fields.json")
	require.NoError(t, os.WriteFile(valid, []byte(`{"name":"test","instructions":"hello"}`), 0600))
	require.NoError(t, os.WriteFile(empty, nil, 0600))
	require.NoError(t, os.WriteFile(invalid, []byte(`{invalid`), 0600))
	require.NoError(t, os.WriteFile(missingFields, []byte(`{"name":"test"}`), 0600))

	cases := []struct{ name, args, want string }{
		{"empty file", "--json-file " + empty, "parsing agent JSON"},
		{"empty stdin", "--json-file -", "parsing agent JSON"},
		{"invalid JSON", "--json-file " + invalid, "parsing agent JSON"},
		{"missing fields", "--json-file " + missingFields, "requires `name` and `instructions`"},
		{"missing file", "--json-file " + filepath.Join(t.TempDir(), "absent"), "reading agent JSON file"},
		{"conflicting empty json", "--json-file " + valid + " --json ''", "cannot be combined"},
		{"conflicting json", "--json-file " + valid + " --json '{}'", "cannot be combined"},
		{"conflicting empty name", "--json-file " + valid + " --name ''", "cannot be combined"},
		{"conflicting instructions", "--json-file " + valid + " --instructions hello", "cannot be combined"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, out := test.NewFactory(false, &httpmock.Registry{}, nil, "")
			called := false
			f.AgentStudioClient = func() (*agentStudio.APIClient, error) {
				called = true
				return nil, errors.New("unexpected client creation")
			}
			_, err := test.Execute(create.NewCreateCmd(f), tc.args, out)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
			assert.False(t, called, "invalid input must be rejected before creating a client")
		})
	}
}
