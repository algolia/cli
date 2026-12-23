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

	"github.com/algolia/cli/pkg/cmd/providers/create"
	"github.com/algolia/cli/pkg/httpmock"
	"github.com/algolia/cli/test"
)

const createdProviderBody = `{
  "id": "22222222-2222-4222-8222-222222222222",
  "name": "anthropic-prod",
  "providerName": "anthropic",
  "input": {"apiKey": "sk-test"},
  "createdAt": "2026-01-01T00:00:00Z",
  "updatedAt": "2026-01-01T00:00:00Z"
}`

func TestCreateProvider_FromJSON(t *testing.T) {
	r := &httpmock.Registry{}
	var gotBody []byte
	r.Register(
		httpmock.REST("POST", "agent-studio/1/providers"),
		func(req *http.Request) (*http.Response, error) {
			gotBody, _ = io.ReadAll(req.Body)
			return httpmock.StringResponse(createdProviderBody)(req)
		},
	)

	f, out := test.NewFactory(false, r, nil, "")
	cmd := create.NewCreateCmd(f)
	_, err := test.Execute(
		cmd,
		`--json '{"name":"anthropic-prod","providerName":"anthropic","input":{"apiKey":"sk-test"}}'`,
		out,
	)
	require.NoError(t, err)

	assert.JSONEq(t, createdProviderBody, strings.TrimSpace(out.String()))
	assert.JSONEq(
		t,
		`{"name":"anthropic-prod","providerName":"anthropic","input":{"apiKey":"sk-test"}}`,
		string(gotBody),
	)
	r.Verify(t)
}

