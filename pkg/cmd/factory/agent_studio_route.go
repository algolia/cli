package factory

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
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
	clone.URL.RawPath = ""
	clone.Host = r.target.Host
	res, err := r.next.Request(clone, timeout, connectTimeout)
	if err != nil {
		return res, errors.New(cmdutil.RedactCredential(err.Error(), r.apiKey))
	}
	if res != nil && res.StatusCode >= 300 && res.Body != nil {
		body, readErr := io.ReadAll(res.Body)
		closeErr := res.Body.Close()
		if readErr != nil {
			return nil, errors.New(cmdutil.RedactCredential(readErr.Error(), r.apiKey))
		}
		if closeErr != nil {
			return nil, errors.New(cmdutil.RedactCredential(closeErr.Error(), r.apiKey))
		}
		res.Body = io.NopCloser(bytes.NewBufferString(cmdutil.RedactCredential(string(body), r.apiKey)))
	}
	return res, nil
}
