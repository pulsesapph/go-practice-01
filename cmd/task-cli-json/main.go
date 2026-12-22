package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"example.com/go-practice-01/internal/persistence"
	"example.com/go-practice-01/internal/tasks"
)

func readLine(scanner *bufio.Scanner, output io.Writer, prompt string) (string, error) {
	fmt.Fprint(output, prompt)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}
	return strings.TrimSpace(scanner.Text()), nil
}

func report(output io.Writer, err error) {
	switch {
	case errors.Is(err, tasks.ErrNotFound):
		fmt.Fprintln(output, "Такой задачи нет:", err)
	case errors.Is(err, tasks.ErrInvalid):
		fmt.Fprintln(output, "Неверные данные:", err)
	case err != nil:
		fmt.Fprintln(output, "Ошибка:", err)
	}
}

func printTasks(output io.Writer, list []tasks.Task) {
	if len(list) == 0 {
		fmt.Fprintln(output, "Список задач пуст")
		return
	}
	for _, t := range list {
		fmt.Fprintln(output, t.Summary())
	}
}

// Вход и выход передаются параметрами, чтобы тесты не использовали реальный терминал.
func runFile(path string, input io.Reader, output io.Writer) error {
	state, err := persistence.Load(path)
	if err != nil {
		return err
	}
	store := tasks.NewMemoryStore()
	if err := store.Restore(state); err != nil {
		return err
	}
	fmt.Fprintln(output, "Файл данных:", path)
	err = menu(store, path, bufio.NewScanner(input), output)
	if errors.Is(err, io.EOF) {
		return nil
	}
	return err
}

func menu(store *tasks.MemoryStore, path string, scanner *bufio.Scanner, output io.Writer) error {
	defer fmt.Fprintln(output, "Работа приложения завершена")
	for {
		fmt.Fprintln(output, "\n1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход")
		fmt.Fprintln(output, "5 — поиск по ID | 6 — фильтр по статусу")
		command, err := readLine(scanner, output, "> ")
		if err != nil {
			return err
		}
		switch command {
		case "0":
			return nil
		case "1":
			title, err := readLine(scanner, output, "Название: ")
			if err != nil {
				return err
			}
			raw, err := readLine(scanner, output, "Приоритет (1–3): ")
			if err != nil {
				return err
			}
			priority, err := strconv.Atoi(raw)
			if err != nil {
				fmt.Fprintln(output, "Введите целое число")
				continue
			}
			task, err := store.Add(title, priority)
			if err != nil {
				report(output, err)
				continue
			}
			if err := persistence.Save(path, store.Snapshot()); err != nil {
				return fmt.Errorf("сохранение после добавления: %w", err)
			}
			fmt.Fprintf(output, "Создана задача #%d\n", task.ID)
		case "2":
			printTasks(output, store.List())
		case "3", "4", "5":
			raw, err := readLine(scanner, output, "ID: ")
			if err != nil {
				return err
			}
			id, err := strconv.Atoi(raw)
			if err != nil {
				fmt.Fprintln(output, "Введите целое число")
				continue
			}
			if command == "5" {
				task, err := store.Get(id)
				if err != nil {
					report(output, err)
				} else {
					fmt.Fprintln(output, task.Summary())
				}
				continue
			}
			if command == "3" {
				err = store.Complete(id)
			} else {
				err = store.Delete(id)
			}
			if err != nil {
				report(output, err)
				continue
			}
			if err := persistence.Save(path, store.Snapshot()); err != nil {
				return fmt.Errorf("сохранение после изменения: %w", err)
			}
			fmt.Fprintln(output, "Изменение сохранено")
		case "6":
			status, err := readLine(scanner, output, "Статус (new / done): ")
			if err != nil {
				return err
			}
			result := []tasks.Task{}
			for _, task := range store.List() {
				if task.Status == status {
					result = append(result, task)
				}
			}
			printTasks(output, result)
		default:
			fmt.Fprintln(output, "Неизвестная команда. Выберите от 0 до 6")
		}
	}
}

func run() error {
	path := os.Getenv("TASKS_FILE")
	if path == "" {
		path = "tasks.json"
	}
	return runFile(path, os.Stdin, os.Stdout)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка приложения:", err)
		os.Exit(1)
	}
}