func TestCreateProvider_ProviderInputs(t *testing.T) {
	tests := []struct {
		name     string
		payload  string
		wantBody string
	}{
		{
			name:     "anthropic-with-workspace",
			payload:  `{"name":"anthropic-prod","providerName":"anthropic","input":{"apiKey":"sk-test","workspaceId":"ws-1"}}`,
			wantBody: `{"name":"anthropic-prod","providerName":"anthropic","input":{"apiKey":"sk-test","workspaceId":"ws-1"}}`,
		},
		{
			name:     "azure-openai",
			payload:  `{"name":"azure-prod","providerName":"azure_openai","input":{"apiKey":"az-key","azureEndpoint":"https://my.openai.azure.com","azureDeployment":"gpt-4o"}}`,
			wantBody: `{"name":"azure-prod","providerName":"azure_openai","input":{"apiKey":"az-key","azureEndpoint":"https://my.openai.azure.com","azureDeployment":"gpt-4o"}}`,
		},
		{
			name:     "google-vertexai",
			payload:  `{"name":"vertex-prod","providerName":"google_vertexai","input":{"project":"my-proj","location":"us-central1","serviceAccountKey":{"type":"service_account","projectId":"my-proj","privateKey":"-----BEGIN PRIVATE KEY-----\nkey\n-----END PRIVATE KEY-----\n","clientEmail":"sa@my-proj.iam.gserviceaccount.com","tokenUri":"https://oauth2.googleapis.com/token"}}}`,
			wantBody: `{"name":"vertex-prod","providerName":"google_vertexai","input":{"project":"my-proj","location":"us-central1","serviceAccountKey":{"type":"service_account","projectId":"my-proj","privateKey":"-----BEGIN PRIVATE KEY-----\nkey\n-----END PRIVATE KEY-----\n","clientEmail":"sa@my-proj.iam.gserviceaccount.com","tokenUri":"https://oauth2.googleapis.com/token"}}}`,
		},
		{
			name:     "algolia-managed-llm",
			payload:  `{"name":"managed-prod","providerName":"algolia_managed_llm","input":{}}`,
			wantBody: `{"name":"managed-prod","providerName":"algolia_managed_llm","input":{}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &httpmock.Registry{}
			var gotBody []byte
			r.Register(
				httpmock.REST("POST", "agent-studio/1/providers"),
				func(req *http.Request) (*http.Response, error) {
					gotBody, _ = io.ReadAll(req.Body)
					return httpmock.StringResponse(createdProviderBody)(req)
				},
			)

			f, out := test.NewFactory(false, r, nil, "")
			cmd := create.NewCreateCmd(f)
			_, err := test.Execute(cmd, "--json '"+tt.payload+"'", out)
			require.NoError(t, err)

			assert.JSONEq(t, tt.wantBody, string(gotBody))
			r.Verify(t)
		})
	}
}

func TestCreateProvider_FromFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "provider.json")
	require.NoError(
		t,
		os.WriteFile(
			path,
			[]byte(
				`{"name":"anthropic-prod","providerName":"anthropic","input":{"apiKey":"sk-test"}}`,
			),
			0o600,
		),
	)

	r := &httpmock.Registry{}
	var gotBody []byte
	r.Register(
		httpmock.REST("POST", "agent-studio/1/providers"),
		func(req *http.Request) (*http.Response, error) {
			gotBody, _ = io.ReadAll(req.Body)
			return httpmock.StringResponse(createdProviderBody)(req)
		},
	)

	f, out := test.NewFactory(false, r, nil, "")
	cmd := create.NewCreateCmd(f)
	_, err := test.Execute(cmd, "--file "+path, out)
	require.NoError(t, err)

	assert.JSONEq(t, createdProviderBody, strings.TrimSpace(out.String()))
	assert.JSONEq(
		t,
		`{"name":"anthropic-prod","providerName":"anthropic","input":{"apiKey":"sk-test"}}`,
		string(gotBody),
	)
	r.Verify(t)
}

func TestCreateProvider_FromStdin(t *testing.T) {
	r := &httpmock.Registry{}
	var gotBody []byte
	r.Register(
		httpmock.REST("POST", "agent-studio/1/providers"),
		func(req *http.Request) (*http.Response, error) {
			gotBody, _ = io.ReadAll(req.Body)
			return httpmock.StringResponse(createdProviderBody)(req)
		},
	)

	f, out := test.NewFactory(
		false,
		r,
		nil,
		`{"name":"anthropic-prod","providerName":"anthropic","input":{"apiKey":"sk-test"}}`,
	)
	cmd := create.NewCreateCmd(f)
	_, err := test.Execute(cmd, "--file -", out)
	require.NoError(t, err)

	assert.JSONEq(t, createdProviderBody, strings.TrimSpace(out.String()))
	assert.JSONEq(
		t,
		`{"name":"anthropic-prod","providerName":"anthropic","input":{"apiKey":"sk-test"}}`,
		string(gotBody),
	)
	r.Verify(t)
}

func TestCreateProvider_MissingJSON(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	cmd := create.NewCreateCmd(f)
	_, err := test.Execute(cmd, "", out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "`--json` or `--file` is required")
}

func TestCreateProvider_JSONAndFileConflict(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	cmd := create.NewCreateCmd(f)
	_, err := test.Execute(cmd, `--json '{"name":"x"}' --file provider.json`, out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--json cannot be combined with --file")
}

func TestCreateProvider_InvalidJSON(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	cmd := create.NewCreateCmd(f)
	_, err := test.Execute(cmd, "--json not-json", out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "parsing provider JSON")
}

func TestCreateProvider_MissingName(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	cmd := create.NewCreateCmd(f)
	_, err := test.Execute(
		cmd,
		`--json '{"providerName":"anthropic","input":{"apiKey":"sk-test"}}'`,
		out,
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "requires `name` and a valid `providerName`")
}

func TestCreateProvider_MissingInput(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	cmd := create.NewCreateCmd(f)
	_, err := test.Execute(
		cmd,
		`--json '{"name":"anthropic-prod","providerName":"anthropic"}'`,
		out,
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "requires `input`")
}
