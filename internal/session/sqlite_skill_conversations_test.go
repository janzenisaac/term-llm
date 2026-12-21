package session

import (
	"context"
	"reflect"
	"testing"

	"github.com/term-llm/term-llm/internal/llm/core"
)

func TestSessionsWithDirectSkill(t *testing.T) {
	ctx := context.Background()
	store := newProjectTestStore(t)
	for _, tc := range []struct{ id, name, origin string }{
		{"dot-chat", "dot", "user"},
		{"different-skill", "dots", "user"},
		{"model-activation", "dot", "model"},
		{"plain-command", "", ""},
		{"not-requested", "dot", "user"},
	} {
		if err := store.Create(ctx, &Session{ID: tc.id}); err != nil {
			t.Fatal(err)
		}
		if tc.name != "" {
			addBranchTestMessage(t, store, tc.id, core.Message{Role: core.RoleDeveloper, Parts: []core.Part{{
				Type:            core.PartSkillActivation,
				SkillActivation: &core.SkillActivationProvenance{Name: tc.name, Origin: tc.origin},
			}}})
		}
		addBranchTestMessage(t, store, tc.id, core.UserText("/dot example"))
	}
	got, err := store.SessionsWithDirectSkill(ctx, []string{"dot-chat", "dot-chat", "different-skill", "model-activation", "plain-command"}, "dot")
	if err != nil || !reflect.DeepEqual(got, map[string]bool{"dot-chat": true}) {
		t.Fatalf("Dot conversations = %v, error = %v", got, err)
	}
}
