package update_test

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/algolia/cli/pkg/cmd/agents/update"
	"github.com/algolia/cli/pkg/httpmock"
	"github.com/algolia/cli/test"
)

const updatedAgentBody = `{
  "id": "agt_1",
  "name": "renamed-bot",
  "description": null,
  "status": "draft",
  "providerId": null,
  "instructions": "You are a helpful assistant.",
  "config": {},
  "createdAt": "2026-01-01T00:00:00Z",
  "updatedAt": "2026-01-01T00:00:00Z",
  "lastUsedAt": null
}`

func TestUpdateAgent_FromFlags(t *testing.T) {
	r := &httpmock.Registry{}
	var gotBody []byte
	r.Register(
		httpmock.REST("PATCH", "agent-studio/1/agents/agt_1"),
		func(req *http.Request) (*http.Response, error) {
			gotBody, _ = io.ReadAll(req.Body)
			return httpmock.StringResponse(updatedAgentBody)(req)
		},
	)

	f, out := test.NewFactory(false, r, nil, "")
	cmd := update.NewUpdateCmd(f)
	_, err := test.Execute(cmd, "agt_1 --name renamed-bot", out)
	require.NoError(t, err)

	assert.JSONEq(t, updatedAgentBody, strings.TrimSpace(out.String()))
	assert.JSONEq(t, `{"name":"renamed-bot"}`, string(gotBody))
	r.Verify(t)
}

func TestUpdateAgent_FromJSON(t *testing.T) {
	r := &httpmock.Registry{}
	var gotBody []byte
	r.Register(
		httpmock.REST("PATCH", "agent-studio/1/agents/agt_1"),
		func(req *http.Request) (*http.Response, error) {
			gotBody, _ = io.ReadAll(req.Body)
			return httpmock.StringResponse(updatedAgentBody)(req)
		},
	)

	f, out := test.NewFactory(false, r, nil, "")
	cmd := update.NewUpdateCmd(f)
	_, err := test.Execute(
		cmd,
		`agt_1 --json '{"name":"renamed-bot","instructions":"Be brief."}'`,
		out,
	)
	require.NoError(t, err)

	assert.JSONEq(t, updatedAgentBody, strings.TrimSpace(out.String()))
	assert.JSONEq(t, `{"name":"renamed-bot","instructions":"Be brief."}`, string(gotBody))
	r.Verify(t)
}

func TestUpdateAgent_MissingArg(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	cmd := update.NewUpdateCmd(f)
	_, err := test.Execute(cmd, "--name x", out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "agentstudio agents update requires a <agent-id> argument")
}

func TestUpdateAgent_FromFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "patch.json")
	require.NoError(
		t,
		os.WriteFile(path, []byte(`{"name":"renamed-bot","instructions":"Be brief."}`), 0o600),
	)

	r := &httpmock.Registry{}
	var gotBody []byte
	r.Register(
		httpmock.REST("PATCH", "agent-studio/1/agents/agt_1"),
		func(req *http.Request) (*http.Response, error) {
			gotBody, _ = io.ReadAll(req.Body)
			return httpmock.StringResponse(updatedAgentBody)(req)
		},
	)

	f, out := test.NewFactory(false, r, nil, "")
	cmd := update.NewUpdateCmd(f)
	_, err := test.Execute(cmd, "agt_1 --file "+path, out)
	require.NoError(t, err)

	assert.JSONEq(t, updatedAgentBody, strings.TrimSpace(out.String()))
	assert.JSONEq(t, `{"name":"renamed-bot","instructions":"Be brief."}`, string(gotBody))
	r.Verify(t)
}

func TestUpdateAgent_MissingInput(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	cmd := update.NewUpdateCmd(f)
	_, err := test.Execute(cmd, "agt_1", out)
	require.Error(t, err)
	assert.Contains(
		t,
		err.Error(),
		"`--json`, `--file`, or at least one of `--name` or `--instructions` is required",
	)
}

