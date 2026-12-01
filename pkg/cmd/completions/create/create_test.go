package create_test

import (
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/algolia/cli/pkg/cmd/completions/create"
	"github.com/algolia/cli/pkg/httpmock"
	"github.com/algolia/cli/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const path = "agent-studio/1/agents/11111111-1111-4111-8111-111111111111/completions"

func TestCreateCompletionNonStreaming(t *testing.T) {
	const response = `{"id":"message-1","role":"assistant","content":"Hello","customCounter":9007199254740993,"toolInvocations":[{"state":"approval-requested","toolCallId":"call-1"}]}`
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("POST", path), httpmock.StringResponse(response))
	f, out := test.NewFactory(false, r, nil, "")
	_, err := test.Execute(create.NewCreateCmd(f), `11111111-1111-4111-8111-111111111111 "Hello, agent"`, out)
	require.NoError(t, err)
	r.Verify(t)
	require.Len(t, r.Requests, 1)
	q := r.Requests[0].URL.Query()
	assert.Equal(t, "false", q.Get("stream"))
	assert.Equal(t, "ai-sdk-4", q.Get("compatibilityMode"))
	body, err := io.ReadAll(r.Requests[0].Body)
	require.NoError(t, err)
	var actual map[string]any
	require.NoError(t, json.Unmarshal(body, &actual))
	assert.Equal(t, []any{map[string]any{"role": "user", "content": "Hello, agent"}}, actual["messages"])
	assert.JSONEq(t, response, strings.TrimSpace(out.String()))
	assert.Contains(t, out.String(), `"customCounter":9007199254740993`)
}

func TestCreateCompletionInputErrors(t *testing.T) {
	for _, args := range []string{"", "agent-id", `agent-id ""`} {
		t.Run(args, func(t *testing.T) {
			r := &httpmock.Registry{}
			f, out := test.NewFactory(false, r, nil, "")
			_, err := test.Execute(create.NewCreateCmd(f), args, out)
			require.Error(t, err)
			assert.Empty(t, r.Requests)
		})
	}
}

func TestCreateCompletionAPIError(t *testing.T) {
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("POST", path), httpmock.ErrorResponseWithBody(map[string]string{"message": "completion unavailable"}))
	f, out := test.NewFactory(false, r, nil, "")
	_, err := test.Execute(create.NewCreateCmd(f), `11111111-1111-4111-8111-111111111111 hello`, out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "completion unavailable")
	assert.Empty(t, out.String())
	r.Verify(t)
}

func TestCreateCompletionRedactsCredentialsInErrors(t *testing.T) {
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("POST", path), httpmock.ErrorResponseWithBody(map[string]string{"message": "invalid api-secret"}))
	f, out := test.NewFactory(false, r, nil, "")
	f.Config.Profile().APIKey = "api-secret"
	_, err := test.Execute(create.NewCreateCmd(f), `11111111-1111-4111-8111-111111111111 hello`, out)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "api-secret")
	assert.Empty(t, out.String())
}

func TestCreateCompletionRejectsInvalidJSON(t *testing.T) {
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("POST", path), httpmock.StringResponse("not JSON"))
	f, out := test.NewFactory(false, r, nil, "")
	_, err := test.Execute(create.NewCreateCmd(f), `11111111-1111-4111-8111-111111111111 hello`, out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid JSON")
	assert.Empty(t, out.String())
}
