package promptset

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofrs/flock"
	"go.kenn.io/agentsview/internal/requestsign"
	"go.kenn.io/kit/atomicfile"
)

const (
	// SchemaVersion is the prompt-store envelope version written by this binary.
	SchemaVersion = 1
	// MaxTextRunes bounds one override body.
	MaxTextRunes = 8000
	storeFile    = "store.json"
	keyFile      = "store.key"
	historyDir   = "history"
	lockFile     = "store.lock"
	dirName      = "prompts"
	keyBytes     = 32
	maxStoreSize = 1 << 20
	maxKeySize   = 4096
)

type envelope struct {
	SchemaVersion int                 `json:"schema_version"`
	UpdatedAt     string              `json:"updated_at"`
	Overrides     map[string]Override `json:"overrides"`
	MAC           string              `json:"mac,omitempty"`
}

// HistoryEntry is one previously sealed envelope.
type HistoryEntry struct {
	Name      string `json:"name"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

// Store reads and writes the sealed prompt overrides under a data directory.
type Store struct {
	dataDir string
}

// Open returns a store rooted at dataDir/prompts.
func Open(dataDir string) *Store {
	return &Store{dataDir: dataDir}
}

// Dir returns the prompt-store directory.
func (s *Store) Dir() string {
	return filepath.Join(s.dataDir, dirName)
}

// Load returns the effective prompt set. On any integrity failure it falls
// back to compiled defaults, marks the store unhealthy, and logs loudly.
func (s *Store) Load() Set {
	if s == nil || strings.TrimSpace(s.dataDir) == "" {
		return Defaults()
	}
	set, err := s.load()
	if err != nil {
		log.Printf("prompt store unhealthy: %v; using compiled insight prompt defaults", err)
		fallback := Defaults()
		fallback.health = Health{
			Healthy:       false,
			Warning:       err.Error(),
			SchemaVersion: SchemaVersion,
		}
		return fallback
	}
	return set
}

func (s *Store) load() (Set, error) {
	path := filepath.Join(s.Dir(), storeFile)
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return Defaults(), nil
	} else if err != nil {
		return Set{}, fmt.Errorf("reading prompt store: %w", err)
	}

	raw, err := requestsign.ReadPrivateFile(path, maxStoreSize)
	if err != nil {
		return Set{}, fmt.Errorf("prompt store file is missing, unreadable, or not private: %w", err)
	}
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return Set{}, fmt.Errorf("prompt store is not valid JSON: %w", err)
	}
	if env.SchemaVersion > SchemaVersion {
		return Set{}, fmt.Errorf("prompt store schema_version %d is newer than this binary (%d); leaving the file untouched", env.SchemaVersion, SchemaVersion)
	}
	if env.SchemaVersion != SchemaVersion {
		return Set{}, fmt.Errorf("prompt store schema_version %d is not supported", env.SchemaVersion)
	}

	key, err := s.readKey()
	if err != nil {
		return Set{}, err
	}
	if err := verifyMAC(env, key); err != nil {
		return Set{}, err
	}
	if env.Overrides == nil {
		env.Overrides = map[string]Override{}
	}
	set := mergeOverrides(env.Overrides)
	set.health.Healthy = true
	set.health.SchemaVersion = env.SchemaVersion
	return set, nil
}

// Set replaces one overridable prompt and seals the store.
func (s *Store) Set(id, text string) error {
	if Locked(id) {
		return fmt.Errorf("prompt %q is locked and cannot be overridden", id)
	}
	if !Known(id) {
		return fmt.Errorf("unknown prompt id %q", id)
	}
	if strings.TrimSpace(text) == "" {
		return errors.New("prompt text is empty")
	}
	if utf8.RuneCountInString(text) > MaxTextRunes {
		return fmt.Errorf("prompt text exceeds %d characters", MaxTextRunes)
	}
	return s.update(func(overrides map[string]Override) error {
		overrides[id] = Override{
			Text:              text,
			BasedOnShippedRev: ShippedRev(id),
			UpdatedAt:         time.Now().UTC().Format(time.RFC3339Nano),
		}
		return nil
	})
}

// Reset removes one override, or every override when id is empty.
func (s *Store) Reset(id string) error {
	if id != "" {
		if Locked(id) {
			return fmt.Errorf("prompt %q is locked and cannot be overridden", id)
		}
		if !Known(id) {
			return fmt.Errorf("unknown prompt id %q", id)
		}
	}
	return s.update(func(overrides map[string]Override) error {
		if id == "" {
			for key := range overrides {
				delete(overrides, key)
			}
			return nil
		}
		delete(overrides, id)
		return nil
	})
}

// History lists previously sealed envelopes, newest first.
func (s *Store) History() ([]HistoryEntry, error) {
	dir := filepath.Join(s.Dir(), historyDir)
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]HistoryEntry, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		item := HistoryEntry{Name: entry.Name()}
		raw, err := requestsign.ReadPrivateFile(filepath.Join(dir, entry.Name()), maxStoreSize)
		if err == nil {
			var env envelope
			if json.Unmarshal(raw, &env) == nil {
				item.UpdatedAt = env.UpdatedAt
			}
		}
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name > out[j].Name })
	return out, nil
}

// Restore replaces the current store with a previously sealed history file.
func (s *Store) Restore(name string) error {
	if name == "" || strings.Contains(name, string(os.PathSeparator)) || strings.Contains(name, "..") {
		return errors.New("invalid history file name")
	}
	return s.withLock(func() error {
		if err := s.ensureDir(); err != nil {
			return err
		}
		raw, err := requestsign.ReadPrivateFile(filepath.Join(s.Dir(), historyDir, name), maxStoreSize)
		if err != nil {
			return fmt.Errorf("reading history file: %w", err)
		}
		var env envelope
		if err := json.Unmarshal(raw, &env); err != nil {
			return fmt.Errorf("history file is not valid JSON: %w", err)
		}
		key, err := s.readKey()
		if err != nil {
			return err
		}
		if err := verifyMAC(env, key); err != nil {
			return err
		}
		if env.SchemaVersion != SchemaVersion {
			return fmt.Errorf("history schema_version %d cannot be restored by this binary", env.SchemaVersion)
		}
		if err := s.archiveCurrent(); err != nil {
			return err
		}
		return s.writeEnvelope(env.Overrides)
	})
}

func (s *Store) update(mutate func(map[string]Override) error) error {
	return s.withLock(func() error {
		if err := s.ensureDir(); err != nil {
			return err
		}
		if err := s.ensureKey(); err != nil {
			return err
		}
		current := Defaults()
		if _, err := os.Stat(filepath.Join(s.Dir(), storeFile)); err == nil {
			loaded, loadErr := s.load()
			if loadErr != nil {
				return loadErr
			}
			current = loaded
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		overrides := current.Overrides()
		if err := mutate(overrides); err != nil {
			return err
		}
		if err := s.archiveCurrent(); err != nil {
			return err
		}
		return s.writeEnvelope(overrides)
	})
}

func (s *Store) withLock(fn func() error) (err error) {
	if err := os.MkdirAll(s.Dir(), 0o700); err != nil {
		return err
	}
	lock := flock.New(filepath.Join(s.Dir(), lockFile))
	if err := lock.Lock(); err != nil {
		return err
	}
	defer func() {
		if unlockErr := lock.Unlock(); unlockErr != nil {
			err = errors.Join(err, unlockErr)
		}
	}()
	return fn()
}

func (s *Store) ensureDir() error {
	if err := os.MkdirAll(s.Dir(), 0o700); err != nil {
		return err
	}
	if err := os.Chmod(s.Dir(), 0o700); err != nil {
		return err
	}
	history := filepath.Join(s.Dir(), historyDir)
	if err := os.MkdirAll(history, 0o700); err != nil {
		return err
	}
	return os.Chmod(history, 0o700)
}

func (s *Store) ensureKey() error {
	path := filepath.Join(s.Dir(), keyFile)
	if _, err := os.Stat(path); err == nil {
		_, err = s.readKey()
		return err
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	key := make([]byte, keyBytes)
	if _, err := rand.Read(key); err != nil {
		return err
	}
	file, err := requestsign.CreatePrivateFile(path)
	if err != nil {
		return err
	}
	defer file.Close()
	if err := requestsign.EnsurePrivateFile(file); err != nil {
		return err
	}
	if _, err := file.Write(key); err != nil {
		return err
	}
	return file.Sync()
}

func (s *Store) readKey() ([]byte, error) {
	key, err := requestsign.ReadPrivateFile(filepath.Join(s.Dir(), keyFile), maxKeySize)
	if err != nil {
		return nil, fmt.Errorf("prompt store key is missing, unreadable, or not private: %w", err)
	}
	if len(key) < keyBytes {
		return nil, errors.New("prompt store key is shorter than 32 bytes")
	}
	return key, nil
}

func (s *Store) archiveCurrent() error {
	path := filepath.Join(s.Dir(), storeFile)
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	name := time.Now().UTC().Format("20060102T150405.000000000Z") + ".json"
	return writePrivateFile(filepath.Join(s.Dir(), historyDir, name), raw)
}

func (s *Store) writeEnvelope(overrides map[string]Override) error {
	key, err := s.readKey()
	if err != nil {
		return err
	}
	if overrides == nil {
		overrides = map[string]Override{}
	}
	env := envelope{
		SchemaVersion: SchemaVersion,
		UpdatedAt:     time.Now().UTC().Format(time.RFC3339Nano),
		Overrides:     overrides,
	}
	mac, err := signMAC(env, key)
	if err != nil {
		return err
	}
	env.MAC = mac
	data, err := json.Marshal(env, json.Deterministic(true))
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return writePrivateFile(filepath.Join(s.Dir(), storeFile), data)
}

func signMAC(env envelope, key []byte) (string, error) {
	env.MAC = ""
	data, err := json.Marshal(env, json.Deterministic(true))
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha256.New, key)
	if _, err := mac.Write(data); err != nil {
		return "", err
	}
	return hex.EncodeToString(mac.Sum(nil)), nil
}

func verifyMAC(env envelope, key []byte) error {
	want, err := hex.DecodeString(env.MAC)
	if err != nil || len(want) == 0 {
		return errors.New("prompt store MAC is missing or invalid")
	}
	gotHex, err := signMAC(env, key)
	if err != nil {
		return err
	}
	got, err := hex.DecodeString(gotHex)
	if err != nil {
		return err
	}
	if !hmac.Equal(got, want) {
		return errors.New("prompt store MAC verification failed")
	}
	return nil
}

func writePrivateFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if err := requestsign.EnsurePrivateFile(tmp); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := atomicfile.Replace(tmpName, path); err != nil {
		return err
	}
	dirFile, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer dirFile.Close()
	if err := dirFile.Sync(); err != nil && runtime.GOOS != "windows" {
		return err
	}
	return nil
}

// List returns catalog rows with effective text and override metadata.
func (s Set) List() []ListItem {
	items := make([]ListItem, 0, len(catalog))
	for _, entry := range Catalog() {
		item := ListItem{
			ID:         entry.ID,
			Text:       s.Text(entry.ID),
			Default:    entry.Text,
			ShippedRev: entry.ShippedRev,
		}
		if override, ok := s.overrides[entry.ID]; ok {
			item.Overridden = true
			item.BasedOnShippedRev = override.BasedOnShippedRev
			item.UpdatedAt = override.UpdatedAt
			item.DefaultChanged = override.BasedOnShippedRev != "" && override.BasedOnShippedRev != entry.ShippedRev
		}
		items = append(items, item)
	}
	return items
}

// ListItem is one prompt as shown by the CLI and settings API.
type ListItem struct {
	ID                string `json:"id"`
	Text              string `json:"text"`
	Default           string `json:"default"`
	ShippedRev        string `json:"shipped_rev"`
	Overridden        bool   `json:"overridden"`
	BasedOnShippedRev string `json:"based_on_shipped_rev,omitempty"`
	UpdatedAt         string `json:"updated_at,omitempty"`
	DefaultChanged    bool   `json:"default_changed,omitempty"`
}

// Get returns one catalog row.
func (s Set) Get(id string) (ListItem, error) {
	if Locked(id) {
		return ListItem{}, fmt.Errorf("prompt %q is locked and cannot be overridden", id)
	}
	if !Known(id) {
		return ListItem{}, fmt.Errorf("unknown prompt id %q", id)
	}
	for _, item := range s.List() {
		if item.ID == id {
			return item, nil
		}
	}
	return ListItem{}, fmt.Errorf("unknown prompt id %q", id)
}