func TestUpdateAgent_JSONAndFlagsConflict(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	cmd := update.NewUpdateCmd(f)
	_, err := test.Execute(cmd, `agt_1 --json '{"name":"x"}' --name x`, out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot be combined with --name or --instructions")
}

func TestUpdateAgent_JSONAndFileConflict(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	cmd := update.NewUpdateCmd(f)
	_, err := test.Execute(cmd, `agt_1 --json '{"name":"x"}' --file patch.json`, out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--json cannot be combined with --file")
}

func TestUpdateAgent_InvalidJSON(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	cmd := update.NewUpdateCmd(f)
	_, err := test.Execute(cmd, "agt_1 --json not-json", out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "parsing agent JSON")
}

func TestUpdateAgent_EmptyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.json")
	require.NoError(t, os.WriteFile(path, []byte("  \n"), 0o600))

	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	cmd := update.NewUpdateCmd(f)
	_, err := test.Execute(cmd, "agt_1 --file "+path, out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "parsing agent JSON")
	r.Verify(t)
}

func TestUpdateAgent_EmptyStdin(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	cmd := update.NewUpdateCmd(f)
	_, err := test.Execute(cmd, "agt_1 --file -", out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "parsing agent JSON")
	r.Verify(t)
}

func TestUpdateAgent_PreservesPublicCompareToolFromStdin(t *testing.T) {
	payload := `{"tools":[{"type":"algolia_compare_products","name":"algolia_compare_products","description":"Compare products carefully"}]}`
	r := &httpmock.Registry{}
	var body []byte
	r.Register(httpmock.REST("PATCH", "agent-studio/1/agents/agt_1"), func(req *http.Request) (*http.Response, error) {
		body, _ = io.ReadAll(req.Body)
		return httpmock.StringResponse(updatedAgentBody)(req)
	})
	f, out := test.NewFactory(false, r, nil, payload)
	_, err := test.Execute(update.NewUpdateCmd(f), "agt_1 --file -", out)
	require.NoError(t, err)
	assert.JSONEq(t, payload, string(body))
	r.Verify(t)
}

func TestUpdateAgent_ToolsPresenceAndOtherFields(t *testing.T) {
	for _, tt := range []struct{ name, payload string }{
		{"omitted", `{"description":"other","config":{"temperature":0.7}}`},
		{"empty", `{"tools":[],"config":{"temperature":0.7}}`},
		{"null", `{"tools":null,"config":{"temperature":0.7}}`},
		{"mixed", `{"systemPrompt":"rules","tools":[{"type":"algolia_compare_products","name":"algolia_compare_products","description":"compare"},{"type":"client_side","name":"show","description":"display","inputSchema":{"type":"object","properties":{},"required":[]},"isTerminal":true}],"config":{"max_tokens":100}}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := &httpmock.Registry{}
			var body []byte
			r.Register(httpmock.REST("PATCH", "agent-studio/1/agents/agt_1"), func(req *http.Request) (*http.Response, error) {
				body, _ = io.ReadAll(req.Body)
				return httpmock.StringResponse(updatedAgentBody)(req)
			})
			f, out := test.NewFactory(false, r, nil, tt.payload)
			_, err := test.Execute(update.NewUpdateCmd(f), "agt_1 --file -", out)
			require.NoError(t, err)
			assert.JSONEq(t, tt.payload, string(body))
			r.Verify(t)
		})
	}
}

func TestUpdateAgent_RejectsInvalidToolsBeforeRequest(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, `{"tools":"invalid"}`)
	_, err := test.Execute(update.NewUpdateCmd(f), "agt_1 --file -", out)
	require.Error(t, err)
	assert.Empty(t, r.Requests)
}

func TestUpdateAgent_InvalidToolsDoesNotExposePayload(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, `{"tools":"sensitive-tool-secret"}`)
	_, err := test.Execute(update.NewUpdateCmd(f), "agt_1 --file -", out)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "sensitive-tool-secret")
	assert.NotContains(t, out.Stderr(), "sensitive-tool-secret")
	assert.Empty(t, r.Requests)
}

func TestUpdateAgent_PrintsUnmodeledToolFieldsFromResponse(t *testing.T) {
	const response = `{"id":"agt_1","name":"bot","instructions":"help","status":"draft","config":{},"createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z","tools":[{"type":"algolia_compare_products","name":"algolia_compare_products","description":"Compare selected products"}]}`
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("PATCH", "agent-studio/1/agents/agt_1"), httpmock.StringResponse(response))
	f, out := test.NewFactory(false, r, nil, "")
	_, err := test.Execute(update.NewUpdateCmd(f), `agt_1 --name bot -o jsonpath={.tools[0].description}`, out)
	require.NoError(t, err)
	assert.Equal(t, "Compare selected products", strings.TrimSpace(out.String()))
	r.Verify(t)
}
