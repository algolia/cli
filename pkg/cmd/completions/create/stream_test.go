package create_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/algolia/cli/pkg/cmd/completions/create"
	"github.com/algolia/cli/pkg/httpmock"
	"github.com/algolia/cli/test"
)

func TestCreateCompletionStreaming(t *testing.T) {
	const events = "data: {\"type\":\"start\",\"messageId\":\"m1\"}\n\ndata: {\"type\":\"text-delta\",\"delta\":\"hello\"}\n\ndata: {\"type\":\"data-tool-approval\",\"data\":{\"toolCallId\":\"call-1\",\"toolName\":\"demo\",\"args\":{}}}\n\ndata: {\"type\":\"finish\"}\n\ndata: [DONE]"
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("POST", path), func(req *http.Request) (*http.Response, error) {
		assert.Equal(t, "true", req.URL.Query().Get("stream"))
		assert.Equal(t, "ai-sdk-5", req.URL.Query().Get("compatibilityMode"))
		b, err := io.ReadAll(req.Body)
		require.NoError(t, err)
		assert.JSONEq(t, `{"messages":[{"role":"user","parts":[{"type":"text","text":"Hello"}]}]}`, string(b))
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": []string{"text/event-stream"}}, Request: req, Body: io.NopCloser(&fragmentedReader{data: []byte(events)})}, nil
	})
	f, out := test.NewFactory(false, r, nil, "")
	_, err := test.Execute(create.NewCreateCmd(f), `11111111-1111-4111-8111-111111111111 "Hello" --stream`, out)
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	require.Len(t, lines, 4)
	for _, line := range lines {
		assert.True(t, json.Valid([]byte(line)))
	}
	assert.JSONEq(t, `{"type":"start","messageId":"m1"}`, lines[0])
	assert.JSONEq(t, `{"type":"text-delta","delta":"hello"}`, lines[1])
	assert.JSONEq(t, `{"type":"data-tool-approval","data":{"toolCallId":"call-1","toolName":"demo","args":{}}}`, lines[2])
	assert.JSONEq(t, `{"type":"finish"}`, lines[3])
	r.Verify(t)
}

type fragmentedReader struct{ data []byte }

func (r *fragmentedReader) Read(p []byte) (int, error) {
	if len(r.data) == 0 {
		return 0, io.EOF
	}
	n := 1
	if n > len(p) {
		n = len(p)
	}
	copy(p, r.data[:n])
	r.data = r.data[n:]
	return n, nil
}

func TestCreateCompletionStreamingErrors(t *testing.T) {
	for _, tt := range []struct {
		name, body string
		want       string
	}{
		{"error event", "data: {\"type\":\"error\",\"errorText\":\"failed\"}\n\n", "failed"},
		{"truncated", "data: {\"type\":\"text-delta\",\"delta\":\"x\"}\n\n", "finish"},
		{"invalid json", "data: {broken}\n\n", "invalid"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := &httpmock.Registry{}
			r.Register(httpmock.REST("POST", path), httpmock.StringResponse(tt.body))
			f, out := test.NewFactory(false, r, nil, "")
			_, err := test.Execute(create.NewCreateCmd(f), `11111111-1111-4111-8111-111111111111 "Hello" --stream`, out)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.want)
			r.Verify(t)
		})
	}
}

func TestStreamingRejectsOutputFlagsBeforeRequest(t *testing.T) {
	for _, flag := range []string{"--output=json", "--template=abc", "--allow-missing-template-keys=false"} {
		t.Run(flag, func(t *testing.T) {
			r := &httpmock.Registry{}
			f, out := test.NewFactory(false, r, nil, "")
			_, err := test.Execute(create.NewCreateCmd(f), `11111111-1111-4111-8111-111111111111 "Hello" --stream `+flag, out)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "--stream cannot be combined")
			assert.Empty(t, r.Requests)
		})
	}
}

