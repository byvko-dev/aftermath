package common

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestComponentID(t *testing.T) {
	const submit ComponentID = "submit"
	custom := submit.With("kind", "id")
	require.Equal(t, "submit#kind#id", custom)
	require.True(t, submit.Matches(custom))
	require.True(t, submit.Matches(submit.With()))
	require.False(t, ComponentID("sub").Matches(custom))
	require.Equal(t, "kind", ComponentArg(custom, 0))
	require.Equal(t, "id", ComponentArg(custom, 1))
	require.Empty(t, ComponentArg(custom, 2))
	require.Empty(t, ComponentArg("submit", 0))
}
