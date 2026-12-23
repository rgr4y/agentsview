package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPromptsCLISetGetResetAndVerify(t *testing.T) {
	dir := testDataDir(t)

	_, err := executeCommand(newRootCommand(), "prompts", "set", "insight.agent_analysis", "--text", "CLI override.\n")
	require.NoError(t, err)

	got, err := executeCommand(newRootCommand(), "prompts", "get", "insight.agent_analysis")
	require.NoError(t, err)
	assert.Equal(t, "CLI override.\n", got)

	list, err := executeCommand(newRootCommand(), "prompts", "list")
	require.NoError(t, err)
	assert.Contains(t, list, "insight.agent_analysis\toverride")

	verify, err := executeCommand(newRootCommand(), "prompts", "verify")
	require.NoError(t, err)
	assert.Contains(t, verify, "healthy: 1 override")

	_, err = executeCommand(newRootCommand(), "prompts", "set", "canned.schema", "--text", "nope")
	require.Error(t, err)

	_, err = executeCommand(newRootCommand(), "prompts", "reset", "insight.agent_analysis")
	require.NoError(t, err)
	got, err = executeCommand(newRootCommand(), "prompts", "get", "insight.agent_analysis")
	require.NoError(t, err)
	assert.Contains(t, got, "You are analyzing AI agent sessions.")

	require.NoError(t, os.WriteFile(filepath.Join(dir, "prompts", "store.key"), []byte("short"), 0o600))
	_, err = executeCommand(newRootCommand(), "prompts", "verify")
	require.Error(t, err)
}
