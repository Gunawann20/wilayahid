package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type fileEntry struct {
	ExpiresAt time.Time `json:"expires_at"`
	Payload   json.RawMessage `json:"payload"`
}

type FileCache struct {
	dir string
	mu  sync.RWMutex
}

func NewFile(dir string) (*FileCache, error) {
	if dir == "" {
		dir = ".cache/wilayah"
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create cache dir: %w", err)
	}
	return &FileCache{dir: dir}, nil
}

func (c *FileCache) Get(ctx context.Context, key string, dest any) (bool, error) {
	path := c.pathFor(key)

	c.mu.RLock()
	data, err := os.ReadFile(path)
	c.mu.RUnlock()
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}

	var entry fileEntry
	if err := json.Unmarshal(data, &entry); err != nil {
		return false, err
	}
	if time.Now().After(entry.ExpiresAt) {
		_ = os.Remove(path)
		return false, nil
	}
	if err := json.Unmarshal(entry.Payload, dest); err != nil {
		return false, err
	}
	return true, nil
}

func (c *FileCache) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	payload, err := json.Marshal(value)
	if err != nil {
		return err
	}

	entry := fileEntry{
		ExpiresAt: time.Now().Add(ttl),
		Payload:   payload,
	}
	data, err := json.Marshal(entry)
	if err != nil {
		return err
	}

	path := c.pathFor(key)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func (c *FileCache) Delete(ctx context.Context, key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return os.Remove(c.pathFor(key))
}

func (c *FileCache) pathFor(key string) string {
	safe := hashKey(key)
	return filepath.Join(c.dir, safe+".json")
}

func hashKey(key string) string {
	var h uint64
	for i := 0; i < len(key); i++ {
		h = h*131 + uint64(key[i])
	}
	return fmt.Sprintf("%016x", h)
}
