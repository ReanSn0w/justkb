package board

import (
	"context"
	"encoding/json"

	appdb "github.com/ReanSn0w/justkb/internal/database"
)

type Filters struct {
	EpicID     string   `json:"epic_id,omitempty"`
	GroupID    string   `json:"group_id,omitempty"`
	AssigneeID string   `json:"assignee_id,omitempty"`
	TagIDs     []string `json:"tag_ids,omitempty"`
	ColumnID   string   `json:"column_id,omitempty"`
	Query      string   `json:"q,omitempty"`
	Archived   bool     `json:"archived,omitempty"`
}

func (s *Service) BoardFilters(ctx context.Context, userID string) (Filters, error) {
	var raw string
	if err := s.db.QueryRowContext(ctx, `SELECT board_filters FROM users WHERE id=?`, userID).Scan(&raw); err != nil {
		return Filters{}, err
	}
	var f Filters
	err := json.Unmarshal([]byte(raw), &f)
	return f, err
}

func (s *Service) SaveBoardFilters(ctx context.Context, userID string, f Filters) error {
	raw, err := json.Marshal(f)
	if err != nil {
		return err
	}
	if len(raw) > 4096 {
		return ErrValidation
	}
	tx, err := appdb.BeginWrite(ctx, s.db)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `UPDATE users SET board_filters=? WHERE id=?`, string(raw), userID); err != nil {
		return err
	}
	return tx.Commit()
}
