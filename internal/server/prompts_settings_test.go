package server_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.kenn.io/agentsview/internal/config"
	"go.kenn.io/agentsview/internal/db"
	"go.kenn.io/agentsview/internal/promptset"
	"go.kenn.io/agentsview/internal/server"
)

func TestPromptSettingsGetPutAndReadOnly(t *testing.T) {
	te := setup(t)

	get := te.get(t, "/api/v1/settings/prompts")
	assertStatus(t, get, http.StatusOK)
	var listed struct {
		Health  promptset.Health     `json:"health"`
		Prompts []promptset.ListItem `json:"prompts"`
	}
	require.NoError(t, json.Unmarshal(get.Body.Bytes(), &listed))
	assert.True(t, listed.Health.Healthy)
	require.NotEmpty(t, listed.Prompts)

	body := `{"id":"insight.agent_analysis","text":"Custom analysis instruction.\n"}`
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/api/v1/settings/prompts", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	put := httptest.NewRecorder()
	te.handler.ServeHTTP(put, req)
	assertStatus(t, put, http.StatusOK)

	got := te.get(t, "/api/v1/settings/prompts")
	assertStatus(t, got, http.StatusOK)
	require.NoError(t, json.Unmarshal(got.Body.Bytes(), &listed))
	assert.Equal(t, 1, listed.Health.OverrideCount)
	found := false
	for _, item := range listed.Prompts {
		if item.ID == promptset.IDAgentAnalysis {
			found = true
			assert.Equal(t, "Custom analysis instruction.\n", item.Text)
			assert.True(t, item.Overridden)
		}
	}
	assert.True(t, found)

	locked := httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/api/v1/settings/prompts", bytes.NewBufferString(`{"id":"canned.schema","text":"nope"}`))
	locked.Header.Set("Content-Type", "application/json")
	lockedW := httptest.NewRecorder()
	te.handler.ServeHTTP(lockedW, locked)
	assertStatus(t, lockedW, http.StatusBadRequest)

	settings := te.get(t, "/api/v1/settings")
	assertStatus(t, settings, http.StatusOK)
	var settingsBody struct {
		PromptStore struct {
			Healthy       bool `json:"healthy"`
			OverrideCount int  `json:"override_count"`
		} `json:"prompt_store"`
	}
	require.NoError(t, json.Unmarshal(settings.Body.Bytes(), &settingsBody))
	assert.True(t, settingsBody.PromptStore.Healthy)
	assert.Equal(t, 1, settingsBody.PromptStore.OverrideCount)

	require.NoError(t, os.WriteFile(filepath.Join(te.dataDir, "prompts", "store.json"), []byte(`{"schema_version":1,"mac":"00"}`), 0o600))
	tampered := te.get(t, "/api/v1/settings")
	assertStatus(t, tampered, http.StatusOK)
	require.NoError(t, json.Unmarshal(tampered.Body.Bytes(), &settingsBody))
	assert.False(t, settingsBody.PromptStore.Healthy)
}

func TestPromptSettingsReadOnlyRejectsWrites(t *testing.T) {
	te := setup(t)
	dbPath := filepath.Join(te.dataDir, "test.db")
	require.NoError(t, te.db.Close())
	roDb, err := db.OpenReadOnly(t.Context(), dbPath)
	require.NoError(t, err)
	t.Cleanup(func() { _ = roDb.Close() })

	cfg := config.Config{Host: "127.0.0.1", Port: 0, DataDir: te.dataDir}
	roSrv := server.New(cfg, roDb, nil)
	handler := wrapTestHandler(cfg, roSrv.Handler())

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/api/v1/settings/prompts", bytes.NewBufferString(`{"id":"insight.agent_analysis","text":"blocked"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	assertStatus(t, w, http.StatusNotImplemented)
}
