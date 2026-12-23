package internal_test

import (
	"testing"

	"github.com/algolia/algoliasearch-client-go/v4/algolia/composition"
	"github.com/algolia/algoliasearch-client-go/v4/algolia/search"
	"github.com/algolia/algoliasearch-client-go/v4/algolia/transport"
	"github.com/stretchr/testify/assert"

	compinternal "github.com/algolia/cli/pkg/cmd/compositions/internal"
	"github.com/algolia/cli/pkg/httpmock"
)

func searchClientFor(r *httpmock.Registry) func() (*search.APIClient, error) {
	return func() (*search.APIClient, error) {
		return search.NewClientWithConfig(search.SearchConfiguration{
			Configuration: transport.Configuration{AppID: "default", ApiKey: "default", Requester: r},
		})
	}
}

func compositionClientFor(r *httpmock.Registry) func() (*composition.APIClient, error) {
	return func() (*composition.APIClient, error) {
		return composition.NewClientWithConfig(composition.CompositionConfiguration{
			Configuration: transport.Configuration{AppID: "default", ApiKey: "default", Requester: r},
		})
	}
}

func TestCompositionSuggester(t *testing.T) {
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("GET", "1/indexes"),
		httpmock.JSONResponse(search.ListIndicesResponse{Items: []search.FetchedIndex{{Name: "alpha"}, {Name: "beta"}}}))
	r.Register(httpmock.REST("GET", "1/indexes/alpha/settings"),
		httpmock.JSONResponse(search.SettingsResponse{
			SearchableAttributes:  []string{"title,alternative_title", "unordered(brand)"},
			AttributesForFaceting: []string{"afterDistinct(searchable(publisher))", "filterOnly(product type)"},
		}))
	r.Register(httpmock.REST("GET", "1/indexes/beta/settings"),
		httpmock.JSONResponse(search.SettingsResponse{
			AttributesForFaceting: []string{"color"},
		}))
	r.Register(httpmock.REST("GET", "1/compositions/my-comp"),
		httpmock.StringResponse(`{"objectID":"my-comp","sortingStrategy":{"Price (asc)":"idx_asc"}}`))

	suggest := compinternal.CompositionSuggester(compinternal.SuggestDeps{
		Search:        searchClientFor(r),
		Composition:   compositionClientFor(r),
		CompositionID: "my-comp",
	})

	assert.Equal(t, []string{"alpha", "beta"}, suggest("Composition.index", "index", nil))
	assert.Equal(t, []string{"alpha", "beta"}, suggest("Composition.sortingStrategy", "sortingStrategy", nil))
	assert.Equal(t, []string{"title", "alternative_title", "brand", "publisher", "product type"}, suggest("params.attributesToRetrieve", "attributesToRetrieve", map[string]string{"index": "alpha"}))
	assert.Equal(t, []string{"publisher"}, suggest("params.facets", "facets", map[string]string{"index": "alpha"}))
	assert.Equal(t, []string{"publisher:", `"product type":`}, suggest("params.filters", "filters", map[string]string{"index": "alpha"}))
	assert.Equal(t, []string{"color:"}, suggest("injectedItems[0].source.recommend.params.filters", "filters", map[string]string{"index": "alpha", "indexName": "beta"}))
	assert.Equal(t, []string{"Price (asc)"}, suggest("params.sortBy", "sortBy", nil))
	assert.Equal(t, []string{"my-injected-group-1"}, suggest("injectedItems[0].key", "key", nil))
	assert.Nil(t, suggest("params.filters", "filters", nil))
	assert.Nil(t, compinternal.CompositionSuggester(compinternal.SuggestDeps{})("Composition.index", "index", nil))
}
