package factory

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/algolia/algoliasearch-client-go/v4/algolia/transport"

	"github.com/algolia/cli/pkg/cmdutil"
)

type agentStudioRequester struct {
	target *url.URL
	next   transport.Requester
	apiKey string
}

type agentStudioHTTPClient struct{ client *http.Client }

func (r agentStudioHTTPClient) Request(req *http.Request, _, _ time.Duration) (*http.Response, error) {
	return r.client.Do(req)
}

func newAgentStudioRequester(target *url.URL, apiKey string) agentStudioRequester {
	client := transport.DefaultHTTPClient(nil)
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
	return agentStudioRequester{target: target, next: agentStudioHTTPClient{client: client}, apiKey: apiKey}
}

func (r agentStudioRequester) Request(req *http.Request, timeout, connectTimeout time.Duration) (*http.Response, error) {
	if !strings.HasPrefix(req.URL.Path, "/agent-studio/") {
		return nil, fmt.Errorf("unexpected Agent Studio API path")
	}
	clone := req.Clone(req.Context())
	clone.URL.Scheme = r.target.Scheme
	clone.URL.Host = r.target.Host
	clone.URL.Path = strings.TrimRight(r.target.Path, "/") + strings.TrimPrefix(req.URL.Path, "/agent-studio")
	clone.URL.RawPath = strings.TrimRight(r.target.EscapedPath(), "/") +
		strings.TrimPrefix(req.URL.EscapedPath(), "/agent-studio")
	clone.Host = r.target.Host
	res, err := r.next.Request(clone, timeout, connectTimeout)
	if err != nil {
		return res, r.redact(err)
	}
	if res != nil && res.StatusCode >= 300 && res.Body != nil {
		body, readErr := io.ReadAll(io.LimitReader(res.Body, maxAgentStudioErrorBody))
		closeErr := res.Body.Close()
		if readErr != nil {
			return nil, r.redact(readErr)
		}
		if closeErr != nil {
			return nil, r.redact(closeErr)
		}
		redacted := cmdutil.RedactCredential(string(body), r.apiKey)
		res.Body = io.NopCloser(bytes.NewBufferString(redacted))
		res.ContentLength = int64(len(redacted))
		if res.Header != nil {
			res.Header.Set("Content-Length", strconv.Itoa(len(redacted)))
		}
	}
	return res, nil
}

const maxAgentStudioErrorBody = 1 << 20

// redactedError hides the API key in the message but keeps the original error
// in the chain, so the SDK's errors.As/errors.Is checks for timeouts and
// cancellation still work.
type redactedError struct {
	msg string
	err error
}

func (e redactedError) Error() string { return e.msg }
func (e redactedError) Unwrap() error { return e.err }

func (r agentStudioRequester) redact(err error) error {
	return redactedError{msg: cmdutil.RedactCredential(err.Error(), r.apiKey), err: err}
}
