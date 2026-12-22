package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var (
	ErrNotFound = errors.New("задача не найдена")
	ErrInvalid  = errors.New("неверные данные задачи")
)

type Task struct {
	ID       int
	Title    string
	Status   string
	Priority int
}

func (t Task) Summary() string {
	return fmt.Sprintf("#%d %s [%s], приоритет %d", t.ID, t.Title, t.Status, t.Priority)
}

func (t *Task) Complete() {
	t.Status = "done"
}

type TaskStore interface {
	Add(title string, priority int) (Task, error)
	Get(id int) (Task, error)
	Complete(id int) error
	Delete(id int) error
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
		return Task{}, fmt.Errorf("добавление: приоритет %d вне диапазона 1-3: %w", priority, ErrInvalid)
	}
	t := Task{ID: s.nextID, Title: title, Status: "new", Priority: priority}
	s.tasks = append(s.tasks, t)
	s.nextID++
	return t, nil
}

func findTaskByID(t []Task, id int) (*Task, error) {
	for i := range t {
		if t[i].ID == id {
			return &t[i], nil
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
	for i, task := range s.tasks {
		if task.ID == id {
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("удаление ID %d: %w", id, ErrNotFound)
}

func (s *MemoryStore) List() []Task {
	result := []Task{}
	for _, task := range s.tasks {
		result = append(result, task)
	}
	return result
}

func tasksByStatus(t []Task, status string) []Task {
	result := []Task{}
	for _, task := range t {
		if task.Status == status {
			result = append(result, task)
		}
	}
	return result
}

func printTasks(t []Task) {
	if len(t) == 0 {
		fmt.Println("Список задач пуст")
		return
	}
	for _, task := range t {
		fmt.Println(task.Summary())
	}
}

func readLine(scanner *bufio.Scanner, prompt string) (string, bool) {
	fmt.Print(prompt)
	if !scanner.Scan() {
		return "", false
	}
	return strings.TrimSpace(scanner.Text()), true
}

func report(err error) {
	if errors.Is(err, ErrNotFound) {
		fmt.Println("Такой задачи нет")
	} else if errors.Is(err, ErrInvalid) {
		fmt.Println("Неверные данные")
	} else if err != nil {
		fmt.Println("Ошибка:", err)
	}
}

func checkStore() {
	store := NewMemoryStore()

	_, err := store.Get(999)
	fmt.Println("Get(999) возвращает ErrNotFound:",
		errors.Is(err, ErrNotFound))

	created, err := store.Add("Исходное название", 2)
	if err != nil {
		fmt.Println("Ошибка проверки:", err)
		return
	}

	list := store.List()
	if len(list) != 1 {
		fmt.Println("Ошибка проверки: ожидалась одна задача")
		return
	}

	list[0].Title = "Изменённая копия"
	list[0].Status = "done"
	list[0].Priority = 3

	original, err := store.Get(created.ID)
	if err != nil {
		fmt.Println("Ошибка проверки:", err)
		return
	}

	fmt.Println("List() не изменяет исходные задачи:",
		original == created)
}

func run(store TaskStore, scanner *bufio.Scanner) {
	defer fmt.Println("Работа приложения завершена")

	defer func() {
		if err := scanner.Err(); err != nil {
			fmt.Println("Ошибка чтения:", err)
		}
	}()

	for {
		fmt.Println("\n1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход")
		fmt.Println("5 - поиск по ID | 6 - фильтр по статусу")
		cmd, ok := readLine(scanner, "> ")
		if !ok || cmd == "0" {
			return
		}
		switch cmd {
		case "1":
			title, ok := readLine(scanner, "Название: ")
			if !ok {
				return
			}
			raw, ok := readLine(scanner, "Приоритет (1–3): ")
			if !ok {
				return
			}
			priority, err := strconv.Atoi(raw)
			if err != nil {
				fmt.Println("Введите целое число")
				continue
			}
			task, err := store.Add(title, priority)
			if err != nil {
				report(err)
				continue
			}
			fmt.Printf("Создана задача #%d\n", task.ID)
		case "2":
			printTasks(store.List())
		case "3", "4", "5":
			raw, ok := readLine(scanner, "ID: ")
			if !ok {
				return
			}
			id, err := strconv.Atoi(raw)
			if err != nil {
				fmt.Println("Введите целое число")
				continue
			}
			if cmd == "5" {
				task, err := store.Get(id)
				if err != nil {
					report(err)
				} else {
					fmt.Println(task.Summary())
				}
				continue
			}
			if cmd == "3" {
				err = store.Complete(id)
			} else {
				err = store.Delete(id)
			}
			if err != nil {
				report(err)
			} else {
				fmt.Println("Готово")
			}
		case "6":
			status, ok := readLine(scanner, "Статус (new / in_progress / done): ")
			if !ok {
				return
			}
			printTasks(tasksByStatus(store.List(), status))
		default:
			fmt.Println("Неизвестная команда. Выберите 0, 1, 2, 3, 4, 5 или 6")
		}
	}
}

func main() {
	checkStore()
	run(NewMemoryStore(), bufio.NewScanner(os.Stdin))
}
