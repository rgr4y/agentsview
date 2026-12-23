package promptset

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.kenn.io/agentsview/internal/testutil"
)

func TestLoadMissingStoreUsesDefaults(t *testing.T) {
	store := Open(testutil.PrivateTempDir(t))
	set := store.Load()
	assert.True(t, set.Health().Healthy)
	assert.False(t, set.HasOverrides())
	assert.Equal(t, Default(IDAgentAnalysis), set.Text(IDAgentAnalysis))
	assert.Empty(t, set.Hash())
}

func TestSetAndLoadOverride(t *testing.T) {
	dir := testutil.PrivateTempDir(t)
	store := Open(dir)
	require.NoError(t, store.Set(IDAgentAnalysis, "Custom analysis instruction.\n"))

	set := store.Load()
	require.True(t, set.Health().Healthy)
	assert.Equal(t, "Custom analysis instruction.\n", set.Text(IDAgentAnalysis))
	assert.Equal(t, Default(IDDailyActivity), set.Text(IDDailyActivity))
	assert.True(t, set.HasOverrides())
	assert.NotEmpty(t, set.Hash())

	if runtime.GOOS != "windows" {
		info, err := os.Stat(filepath.Join(dir, "prompts"))
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0o700), info.Mode().Perm())
		for _, name := range []string{"store.json", "store.key"} {
			file, err := os.Stat(filepath.Join(dir, "prompts", name))
			require.NoError(t, err)
			assert.Equal(t, os.FileMode(0o600), file.Mode().Perm(), name)
		}
	}
}

func TestTamperedStoreFallsBackToDefaults(t *testing.T) {
	dir := testutil.PrivateTempDir(t)
	store := Open(dir)
	require.NoError(t, store.Set(IDDailyActivity, "Tamper me later.\n"))

	path := filepath.Join(dir, "prompts", "store.json")
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	var env envelope
	require.NoError(t, json.Unmarshal(raw, &env))
	override := env.Overrides[IDDailyActivity]
	override.Text = "Injected override that must never be used.\n"
	env.Overrides[IDDailyActivity] = override
	edited, err := json.Marshal(env)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, edited, 0o600))

	set := store.Load()
	assert.False(t, set.Health().Healthy)
	assert.Contains(t, set.Health().Warning, "MAC")
	assert.Equal(t, Default(IDDailyActivity), set.Text(IDDailyActivity))
	assert.False(t, set.HasOverrides())
}

func TestWrongMACFallsBackToDefaults(t *testing.T) {
	dir := testutil.PrivateTempDir(t)
	store := Open(dir)
	require.NoError(t, store.Set(IDDailyActivity, "Keep compiled text.\n"))

	path := filepath.Join(dir, "prompts", "store.json")
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	var env envelope
	require.NoError(t, json.Unmarshal(raw, &env))
	env.MAC = "00" + env.MAC[2:]
	edited, err := json.Marshal(env)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, edited, 0o600))

	set := store.Load()
	assert.False(t, set.Health().Healthy)
	assert.Equal(t, Default(IDDailyActivity), set.Text(IDDailyActivity))
}

func TestMissingKeyFallsBackToDefaults(t *testing.T) {
	dir := testutil.PrivateTempDir(t)
	store := Open(dir)
	require.NoError(t, store.Set(IDDailyActivity, "Needs the key.\n"))
	require.NoError(t, os.Remove(filepath.Join(dir, "prompts", "store.key")))

	set := store.Load()
	assert.False(t, set.Health().Healthy)
	assert.Contains(t, set.Health().Warning, "key")
	assert.Equal(t, Default(IDDailyActivity), set.Text(IDDailyActivity))
}

func TestGroupReadableKeyFallsBackToDefaults(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix mode bits are not the Windows private-file check")
	}
	dir := testutil.PrivateTempDir(t)
	store := Open(dir)
	require.NoError(t, store.Set(IDDailyActivity, "Needs a private key.\n"))
	require.NoError(t, os.Chmod(filepath.Join(dir, "prompts", "store.key"), 0o640))

	set := store.Load()
	assert.False(t, set.Health().Healthy)
	assert.Equal(t, Default(IDDailyActivity), set.Text(IDDailyActivity))
}

