package persistence

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"example.com/go-practice-01/internal/tasks"
)

func Load(path string) (tasks.State, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return tasks.State{NextID: 1}, nil
	}
	if err != nil {
		return tasks.State{}, fmt.Errorf("чтение %q: %w", path, err)
	}
	var state tasks.State
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&state); err != nil {
		return tasks.State{}, fmt.Errorf("JSON в %q: %w", path, err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			err = errors.New("ожидается ровно один JSON-документ")
		}
		return tasks.State{}, fmt.Errorf("лишние данные в %q: %w", path, err)
	}
	if err := tasks.NewMemoryStore().Restore(state); err != nil {
		return tasks.State{}, fmt.Errorf("проверка состояния из %q: %w", path, err)
	}
	return state, nil
}

func Save(path string, state tasks.State) error {
	if err := tasks.NewMemoryStore().Restore(state); err != nil {
		return fmt.Errorf("сохранение %q: %w", path, err)
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("кодирование JSON: %w", err)
	}
	data = append(data, '\n')
	file, err := os.CreateTemp(filepath.Dir(path), ".tasks-*.tmp")
	if err != nil {
		return fmt.Errorf("временный файл для %q: %w", path, err)
	}
	defer func() {
		file.Close()
		os.Remove(file.Name())
	}()
	n, err := file.Write(data)
	if err == nil && n != len(data) {
		err = io.ErrShortWrite
	}
	if err != nil {
		return fmt.Errorf("запись %q: %w", path, err)
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("синхронизация %q: %w", path, err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("закрытие %q: %w", path, err)
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("замена %q: %w", path, err)
	}
	return nil
}
