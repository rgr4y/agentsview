package promptset

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"sort"
)

// Health describes whether stored overrides can be trusted.
type Health struct {
	Healthy        bool     `json:"healthy"`
	Warning        string   `json:"warning,omitempty"`
	SchemaVersion  int      `json:"schema_version"`
	OverrideCount  int      `json:"override_count"`
	DefaultChanged []string `json:"default_changed,omitempty"`
	UnknownIDs     []string `json:"unknown_ids,omitempty"`
}

// Override is one stored replacement for a compiled default.
type Override struct {
	Text              string `json:"text"`
	BasedOnShippedRev string `json:"based_on_shipped_rev"`
	UpdatedAt         string `json:"updated_at"`
}

// Set is the effective prompt text used to build Insights prompts.
type Set struct {
	texts     map[string]string
	overrides map[string]Override
	health    Health
}

// Defaults returns the compiled prompt set with no overrides.
func Defaults() Set {
	texts := make(map[string]string, len(catalog))
	for _, entry := range catalog {
		texts[entry.ID] = entry.Text
	}
	return Set{
		texts:     texts,
		overrides: map[string]Override{},
		health: Health{
			Healthy:       true,
			SchemaVersion: SchemaVersion,
		},
	}
}

// Text returns the effective prompt text for id.
func (s Set) Text(id string) string {
	if text, ok := s.texts[id]; ok {
		return text
	}
	return Default(id)
}

// Health returns the integrity status of the loaded store.
func (s Set) Health() Health {
	return s.health
}

// Overrides returns a copy of the verified overrides currently in effect.
func (s Set) Overrides() map[string]Override {
	out := make(map[string]Override, len(s.overrides))
	for id, override := range s.overrides {
		out[id] = override
	}
	return out
}

// HasOverrides reports whether any verified override is in effect.
func (s Set) HasOverrides() bool {
	return len(s.overrides) > 0
}

// Hash returns a digest of the effective prompt set when overrides exist.
// An empty string means the compiled defaults are in use, so existing
// canned cache keys stay valid.
func (s Set) Hash() string {
	if !s.HasOverrides() {
		return ""
	}
	ids := make([]string, 0, len(s.texts))
	for id := range s.texts {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	payload := make([][2]string, 0, len(ids))
	for _, id := range ids {
		payload = append(payload, [2]string{id, s.texts[id]})
	}
	data, err := json.Marshal(payload, json.Deterministic(true))
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func mergeOverrides(overrides map[string]Override) Set {
	set := Defaults()
	unknown := make([]string, 0)
	changed := make([]string, 0)
	for id, override := range overrides {
		if !Known(id) {
			unknown = append(unknown, id)
			continue
		}
		set.texts[id] = override.Text
		set.overrides[id] = override
		if override.BasedOnShippedRev != "" && override.BasedOnShippedRev != ShippedRev(id) {
			changed = append(changed, id)
		}
	}
	sort.Strings(unknown)
	sort.Strings(changed)
	set.health.OverrideCount = len(set.overrides)
	set.health.UnknownIDs = unknown
	set.health.DefaultChanged = changed
	return set
}
