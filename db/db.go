package db

import (
	"errors"
	"sync"
)

type Storage[T any] struct {
	lock    sync.RWMutex
	storage map[string]T
}

func New[T any]() *Storage[T] {
	return &Storage[T]{
		storage: make(map[string]T),
	}
}

func (s *Storage[T]) Create(key string, value T) error {
	s.lock.Lock()
	defer s.lock.Unlock()
	if _, ok := s.storage[key]; ok {
		return errors.New("key already exists")
	}

	s.storage[key] = value
	return nil
}

func (s *Storage[T]) Update(key string, value T) error {
	s.lock.Lock()
	defer s.lock.Unlock()
	if _, ok := s.storage[key]; !ok {
		return errors.New("key does not exist")
	}

	s.storage[key] = value
	return nil
}

func (s *Storage[T]) Get(key string) (T, error) {
	s.lock.RLock()
	defer s.lock.RUnlock()
	value, ok := s.storage[key]
	if !ok {
		return value, errors.New("not found")
	}

	return value, nil
}

func (s *Storage[T]) Delete(key string) {
	s.lock.Lock()
	defer s.lock.Unlock()
	delete(s.storage, key)
}

func (s *Storage[T]) All() ([]T, error) {
	s.lock.RLock()
	defer s.lock.RUnlock()
	var results []T
	for _, v := range s.storage {
		results = append(results, v)
	}
	return results, nil
}
