package cache

import (
	"os"
	"path/filepath"
	"time"
)

const maxAge = 30 * time.Minute

type Store struct{ dir string }

func New(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	s := &Store{dir: dir}
	s.prune()
	return s, nil
}

func (s *Store) path(key string) string { return filepath.Join(s.dir, key+".png") }

func (s *Store) Get(key string) []byte {
	path := s.path(key)
	info, err := os.Stat(path)
	if err != nil {
		return nil
	}
	if time.Since(info.ModTime()) > maxAge {
		_ = os.Remove(path)
		return nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return b
}

func (s *Store) Put(key string, b []byte) {
	_ = os.WriteFile(s.path(key), b, 0o644)
}

func (s *Store) Clear() error {
	if err := os.RemoveAll(s.dir); err != nil {
		return err
	}
	return os.MkdirAll(s.dir, 0o755)
}

func (s *Store) prune() {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		info, err := e.Info()
		if err != nil || time.Since(info.ModTime()) <= maxAge {
			continue
		}
		_ = os.Remove(filepath.Join(s.dir, e.Name()))
	}
}
