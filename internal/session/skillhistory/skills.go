// Package skillhistory queries persisted user skill activations.
package skillhistory

import (
	"context"
	"database/sql"
	"encoding/json"
)

// SessionsWithDirectSkill returns IDs whose persisted transcript records a
// user invocation, not just a message that looks like a slash command. The
// messages table includes history retained after compaction.
func SessionsWithDirectSkill(ctx context.Context, db *sql.DB, ids []string, name string) (map[string]bool, error) {
	matches := make(map[string]bool)
	if len(ids) == 0 {
		return matches, nil
	}
	encodedIDs, err := json.Marshal(ids)
	if err != nil {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, `
		SELECT DISTINCT ids.value FROM json_each(?) AS ids
		WHERE EXISTS (
			SELECT 1 FROM messages AS m,
			     json_each(CASE WHEN json_valid(m.parts) THEN m.parts ELSE '[]' END) AS part
			WHERE m.session_id = ids.value AND m.role = 'developer' AND part.type = 'object'
			  AND part.value ->> '$.Type' = 'skill_activation'
			  AND part.value ->> '$.SkillActivation.origin' = 'user'
			  AND part.value ->> '$.SkillActivation.name' = ?
		)`, string(encodedIDs), name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		matches[id] = true
	}
	return matches, rows.Err()
}
