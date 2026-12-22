package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.com/go-practice-01/internal/persistence"
)

func TestControlScenario(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	session := func(input string) string {
		t.Helper()
		var out bytes.Buffer
		if err := runFile(path, strings.NewReader(input), &out); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	if out := session("2\n0\n"); !strings.Contains(out, "Список задач пуст") {
		t.Fatal(out)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("просмотр создал файл")
	}
	session("1\nИзучить Go\n2\n1\nНаписать API\n3\n3\n1\n0\n")
	state, err := persistence.Load(path)
	if err != nil || state.NextID != 3 || len(state.Tasks) != 2 || state.Tasks[0].Status != "done" {
		t.Fatalf("%+v, %v", state, err)
	}
	if out := session("2\n0\n"); !strings.Contains(out, "#1 Изучить Go [done]") || !strings.Contains(out, "#2 Написать API [new]") {
		t.Fatal(out)
	}
	session("4\n1\n0\n")
	state, err = persistence.Load(path)
	if err != nil || len(state.Tasks) != 1 || state.Tasks[0].ID != 2 {
		t.Fatalf("%+v, %v", state, err)
	}
	if out := session("1\nТретья\n1\n0\n"); !strings.Contains(out, "Создана задача #3") {
		t.Fatal(out)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	out := session("1\n   \n2\n1\nОшибка\n4\n1\nОшибка\nabc\n3\nabc\n3\n999\n4\n999\n5\n2\n6\nnew\nнеизвестно\n0\n")
	if strings.Count(out, "Неверные данные") != 2 || !strings.Contains(out, "Введите целое число") || !strings.Contains(out, "Такой задачи нет") || !strings.Contains(out, "Неизвестная команда") {
		t.Fatal(out)
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("неуспешная операция или чтение изменили файл")
	}
	// Шаги с повреждением выполняются только над учебным файлом t.TempDir.
	if err := os.WriteFile(path+".backup", before, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{oops"), 0600); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := runFile(path, strings.NewReader("1\nНельзя записать\n2\n0\n"), &output); err == nil {
		t.Fatal("повреждённый JSON принят")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "{oops" {
		t.Fatal("повреждённый файл затёрт")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if out := session("2\n0\n"); !strings.Contains(out, "Список задач пуст") {
		t.Fatal(out)
	}
}

func TestEOFAndSaveFailure(t *testing.T) {
	for _, input := range []string{"", "1\n", "1\nНазвание\n", "3\n", "4\n", "5\n", "6\n"} {
		var out bytes.Buffer
		path := filepath.Join(t.TempDir(), "tasks.json")
		if err := runFile(path, strings.NewReader(input), &out); err != nil {
			t.Fatalf("EOF: %v", err)
		}
		if strings.Count(out.String(), "Работа приложения завершена") != 1 {
			t.Fatal("нет defer при EOF")
		}
	}
	path := filepath.Join(t.TempDir(), "absent", "tasks.json")
	var out bytes.Buffer
	err := runFile(path, strings.NewReader("1\nТест\n2\n1\nНе выполнять\n2\n0\n"), &out)
	if err == nil || !strings.Contains(err.Error(), "сохранение") || strings.Contains(out.String(), "Создана задача") {
		t.Fatalf("ошибка сохранения скрыта: %v, %s", err, &out)
	}
}

func TestEveryMutationSaves(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	for _, input := range []string{"1\nA\n2\n", "3\n1\n", "4\n1\n"} {
		var out bytes.Buffer
		if err := runFile(path, strings.NewReader(input), &out); err != nil {
			t.Fatal(err)
		}
		state, err := persistence.Load(path)
		if err != nil {
			t.Fatal(err)
		}
		switch input[0] {
		case '1':
			if len(state.Tasks) != 1 || state.Tasks[0].Status != "new" {
				t.Fatal(state)
			}
		case '3':
			if len(state.Tasks) != 1 || state.Tasks[0].Status != "done" {
				t.Fatal(state)
			}
		case '4':
			if len(state.Tasks) != 0 || state.NextID != 2 {
				t.Fatal(state)
			}
		}
	}
}
