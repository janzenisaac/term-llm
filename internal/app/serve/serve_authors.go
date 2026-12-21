package serve

import (
	"context"
	"maps"
	"net/http"
	"slices"

	"github.com/term-llm/term-llm/internal/app/serve/authorship"
	"github.com/term-llm/term-llm/internal/app/serve/sidebarbadge"
	"github.com/term-llm/term-llm/internal/session"
)

func identityID(ctx context.Context) string { return authorship.ViewerID(ctx) }

func requestCreatedBy(w http.ResponseWriter, r *http.Request) (string, bool) {
	return authorship.RequireCreatedBy(w, r, writeOpenAIError)
}

func (s *serveServer) enrichSidebarSessionMetadata(ctx context.Context, entries []webSessionEntry) {
	starters := map[string]string{}
	for _, entry := range entries {
		starters[entry.ID] = entry.createdByID
	}
	fields := s.authors.Sessions(ctx, s.store, starters)
	dot := sidebarbadge.DotChats(ctx, s.store, slices.Collect(maps.Keys(starters)))
	for i := range entries {
		entries[i].SessionFields = fields[entries[i].ID]
		entries[i].DotChat = dot[entries[i].ID]
	}
}

func (s *serveServer) sidebarAuthorGroups(ctx context.Context, groups []session.SidebarGroup, recent []webSessionEntry) []authorship.SidebarGroup {
	starters := map[string]string{}
	for _, row := range recent {
		starters[row.ID] = row.createdByID
	}
	out, fields := s.authors.Sidebar(ctx, s.store, groups, starters)
	dot := sidebarbadge.DotChats(ctx, s.store, slices.Collect(maps.Keys(starters)))
	for _, group := range out {
		for i := range group.Sessions {
			group.Sessions[i].DotChat = dot[group.Sessions[i].ID]
		}
	}
	for i := range recent {
		recent[i].SessionFields = fields[recent[i].ID]
		recent[i].DotChat = dot[recent[i].ID]
	}
	return out
}
