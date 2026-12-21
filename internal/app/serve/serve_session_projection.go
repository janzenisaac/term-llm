package serve

import (
	"strings"

	appruntime "github.com/term-llm/term-llm/internal/app/runtime"
	"github.com/term-llm/term-llm/internal/app/serve/authorship"
	"github.com/term-llm/term-llm/internal/session"
)

type webSessionEntry struct {
	authorship.SessionFields
	DotChat                  bool `json:"dot_chat,omitempty"`
	createdByID              string
	ID                       string                   `json:"id"`
	Number                   int64                    `json:"number,omitempty"`
	Name                     string                   `json:"name,omitempty"`
	ShortTitle               string                   `json:"short_title"`
	TitleGenerated           bool                     `json:"title_generated,omitempty"`
	LongTitle                string                   `json:"long_title"`
	Mode                     session.SessionMode      `json:"mode,omitempty"`
	Origin                   session.SessionOrigin    `json:"origin,omitempty"`
	Provider                 string                   `json:"provider,omitempty"`
	Model                    string                   `json:"model,omitempty"`
	Agent                    string                   `json:"agent,omitempty"`
	ProjectID                string                   `json:"project_id,omitempty"`
	ProjectName              string                   `json:"project_name,omitempty"`
	CWD                      string                   `json:"cwd,omitempty"`
	WorktreeDir              string                   `json:"worktree_dir,omitempty"`
	Archived                 bool                     `json:"archived"`
	Pinned                   bool                     `json:"pinned"`
	PinOrder                 int64                    `json:"pin_order,omitempty"`
	CreatedAt                int64                    `json:"created_at"`
	LastMessageAt            int64                    `json:"last_message_at"`
	MsgCount                 int                      `json:"message_count"`
	AttentionStoreInstanceID string                   `json:"attention_store_instance_id,omitempty"`
	AttentionSeq             int64                    `json:"attention_seq,omitempty"`
	AttentionResponseID      string                   `json:"attention_response_id,omitempty"`
	AttentionFinalRev        int64                    `json:"attention_final_rev,omitempty"`
	SeenThroughSeq           int64                    `json:"seen_through_seq,omitempty"`
	SeenRev                  int64                    `json:"seen_rev"`
	SeenSource               string                   `json:"seen_source,omitempty"`
	AttentionUnseen          bool                     `json:"attention_unseen,omitempty"`
	AttentionOutcome         session.ResponseRunState `json:"attention_outcome,omitempty"`
	AttentionTerminalAt      int64                    `json:"attention_terminal_at,omitempty"`
	BranchParentSessionID    string                   `json:"branch_parent_session_id,omitempty"`
	BranchParentNumber       int64                    `json:"branch_parent_number,omitempty"`
	// ParentSessionID is the delegating session, not the source of a fork.
	ParentSessionID string `json:"parent_session_id,omitempty"`
	// Delegated marks a run started by another session rather than by a person.
	// The client uses it to explain a disabled composer; the server enforces the
	// same rule independently.
	Delegated bool `json:"delegated,omitempty"`
}

func isGeneratedTitle(name, short string, source session.SessionTitleSource) bool {
	return source == session.TitleSourceGenerated && strings.TrimSpace(name) == "" && strings.TrimSpace(short) != ""
}

func (s *serveServer) webSessionEntryFromSummary(sess session.SessionSummary) webSessionEntry {
	return webSessionEntry{
		createdByID:           sess.CreatedBy,
		BranchParentSessionID: sess.BranchParentSessionID,
		BranchParentNumber:    sess.BranchParentNumber,
		Name:                  sess.Name,
		ID:                    sess.ID,
		Number:                sess.Number,
		ShortTitle:            sess.PreferredShortTitle(),
		TitleGenerated:        isGeneratedTitle(sess.Name, sess.GeneratedShortTitle, sess.TitleSource),
		LongTitle:             sess.PreferredLongTitle(),
		Mode:                  sess.Mode,
		Origin:                sess.Origin,
		Provider:              sessionSummaryProviderKey(s.cfgRef, sess),
		Model:                 sess.Model,
		Agent:                 sess.Agent,
		ProjectID:             sess.ProjectID,
		ProjectName:           sess.ProjectName,
		CWD:                   sess.CWD,
		WorktreeDir:           sess.WorktreeDir,
		Archived:              sess.Archived,
		Pinned:                sess.Pinned,
		PinOrder:              sess.PinOrder,
		CreatedAt:             sess.CreatedAt.UnixMilli(),
		LastMessageAt:         sessionSummaryLastMessageAt(sess).UnixMilli(),
		MsgCount:              sess.MessageCount,
	}
}

func (s *serveServer) webSessionEntryFromSession(sess *session.Session) webSessionEntry {
	lastMessageAt := sess.UpdatedAt
	if lastMessageAt.IsZero() {
		lastMessageAt = sess.CreatedAt
	}
	provider := strings.TrimSpace(sess.ProviderKey)
	if provider == "" {
		provider = appruntime.ResolveSessionProviderKey(s.cfgRef, sess)
	}
	return webSessionEntry{
		createdByID:           sess.CreatedBy,
		BranchParentSessionID: sess.BranchParentSessionID,
		BranchParentNumber:    sess.BranchParentNumber,
		Name:                  sess.Name,
		ID:                    sess.ID,
		Number:                sess.Number,
		ShortTitle:            sess.PreferredShortTitle(),
		TitleGenerated:        isGeneratedTitle(sess.Name, sess.GeneratedShortTitle, sess.TitleSource),
		LongTitle:             sess.PreferredLongTitle(),
		Mode:                  sess.Mode,
		Origin:                sess.Origin,
		Provider:              provider,
		Model:                 sess.Model,
		Agent:                 sess.Agent,
		ProjectID:             sess.ProjectID,
		ProjectName:           sess.ProjectName,
		CWD:                   sess.CWD,
		WorktreeDir:           sess.WorktreeDir,
		Archived:              sess.Archived,
		Pinned:                sess.Pinned,
		PinOrder:              sess.PinOrder,
		CreatedAt:             sess.CreatedAt.UnixMilli(),
		LastMessageAt:         lastMessageAt.UnixMilli(),
		MsgCount:              sess.MessageCount,
		ParentSessionID:       sess.ParentID,
		Delegated:             sessionIsDelegatedChild(sess),
	}
}
