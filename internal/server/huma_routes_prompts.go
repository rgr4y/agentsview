package server

import (
	"context"
	"net/http"

	"go.kenn.io/agentsview/internal/promptset"
)

type promptSettingsResponse struct {
	Health  promptset.Health     `json:"health"`
	Prompts []promptset.ListItem `json:"prompts"`
}

type promptSettingsUpdateRequest struct {
	ID       string   `json:"id,omitempty"`
	Text     *string  `json:"text,omitempty"`
	Reset    []string `json:"reset,omitempty"`
	ResetAll bool     `json:"reset_all,omitempty"`
}

type promptSettingsInput struct {
	Body promptSettingsUpdateRequest
}

func (s *Server) humaGetPromptSettings(
	_ context.Context,
	_ *emptyInput,
) (*jsonOutput[promptSettingsResponse], error) {
	set := s.promptSet()
	return &jsonOutput[promptSettingsResponse]{Body: promptSettingsResponse{
		Health:  set.Health(),
		Prompts: set.List(),
	}}, nil
}

func (s *Server) humaUpdatePromptSettings(
	_ context.Context,
	in *promptSettingsInput,
) (*jsonOutput[promptSettingsResponse], error) {
	if s.db.ReadOnly() {
		return nil, apiError(http.StatusNotImplemented,
			"prompt settings cannot be modified in read-only mode")
	}
	store := s.promptStore()
	switch {
	case in.Body.ResetAll:
		if err := store.Reset(""); err != nil {
			return nil, apiError(http.StatusBadRequest, err.Error())
		}
	case len(in.Body.Reset) > 0:
		for _, id := range in.Body.Reset {
			if err := store.Reset(id); err != nil {
				return nil, apiError(http.StatusBadRequest, err.Error())
			}
		}
	case in.Body.ID != "" && in.Body.Text != nil:
		if err := store.Set(in.Body.ID, *in.Body.Text); err != nil {
			return nil, apiError(http.StatusBadRequest, err.Error())
		}
	default:
		return nil, apiError(http.StatusBadRequest, "provide id and text, reset, or reset_all")
	}
	set := store.Load()
	return &jsonOutput[promptSettingsResponse]{Body: promptSettingsResponse{
		Health:  set.Health(),
		Prompts: set.List(),
	}}, nil
}
