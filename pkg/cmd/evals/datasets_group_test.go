package evals_test

import (
	"testing"

	"github.com/algolia/cli/pkg/cmd/evals"
	"github.com/algolia/cli/pkg/httpmock"
	"github.com/algolia/cli/test"
	"github.com/stretchr/testify/require"
)

func TestDatasetsGroupRegistered(t *testing.T) {
	f, _ := test.NewFactory(false, &httpmock.Registry{}, nil, "")
	cmd, _, err := evals.NewEvalsCmd(f).Find([]string{"datasets", "list-cases"})
	require.NoError(t, err)
	require.Equal(t, "list-cases", cmd.Name())
}
