package storage

import "os"

type JsonStorage struct {
	*Storage
}

func NewJson(filename string) *JsonStorage {
	return &JsonStorage{Storage: &Storage{filename}}
}

func (s *JsonStorage) Save(data []byte) error {
	return os.WriteFile(s.GetFileName(), data, 0644)
}

func (s *JsonStorage) Load() ([]byte, error) {
	return os.ReadFile(s.GetFileName())
}
