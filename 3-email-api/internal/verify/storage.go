package verify

import (
	"encoding/json"
	"errors"
	"os"
	"sync"
)

type Storage struct {
	mu   sync.Mutex
	path string
}

func NewStorage(path string) *Storage {
	return &Storage{path: path}
}

func (s *Storage) Save(hash, email string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	records, err := s.read()
	if err != nil {
		return err
	}

	records[hash] = email
	return s.write(records)
}

func (s *Storage) Delete(hash string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	records, err := s.read()
	if err != nil {
		return false, err
	}

	if _, ok := records[hash]; !ok {
		return false, nil
	}

	delete(records, hash)
	return true, s.write(records)
}

func (s *Storage) read() (map[string]string, error) {
	records := map[string]string{}
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return records, nil
	}

	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(data, &records)
	return records, err
}

func (s *Storage) write(records map[string]string) error {
	data, err := json.MarshalIndent(records, "", " ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.path, data, 0600)
}
