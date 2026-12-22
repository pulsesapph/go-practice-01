package tasks

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrNotFound = errors.New("задача не найдена")
	ErrInvalid  = errors.New("неверные данные задачи")
)

type Task struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	Priority int    `json:"priority"`
}

func (t Task) Summary() string {
	return fmt.Sprintf("#%d %s [%s], приоритет %d", t.ID, t.Title, t.Status, t.Priority)
}

func (t *Task) Complete() { t.Status = "done" }

type State struct {
	NextID int    `json:"next_id"`
	Tasks  []Task `json:"tasks"`
}

type TaskStore interface {
	Add(string, int) (Task, error)
	Get(int) (Task, error)
	Complete(int) error
	Delete(int) error
	List() []Task
}

type MemoryStore struct {
	tasks  []Task
	nextID int
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{nextID: 1} }

func (s *MemoryStore) Add(title string, priority int) (Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Task{}, fmt.Errorf("добавление: название не может быть пустым: %w", ErrInvalid)
	}
	if priority < 1 || priority > 3 {
		return Task{}, fmt.Errorf("добавление: приоритет %d вне диапазона 1–3: %w", priority, ErrInvalid)
	}
	t := Task{ID: s.nextID, Title: title, Status: "new", Priority: priority}
	s.tasks = append(s.tasks, t)
	s.nextID++
	return t, nil
}

func findTaskByID(list []Task, id int) (*Task, error) {
	for i := range list {
		if list[i].ID == id {
			return &list[i], nil
		}
	}
	return nil, fmt.Errorf("поиск ID %d: %w", id, ErrNotFound)
}

func (s *MemoryStore) Get(id int) (Task, error) {
	found, err := findTaskByID(s.tasks, id)
	if err != nil {
		return Task{}, err
	}
	return *found, nil
}

func (s *MemoryStore) Complete(id int) error {
	found, err := findTaskByID(s.tasks, id)
	if err != nil {
		return fmt.Errorf("завершение задачи: %w", err)
	}
	found.Complete()
	return nil
}

func (s *MemoryStore) Delete(id int) error {
	for i, t := range s.tasks {
		if t.ID == id {
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("удаление ID %d: %w", id, ErrNotFound)
}

func (s *MemoryStore) List() []Task {
	result := []Task{}
	for _, t := range s.tasks {
		result = append(result, t)
	}
	return result
}

func (s *MemoryStore) Snapshot() State {
	return State{NextID: s.nextID, Tasks: s.List()}
}

// Restore проверяет все данные до изменения хранилища.
func (s *MemoryStore) Restore(state State) error {
	if state.NextID < 1 {
		return fmt.Errorf("next_id должен быть положительным: %w", ErrInvalid)
	}
	seen := make(map[int]bool)
	for _, t := range state.Tasks {
		if t.ID < 1 || t.ID >= state.NextID || seen[t.ID] {
			return fmt.Errorf("некорректный или повторный ID %d: %w", t.ID, ErrInvalid)
		}
		if strings.TrimSpace(t.Title) == "" || t.Title != strings.TrimSpace(t.Title) {
			return fmt.Errorf("название задачи ID %d пустое или содержит пробелы по краям: %w", t.ID, ErrInvalid)
		}
		if t.Status != "new" && t.Status != "done" {
			return fmt.Errorf("неверный статус задачи ID %d: %w", t.ID, ErrInvalid)
		}
		if t.Priority < 1 || t.Priority > 3 {
			return fmt.Errorf("неверный приоритет задачи ID %d: %w", t.ID, ErrInvalid)
		}
		seen[t.ID] = true
	}
	result := []Task{}
	for _, t := range state.Tasks {
		result = append(result, t)
	}
	s.tasks = result
	s.nextID = state.NextID
	return nil
}
