package sessiondelete

import (
	"context"
	"errors"
	"testing"
)

type fakeStore struct {
	deleted string
	err     error
}

func (s *fakeStore) Delete(_ context.Context, id string) error { s.deleted = id; return s.err }
func TestDeleteWarnsOnNativeFailureAndStillDeletesHistory(t *testing.T) {
	old := cleanupNative
	defer func() { cleanupNative = old }()
	cleanupNative = func(context.Context, string) error { return errors.New("agy missing or conversation already gone") }
	store := &fakeStore{}
	if err := Delete(context.Background(), store, "session"); err != nil || store.deleted != "session" {
		t.Fatalf("%s %v", store.deleted, err)
	}
	store.err = errors.New("history failure")
	if err := Delete(context.Background(), store, "session"); !errors.Is(err, store.err) {
		t.Fatal("history error swallowed")
	}
}