func TestStreamingRedactsAPIKeyInErrorEvent(t *testing.T) {
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("POST", path), httpmock.StringResponse("data: {\"type\":\"error\",\"errorText\":\"api-secret\"}\n\n"))
	f, out := test.NewFactory(false, r, nil, "")
	f.Config.Profile().APIKey = "api-secret"
	_, err := test.Execute(create.NewCreateCmd(f), `11111111-1111-4111-8111-111111111111 "Hello" --stream`, out)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "api-secret")
	assert.Empty(t, out.String())
	r.Verify(t)
}

func TestStreamingCancelledContextClosesBody(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	reader := &blockingBody{started: make(chan struct{}), closed: make(chan struct{})}
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("POST", path), func(req *http.Request) (*http.Response, error) {
		reader.ctx = req.Context()
		return &http.Response{StatusCode: 200, Header: http.Header{}, Request: req, Body: reader}, nil
	})
	f, out := test.NewFactory(false, r, nil, "")
	cmd := create.NewCreateCmd(f)
	cmd.SetContext(ctx)
	done := make(chan error, 1)
	go func() {
		_, err := test.Execute(cmd, `11111111-1111-4111-8111-111111111111 "Hello" --stream`, out)
		done <- err
	}()
	<-reader.started
	cancel()
	err := <-done
	require.Error(t, err)
	assert.ErrorIs(t, err, context.Canceled)
	select {
	case <-reader.closed:
	default:
		t.Fatal("response body not closed")
	}
	r.Verify(t)
}

type blockingBody struct {
	ctx     context.Context
	started chan struct{}
	closed  chan struct{}
}

func (r *blockingBody) Read([]byte) (int, error) {
	close(r.started)
	<-r.ctx.Done()
	return 0, r.ctx.Err()
}
func (r *blockingBody) Close() error { close(r.closed); return nil }

func TestStreamingPropagatesHTTPError(t *testing.T) {
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("POST", path), httpmock.ErrorResponseWithBody(map[string]string{"message": "access denied"}))
	f, out := test.NewFactory(false, r, nil, "")
	_, err := test.Execute(create.NewCreateCmd(f), `11111111-1111-4111-8111-111111111111 "Hello" --stream`, out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "access denied")
	assert.Empty(t, out.String())
	r.Verify(t)
}

func TestStreamingClosesBodyWhenOutputFails(t *testing.T) {
	reader := &closingBody{Reader: strings.NewReader("data: {\"type\":\"start\"}\n\n"), closed: make(chan struct{})}
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("POST", path), func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Header: http.Header{}, Request: req, Body: reader}, nil
	})
	f, out := test.NewFactory(false, r, nil, "")
	f.IOStreams.Out = brokenWriter{}
	_, err := test.Execute(create.NewCreateCmd(f), `11111111-1111-4111-8111-111111111111 "Hello" --stream`, out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "writing completion stream")
	select {
	case <-reader.closed:
	default:
		t.Fatal("response body not closed")
	}
	r.Verify(t)
}

type closingBody struct {
	io.Reader
	closed chan struct{}
}

func (r *closingBody) Close() error { close(r.closed); return nil }

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestStreamingRejectsShortOutputWrite(t *testing.T) {
	reader := &closingBody{Reader: strings.NewReader("data: {\"type\":\"start\"}\n\n"), closed: make(chan struct{})}
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("POST", path), func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Header: http.Header{}, Request: req, Body: reader}, nil
	})
	f, out := test.NewFactory(false, r, nil, "")
	f.IOStreams.Out = shortWriter{}
	_, err := test.Execute(create.NewCreateCmd(f), `11111111-1111-4111-8111-111111111111 "Hello" --stream`, out)
	require.ErrorIs(t, err, io.ErrShortWrite)
	select {
	case <-reader.closed:
	default:
		t.Fatal("response body not closed")
	}
	r.Verify(t)
}

type shortWriter struct{}

func (shortWriter) Write([]byte) (int, error) { return 0, nil }
