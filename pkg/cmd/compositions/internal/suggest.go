package internal

import (
	"strings"
	"sync"

	"github.com/algolia/algoliasearch-client-go/v4/algolia/composition"
	"github.com/algolia/algoliasearch-client-go/v4/algolia/search"

	"github.com/algolia/cli/pkg/interactive"
)

var indexFields = map[string]bool{"index": true, "indexName": true, "sortingStrategy": true}

var attributeFields = map[string]bool{
	"attributesToRetrieve":             true,
	"restrictSearchableAttributes":     true,
	"attributesToHighlight":            true,
	"attributesToSnippet":              true,
	"disableExactOnAttributes":         true,
	"disableTypoToleranceOnAttributes": true,
	"facets":                           true,
}

// SuggestDeps supplies live API clients for CompositionSuggester. Nil clients disable dependent suggestions.
type SuggestDeps struct {
	Search        func() (*search.APIClient, error)
	Composition   func() (*composition.APIClient, error)
	CompositionID string
}

// CompositionSuggester completes composition fields from live indices, attributes, and sorting strategies.
func CompositionSuggester(deps SuggestDeps) interactive.SuggestFunc {
	indices := onceIndices(deps.Search)
	attributes := indexAttributes(deps.Search)
	sortLabels := onceSortLabels(deps.Composition, deps.CompositionID)

	return func(_, jsonName string, scope map[string]string) []string {
		switch {
		case jsonName == "key":
			return []string{"my-injected-group-1"}
		case jsonName == "sortBy":
			return sortLabels()
		case jsonName == "filters":
			return filterTemplates(attributes, scopeIndex(scope))
		case indexFields[jsonName]:
			return indices()
		case attributeFields[jsonName]:
			return attributes(scopeIndex(scope))
		}
		return nil
	}
}

func scopeIndex(scope map[string]string) string {
	if idx := scope["index"]; idx != "" {
		return idx
	}
	return scope["indexName"]
}

func filterTemplates(attributes func(string) []string, index string) []string {
	if index == "" {
		return nil
	}
	attrs := attributes(index)
	out := make([]string, len(attrs))
	for i, a := range attrs {
		out[i] = a + ":"
	}
	return out
}

func onceIndices(searchClient func() (*search.APIClient, error)) func() []string {
	if searchClient == nil {
		return func() []string { return nil }
	}
	load := sync.OnceValues(func() ([]string, error) {
		client, err := searchClient()
		if err != nil {
			return nil, err
		}
		res, err := client.ListIndices(client.NewApiListIndicesRequest())
		if err != nil {
			return nil, err
		}
		names := make([]string, len(res.Items))
		for i, idx := range res.Items {
			names[i] = idx.Name
		}
		return names, nil
	})
	return func() []string { names, _ := load(); return names }
}

func indexAttributes(searchClient func() (*search.APIClient, error)) func(string) []string {
	if searchClient == nil {
		return func(string) []string { return nil }
	}
	var mu sync.Mutex
	cache := map[string][]string{}
	return func(index string) []string {
		if index == "" {
			return nil
		}
		mu.Lock()
		defer mu.Unlock()
		if cached, ok := cache[index]; ok {
			return cached
		}
		attrs := fetchAttributes(searchClient, index)
		cache[index] = attrs
		return attrs
	}
}

func onceSortLabels(compositionClient func() (*composition.APIClient, error), compositionID string) func() []string {
	if compositionClient == nil || compositionID == "" {
		return func() []string { return nil }
	}
	load := sync.OnceValues(func() ([]string, error) {
		client, err := compositionClient()
		if err != nil {
			return nil, err
		}
		comp, err := client.GetComposition(client.NewApiGetCompositionRequest(compositionID))
		if err != nil || comp.SortingStrategy == nil {
			return nil, err
		}
		labels := make([]string, 0, len(*comp.SortingStrategy))
		for label := range *comp.SortingStrategy {
			labels = append(labels, label)
		}
		return labels, nil
	})
	return func() []string { labels, _ := load(); return labels }
}

func fetchAttributes(searchClient func() (*search.APIClient, error), index string) []string {
	client, err := searchClient()
	if err != nil {
		return nil
	}
	settings, err := client.GetSettings(client.NewApiGetSettingsRequest(index))
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var attrs []string
	for _, list := range [][]string{settings.SearchableAttributes, settings.AttributesForFaceting} {
		for _, a := range list {
			name := bareAttribute(a)
			if name != "" && !seen[name] {
				seen[name] = true
				attrs = append(attrs, name)
			}
		}
	}
	return attrs
}

// bareAttribute strips Algolia attribute modifiers such as unordered(name) or filterOnly(brand).
func bareAttribute(a string) string {
	if open := strings.IndexByte(a, '('); open != -1 {
		if close := strings.IndexByte(a[open:], ')'); close != -1 {
			return strings.TrimSpace(a[open+1 : open+close])
		}
	}
	return strings.TrimSpace(a)
}
