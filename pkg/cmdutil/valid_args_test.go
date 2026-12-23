package cmdutil

import (
	"testing"

	"github.com/algolia/algoliasearch-client-go/v4/algolia/composition"
	"github.com/algolia/algoliasearch-client-go/v4/algolia/transport"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/algolia/cli/pkg/httpmock"
)

func TestCompositionCompletions(t *testing.T) {
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("GET", "1/compositions"),
		httpmock.StringResponse(`{"items":[{"objectID":"c1"},{"objectID":"c2"}],"nbPages":1}`))
	r.Register(httpmock.REST("GET", "1/compositions"),
		httpmock.StringResponse(`{"items":[{"objectID":"c1"},{"objectID":"c2"}],"nbPages":1}`))
	r.Register(httpmock.REST("POST", "1/compositions/c1/rules/search"),
		httpmock.StringResponse(`{"hits":[{"objectID":"r1"},{"objectID":"r2"}],"nbHits":3,"page":0,"nbPages":2}`))
	r.Register(httpmock.REST("POST", "1/compositions/c1/rules/search"),
		httpmock.StringResponse(`{"hits":[{"objectID":"r3"}],"nbHits":3,"page":1,"nbPages":2}`))

	clientF := func() (*composition.APIClient, error) {
		return composition.NewClientWithConfig(composition.CompositionConfiguration{
			Configuration: transport.Configuration{AppID: "default", ApiKey: "default", Requester: r},
		})
	}

	compOnly := CompositionIDs(clientF)
	ids, dir := compOnly(nil, nil, "")
	assert.Equal(t, []string{"c1", "c2"}, ids)
	assert.Equal(t, cobra.ShellCompDirectiveNoFileComp, dir)
	ids, _ = compOnly(nil, []string{"c1"}, "")
	require.Nil(t, ids)

	compAndRule := CompositionAndRuleIDs(clientF)
	ids, _ = compAndRule(nil, nil, "")
	assert.Equal(t, []string{"c1", "c2"}, ids)
	ids, _ = compAndRule(nil, []string{"c1"}, "")
	assert.Equal(t, []string{"r1", "r2", "r3"}, ids)
	ids, _ = compAndRule(nil, []string{"c1", "r1"}, "")
	require.Nil(t, ids)
}
