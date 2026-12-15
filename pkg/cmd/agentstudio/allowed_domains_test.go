package agentstudio_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/algolia/cli/pkg/cmd/agentstudio"
	"github.com/algolia/cli/pkg/httpmock"
	"github.com/algolia/cli/test"
)

func TestAllowedDomainsCommandsAreRegistered(t *testing.T) {
	f, _ := test.NewFactory(false, &httpmock.Registry{}, nil, "")
	root := agentstudio.NewAgentStudioCmd(f)
	for _, name := range []string{"list", "get"} {
		cmd, _, err := root.Find([]string{"allowed-domains", name})
		require.NoError(t, err)
		assert.Equal(t, name, cmd.Name())
		assert.Equal(t, "editSettings", cmd.Annotations["acls"])
	}
}