func TestUnknownOverrideIDIsIgnored(t *testing.T) {
	dir := testutil.PrivateTempDir(t)
	store := Open(dir)
	require.NoError(t, store.Set(IDDailyActivity, "Known override.\n"))

	path := filepath.Join(dir, "prompts", "store.json")
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	var env envelope
	require.NoError(t, json.Unmarshal(raw, &env))
	env.Overrides["future.unknown.prompt"] = Override{
		Text:              "Should be ignored.\n",
		BasedOnShippedRev: "deadbeef",
		UpdatedAt:         env.UpdatedAt,
	}
	key, err := store.readKey()
	require.NoError(t, err)
	mac, err := signMAC(env, key)
	require.NoError(t, err)
	env.MAC = mac
	sealed, err := json.Marshal(env)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, sealed, 0o600))

	set := store.Load()
	require.True(t, set.Health().Healthy)
	assert.Equal(t, "Known override.\n", set.Text(IDDailyActivity))
	assert.Equal(t, []string{"future.unknown.prompt"}, set.Health().UnknownIDs)
}

func TestNewerSchemaFallsBackAndLeavesFile(t *testing.T) {
	dir := testutil.PrivateTempDir(t)
	store := Open(dir)
	require.NoError(t, store.Set(IDDailyActivity, "Keep this file.\n"))
	path := filepath.Join(dir, "prompts", "store.json")
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	var env envelope
	require.NoError(t, json.Unmarshal(raw, &env))
	env.SchemaVersion = SchemaVersion + 1
	edited, err := json.Marshal(env)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, edited, 0o600))

	set := store.Load()
	assert.False(t, set.Health().Healthy)
	assert.Contains(t, set.Health().Warning, "newer")
	assert.Equal(t, Default(IDDailyActivity), set.Text(IDDailyActivity))

	after, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, edited, after)
}

func TestUpgradeKeepsExistingOverrides(t *testing.T) {
	dir := testutil.PrivateTempDir(t)
	store := Open(dir)
	require.NoError(t, store.Set(CannedTitleID("prompt_maturity_review"), "Custom maturity title"))

	set := store.Load()
	require.True(t, set.Health().Healthy)
	assert.Equal(t, "Custom maturity title", set.Text(CannedTitleID("prompt_maturity_review")))
	assert.Equal(t, Default(CannedFocusID("friction_review")), set.Text(CannedFocusID("friction_review")))
}

func TestRejectsLockedUnknownEmptyAndOversize(t *testing.T) {
	store := Open(testutil.PrivateTempDir(t))
	require.ErrorContains(t, store.Set("canned.schema", "override"), "locked")
	require.ErrorContains(t, store.Set("not.a.prompt", "override"), "unknown")
	require.ErrorContains(t, store.Set(IDDailyActivity, "   "), "empty")
	require.ErrorContains(t, store.Set(IDDailyActivity, string(make([]rune, MaxTextRunes+1))), "exceeds")
}

func TestHistoryRestoreAndReset(t *testing.T) {
	dir := testutil.PrivateTempDir(t)
	store := Open(dir)
	require.NoError(t, store.Set(IDDailyActivity, "First override.\n"))
	require.NoError(t, store.Set(IDDailyActivity, "Second override.\n"))

	require.NoError(t, store.Reset(IDDailyActivity))
	set := store.Load()
	require.True(t, set.Health().Healthy)
	assert.Equal(t, Default(IDDailyActivity), set.Text(IDDailyActivity))

	history, err := store.History()
	require.NoError(t, err)
	require.NotEmpty(t, history)

	require.NoError(t, store.Restore(history[0].Name))
	restored := store.Load()
	require.True(t, restored.Health().Healthy)
	assert.Equal(t, "Second override.\n", restored.Text(IDDailyActivity))
}
