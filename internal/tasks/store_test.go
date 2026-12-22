package tasks

import (
	"errors"
	"reflect"
	"testing"
)

func TestListAndStateCopies(t *testing.T) {
	s := NewMemoryStore()
	original, err := s.Add("Оригинал", 2)
	if err != nil {
		t.Fatal(err)
	}
	list := s.List()
	list[0].Title = "Копия"
	list[0].Complete()
	got, err := s.Get(original.ID)
	if err != nil || got != original {
		t.Fatal("List изменил внутреннее состояние")
	}
	state := s.Snapshot()
	state.Tasks[0].Priority = 3
	got, _ = s.Get(original.ID)
	if got.Priority != 2 {
		t.Fatal("Snapshot не создал копию")
	}
	if err := s.Restore(state); err != nil {
		t.Fatal(err)
	}
	state.Tasks[0].Title = "Снаружи"
	got, _ = s.Get(original.ID)
	if got.Title != original.Title {
		t.Fatal("Restore не создал копию")
	}
	before := s.Snapshot()
	if err := s.Restore(State{NextID: 0}); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, s.Snapshot()) {
		t.Fatal("неверный Restore изменил хранилище")
	}
}
