package cmdutil

import (
	"fmt"

	"github.com/algolia/algoliasearch-client-go/v4/algolia/composition"
	"github.com/algolia/algoliasearch-client-go/v4/algolia/search"
	"github.com/algolia/cli/api/crawler"
	"github.com/spf13/cobra"
)

// IndexNames returns a function to list the index names from the given search client.
func IndexNames(
	clientF func() (*search.APIClient, error),
) func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		client, err := clientF()
		if err != nil {
			return nil, cobra.ShellCompDirectiveError
		}
		res, err := client.ListIndices(client.NewApiListIndicesRequest())
		if err != nil {
			return nil, cobra.ShellCompDirectiveError
		}

		names := make([]string, 0, len(res.Items))
		for _, index := range res.Items {
			names = append(names, index.Name)
		}
		return names, cobra.ShellCompDirectiveNoFileComp
	}
}

func completePositional(fetchers ...func(args []string) ([]string, error)) cobra.CompletionFunc {
	return func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
		if len(args) >= len(fetchers) {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		items, err := fetchers[len(args)](args)
		if err != nil {
			return nil, cobra.ShellCompDirectiveError
		}
		return items, cobra.ShellCompDirectiveNoFileComp
	}
}

const idListPageSize = int32(100)

// ListCompositionIDs fetches all composition object IDs across pages.
func ListCompositionIDs(clientF func() (*composition.APIClient, error)) ([]string, error) {
	client, err := clientF()
	if err != nil {
		return nil, err
	}
	var ids []string
	for page := int32(0); ; page++ {
		req := client.NewApiListCompositionsRequest().WithPage(page).WithHitsPerPage(idListPageSize)
		res, err := client.ListCompositions(req)
		if err != nil {
			return nil, err
		}
		for _, comp := range res.Items {
			ids = append(ids, comp.ObjectID)
		}
		if page+1 >= res.NbPages || len(res.Items) == 0 {
			return ids, nil
		}
	}
}

// ListRuleIDs fetches all rule object IDs for a composition across pages.
func ListRuleIDs(clientF func() (*composition.APIClient, error), compositionID string) ([]string, error) {
	client, err := clientF()
	if err != nil {
		return nil, err
	}
	var ids []string
	hitsPerPage := idListPageSize
	for page := int32(0); ; page++ {
		p := page
		params := &composition.SearchCompositionRulesParams{Page: &p, HitsPerPage: &hitsPerPage}
		req := client.NewApiSearchCompositionRulesRequest(compositionID).WithSearchCompositionRulesParams(params)
		res, err := client.SearchCompositionRules(req)
		if err != nil {
			return nil, err
		}
		for _, hit := range res.Hits {
			ids = append(ids, hit.ObjectID)
		}
		if page+1 >= res.NbPages || len(res.Hits) == 0 {
			return ids, nil
		}
	}
}

func compositionIDFetcher(clientF func() (*composition.APIClient, error)) func([]string) ([]string, error) {
	return func(_ []string) ([]string, error) {
		return ListCompositionIDs(clientF)
	}
}

func ruleIDFetcher(clientF func() (*composition.APIClient, error)) func([]string) ([]string, error) {
	return func(args []string) ([]string, error) {
		return ListRuleIDs(clientF, args[0])
	}
}

// CompositionIDs completes the composition ID for the first positional argument.
func CompositionIDs(clientF func() (*composition.APIClient, error)) cobra.CompletionFunc {
	return completePositional(compositionIDFetcher(clientF))
}

// CompositionAndRuleIDs completes the composition ID for arg 0 and its rule IDs for arg 1.
func CompositionAndRuleIDs(clientF func() (*composition.APIClient, error)) cobra.CompletionFunc {
	return completePositional(compositionIDFetcher(clientF), ruleIDFetcher(clientF))
}

// CrawlerIDs returns a function to list the crawler IDs from the given crawler client.
func CrawlerIDs(
	clientF func() (*crawler.Client, error),
) func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		client, err := clientF()
		if err != nil {
			return nil, cobra.ShellCompDirectiveError
		}
		items, err := client.ListAll("", "")
		if err != nil {
			return nil, cobra.ShellCompDirectiveError
		}

		names := make([]string, 0, len(items))
		for _, crawler := range items {
			names = append(names, fmt.Sprintf("%s\t%s", crawler.ID, crawler.Name))
		}
		return names, cobra.ShellCompDirectiveNoFileComp
	}
}
