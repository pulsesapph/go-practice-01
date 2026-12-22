package persistence

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"example.com/go-practice-01/internal/tasks"
)

func TestMissingFileIsNewStore(t *testing.T) {
	state, err := Load(filepath.Join(t.TempDir(), "absent.json"))
	if err != nil || state.NextID != 1 || len(state.Tasks) != 0 {
		t.Fatalf("%+v, %v", state, err)
	}
}

func TestLoadScenarios(t *testing.T) {
	for _, tc := range []struct {
		name, content          string
		wantError, wantInvalid bool
	}{
		{"empty file", "", true, false},
		{"invalid json", "{oops", true, false},
		{"trailing value", `{"next_id":1,"tasks":[]} {}`, true, false},
		{"trailing garbage", `{"next_id":1,"tasks":[]} oops`, true, false},
		{"unknown field", `{"next_id":1,"tasks":[],"secret":1}`, true, false},
		{"unknown task field", `{"next_id":2,"tasks":[{"id":1,"title":"A","status":"new","priority":1,"extra":1}]}`, true, false},
		{"invalid id counter", `{"next_id":0,"tasks":[]}`, true, true},
		{"invalid status", `{"next_id":2,"tasks":[{"id":1,"title":"A","status":"blocked","priority":1}]}`, true, true},
		{"priority zero", `{"next_id":2,"tasks":[{"id":1,"title":"A","status":"new","priority":0}]}`, true, true},
		{"priority four", `{"next_id":2,"tasks":[{"id":1,"title":"A","status":"new","priority":4}]}`, true, true},
		{"duplicate id", `{"next_id":3,"tasks":[{"id":1,"title":"A","status":"new","priority":1},{"id":1,"title":"B","status":"done","priority":2}]}`, true, true},
		{"counter equals max id", `{"next_id":1,"tasks":[{"id":1,"title":"A","status":"new","priority":1}]}`, true, true},
		{"counter below max id", `{"next_id":2,"tasks":[{"id":3,"title":"A","status":"new","priority":1}]}`, true, true},
		{"invalid task id", `{"next_id":2,"tasks":[{"id":0,"title":"A","status":"new","priority":1}]}`, true, true},
		{"empty title", `{"next_id":2,"tasks":[{"id":1,"title":"","status":"new","priority":1}]}`, true, true},
		{"blank title", `{"next_id":2,"tasks":[{"id":1,"title":"   ","status":"new","priority":1}]}`, true, true},
		{"untrimmed title", `{"next_id":2,"tasks":[{"id":1,"title":" A ","status":"new","priority":1}]}`, true, true},
		{"valid empty", `{"next_id":1,"tasks":[]}`, false, false},
		{"valid task", `{"next_id":2,"tasks":[{"id":1,"title":"A","status":"done","priority":3}]}`, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "data.json")
			if err := os.WriteFile(path, []byte(tc.content), 0600); err != nil {
				t.Fatal(err)
			}
			_, err := Load(path)
			if (err != nil) != tc.wantError {
				t.Fatalf("ошибка %v, ожидалось %v", err, tc.wantError)
			}
			if tc.wantInvalid && !errors.Is(err, tasks.ErrInvalid) {
				t.Fatalf("нет ErrInvalid: %v", err)
			}
			data, err := os.ReadFile(path)
			if err != nil || string(data) != tc.content {
				t.Fatal("Load изменил файл")
			}
		})
	}
}

func TestRoundTripAndNextID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	store := tasks.NewMemoryStore()
	first, err := store.Add("Изучить Go", 2)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Add("Написать API", 3); err != nil {
		t.Fatal(err)
	}
	if err := store.Complete(first.ID); err != nil {
		t.Fatal(err)
	}
	if err := Save(path, store.Snapshot()); err != nil {
		t.Fatal(err)
	}
	state, err := Load(path)
	if err != nil || !reflect.DeepEqual(state, store.Snapshot()) {
		t.Fatalf("%+v, %v", state, err)
	}
	if err := store.Delete(first.ID); err != nil {
		t.Fatal(err)
	}
	if err := Save(path, store.Snapshot()); err != nil {
		t.Fatal(err)
	}
	state, err = Load(path)
	if err != nil {
		t.Fatal(err)
	}
	restored := tasks.NewMemoryStore()
	if err := restored.Restore(state); err != nil {
		t.Fatal(err)
	}
	if list := restored.List(); len(list) != 1 || list[0].ID != 2 {
		t.Fatalf("%+v", list)
	}
	third, err := restored.Add("Третья", 1)
	if err != nil || third.ID != 3 {
		t.Fatalf("%+v, %v", third, err)
	}
	leftovers, err := filepath.Glob(filepath.Join(filepath.Dir(path), ".tasks-*.tmp"))
	if err != nil || len(leftovers) != 0 {
		t.Fatal("остались временные файлы")
	}
}

func TestInvalidStateDoesNotOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Save(path, tasks.State{NextID: 0}); !errors.Is(err, tasks.ErrInvalid) {
		t.Fatalf("%v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "original" {
		t.Fatal("старый файл изменён")
	}
}

func TestFileErrors(t *testing.T) {
	dir := t.TempDir()
	if _, err := Load(dir); err == nil {
		t.Fatal("ошибка чтения каталога скрыта")
	}
	if err := Save(filepath.Join(dir, "missing", "tasks.json"), tasks.State{NextID: 1}); err == nil {
		t.Fatal("ошибка записи скрыта")
	}
	target := filepath.Join(dir, "directory")
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "keep"), []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Save(target, tasks.State{NextID: 1}); err == nil {
		t.Fatal("ошибка замены каталога скрыта")
	}
	leftovers, _ := filepath.Glob(filepath.Join(dir, ".tasks-*.tmp"))
	if len(leftovers) != 0 {
		t.Fatal("временный файл не удалён после ошибки")
	}
}
