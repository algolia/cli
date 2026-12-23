package internal

import (
	"strconv"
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
}

type indexAttrs struct {
	all        []string
	facets     []string
	filterable []string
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

	return func(path, jsonName string, scope map[string]string) []string {
		switch {
		case jsonName == "key":
			return []string{"my-injected-group-1"}
		case jsonName == "sortBy":
			return sortLabels()
		case jsonName == "filters":
			return filterTemplates(attributes(scopeIndex(path, scope)).filterable)
		case jsonName == "facets":
			return attributes(scopeIndex(path, scope)).facets
		case indexFields[jsonName]:
			return indices()
		case attributeFields[jsonName]:
			return attributes(scopeIndex(path, scope)).all
		}
		return nil
	}
}

func scopeIndex(path string, scope map[string]string) string {
	if strings.Contains(path, ".recommend.") && scope["indexName"] != "" {
		return scope["indexName"]
	}
	if idx := scope["index"]; idx != "" {
		return idx
	}
	return scope["indexName"]
}

func filterTemplates(facets []string) []string {
	if len(facets) == 0 {
		return nil
	}
	out := make([]string, len(facets))
	for i, a := range facets {
		if strings.ContainsAny(a, " \t\":") {
			out[i] = strconv.Quote(a) + ":"
		} else {
			out[i] = a + ":"
		}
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

func indexAttributes(searchClient func() (*search.APIClient, error)) func(string) indexAttrs {
	if searchClient == nil {
		return func(string) indexAttrs { return indexAttrs{} }
	}
	var mu sync.Mutex
	cache := map[string]indexAttrs{}
	return func(index string) indexAttrs {
		if index == "" {
			return indexAttrs{}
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

func fetchAttributes(searchClient func() (*search.APIClient, error), index string) indexAttrs {
	client, err := searchClient()
	if err != nil {
		return indexAttrs{}
	}
	settings, err := client.GetSettings(client.NewApiGetSettingsRequest(index))
	if err != nil {
		return indexAttrs{}
	}
	filterable := parseAttributeList(settings.AttributesForFaceting)
	var facetEntries []string
	for _, entry := range settings.AttributesForFaceting {
		if !strings.Contains(entry, "filterOnly(") {
			facetEntries = append(facetEntries, entry)
		}
	}
	facets := parseAttributeList(facetEntries)
	all := parseAttributeList(append(append([]string(nil), settings.SearchableAttributes...), settings.AttributesForFaceting...))
	return indexAttrs{all: all, facets: facets, filterable: filterable}
}

// parseAttributeList unwraps nested Algolia modifiers and splits comma-grouped attributes.
func parseAttributeList(raw []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, entry := range raw {
		for _, part := range strings.Split(unwrapModifiers(entry), ",") {
			name := unwrapModifiers(part)
			if name != "" && !seen[name] {
				seen[name] = true
				out = append(out, name)
			}
		}
	}
	return out
}

func unwrapModifiers(s string) string {
	s = strings.TrimSpace(s)
	for {
		open := strings.IndexByte(s, '(')
		if open == -1 || !strings.HasSuffix(s, ")") {
			return s
		}
		s = strings.TrimSpace(s[open+1 : len(s)-1])
	}
}
