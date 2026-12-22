package board

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/ReanSn0w/justkb/internal/archive"
	"github.com/ReanSn0w/justkb/internal/auth"
	appdb "github.com/ReanSn0w/justkb/internal/database"
	"github.com/ReanSn0w/justkb/internal/ids"
	"github.com/ReanSn0w/justkb/internal/updates"
)

var (
	ErrDoneColumn      = errors.New("select another done column before deleting this column")
	ErrVersionConflict = errors.New("project version conflict")
	ErrNotFound        = errors.New("not found")
	ErrValidation      = errors.New("validation failed")
	ErrColumnNotEmpty  = errors.New("column is not empty")
	ErrLastAdmin       = errors.New("cannot disable or demote the last active admin")
)

var colorPattern = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

type User struct {
	AccountType string   `json:"account_type"`
	ID          string   `json:"id"`
	Username    string   `json:"username"`
	DisplayName string   `json:"display_name"`
	Email       *string  `json:"email"`
	AvatarURL   *string  `json:"avatar_url"`
	Role        string   `json:"role"`
	IsActive    bool     `json:"is_active"`
	GroupIDs    []string `json:"group_ids"`
}

type Group struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Color       string  `json:"color"`
	Description *string `json:"description"`
}

type Column struct {
	AllowCardCreation bool   `json:"allow_card_creation"`
	ID                string `json:"id"`
	Name              string `json:"name"`
	Position          int    `json:"position"`
	WIPLimit          *int   `json:"wip_limit"`
}

type Epic struct {
	DefaultAssigneeID  *string   `json:"default_assignee_id"`
	RestorableCards    int       `json:"restorable_cards"`
	Version            int64     `json:"version"`
	ID                 string    `json:"id"`
	Name               string    `json:"name"`
	Description        *string   `json:"description"`
	Color              string    `json:"color"`
	IsArchived         bool      `json:"is_archived"`
	CardCount          int       `json:"card_count"`
	CompletedCardCount int       `json:"completed_card_count"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type Tag struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type Service struct{ db *sql.DB }

func NewService(db *sql.DB) *Service { return &Service{db: db} }

func (s *Service) ListUsers(ctx context.Context, includeInactive bool, groupID string) ([]User, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT u.id, u.username, u.display_name, u.email, u.avatar_url, u.role, u.is_active, u.account_type
		FROM users u
		WHERE ($1 OR u.is_active) AND ($2 = '' OR EXISTS (
			SELECT 1 FROM group_members gm WHERE gm.user_id = u.id AND gm.group_id = NULLIF($2, '')
		))
		ORDER BY lower(u.display_name), u.id`, includeInactive, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := make([]User, 0)
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Username, &user.DisplayName, &user.Email, &user.AvatarURL, &user.Role, &user.IsActive, &user.AccountType); err != nil {
			return nil, err
		}
		user.GroupIDs, err = s.userGroupIDs(ctx, user.ID)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

func (s *Service) CreateUser(ctx context.Context, username, displayName, email, role, password string) (User, error) {
	if strings.TrimSpace(username) == "" || strings.TrimSpace(displayName) == "" || (role != "admin" && role != "member") {
		return User{}, ErrValidation
	}
	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		return User{}, err
	}
	var emailValue any
	if strings.TrimSpace(email) != "" {
		emailValue = strings.TrimSpace(email)
	}
	var user User
	err = s.db.QueryRowContext(ctx, `
		INSERT INTO users (id, username, display_name, email, role, password_hash)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, username, display_name, email, avatar_url, role, is_active, account_type`,
		ids.New(), strings.TrimSpace(username), strings.TrimSpace(displayName), emailValue, role, passwordHash,
	).Scan(&user.ID, &user.Username, &user.DisplayName, &user.Email, &user.AvatarURL, &user.Role, &user.IsActive, &user.AccountType)
	user.GroupIDs = []string{}
	return user, err
}

func (s *Service) UpdateUser(ctx context.Context, id, displayName, email, role string, active bool) (User, error) {
	if strings.TrimSpace(displayName) == "" || (role != "admin" && role != "member") {
		return User{}, ErrValidation
	}
	var emailValue any
	if strings.TrimSpace(email) != "" {
		emailValue = strings.TrimSpace(email)
	}
	tx, err := appdb.BeginWrite(ctx, s.db)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback()
	var currentRole, accountType string
	var currentActive bool
	if err := tx.QueryRowContext(ctx, `SELECT role,is_active,account_type FROM users WHERE id=$1`, id).Scan(&currentRole, &currentActive, &accountType); errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	} else if err != nil {
		return User{}, err
	}
	if accountType == "bot" && (role != "member" || len([]rune(strings.TrimSpace(displayName))) > 200) {
		return User{}, auth.ErrForbidden
	}
	if currentRole == "admin" && currentActive && (role != "admin" || !active) {
		var adminCount int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM users WHERE role='admin' AND is_active`).Scan(&adminCount); err != nil {
			return User{}, err
		}
		if adminCount <= 1 {
			return User{}, ErrLastAdmin
		}
	}
	var user User
	err = tx.QueryRowContext(ctx, `
		UPDATE users SET display_name = $2, email = $3, role = $4, is_active = $5, updated_at=CURRENT_TIMESTAMP
		WHERE id = $1
		RETURNING id, username, display_name, email, avatar_url, role, is_active, account_type`,
		id, strings.TrimSpace(displayName), emailValue, role, active,
	).Scan(&user.ID, &user.Username, &user.DisplayName, &user.Email, &user.AvatarURL, &user.Role, &user.IsActive, &user.AccountType)
	if err != nil {
		return User{}, err
	}
	if !active {
		if _, err := tx.ExecContext(ctx, `DELETE FROM web_sessions WHERE user_id=$1`, id); err != nil {
			return User{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return User{}, err
	}
	user.GroupIDs, err = s.userGroupIDs(ctx, user.ID)
	return user, err
}

func (s *Service) UserByUsername(ctx context.Context, username string) (User, error) {
	username = strings.TrimSpace(username)
	if username == "" {
		return User{}, ErrValidation
	}
	var user User
	err := s.db.QueryRowContext(ctx, `
		SELECT id,username,display_name,email,avatar_url,role,is_active,account_type
		FROM users WHERE lower(username)=lower($1)`, username,
	).Scan(&user.ID, &user.Username, &user.DisplayName, &user.Email, &user.AvatarURL, &user.Role, &user.IsActive, &user.AccountType)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err == nil {
		user.GroupIDs, err = s.userGroupIDs(ctx, user.ID)
	}
	return user, err
}

func (s *Service) SetUserActiveByUsername(ctx context.Context, username string, active bool) (User, error) {
	user, err := s.UserByUsername(ctx, username)
	if err != nil {
		return User{}, err
	}
	email := ""
	if user.Email != nil {
		email = *user.Email
	}
	return s.UpdateUser(ctx, user.ID, user.DisplayName, email, user.Role, active)
}

func (s *Service) SetUserGroups(ctx context.Context, userID string, groupIDs []string) error {
	tx, err := appdb.BeginWrite(ctx, s.db)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM group_members WHERE user_id = $1`, userID); err != nil {
		return err
	}
	seen := make(map[string]bool)
	for _, id := range groupIDs {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		if _, err := tx.ExecContext(ctx, `INSERT INTO group_members (group_id, user_id) VALUES ($1, $2)`, id, userID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Service) ResetUserPassword(ctx context.Context, userID, password string) error {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	tx, err := appdb.BeginWrite(ctx, s.db)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var accountType string
	if err := tx.QueryRowContext(ctx, `SELECT account_type FROM users WHERE id=?`, userID).Scan(&accountType); errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return err
	}
	if accountType == "bot" {
		return auth.ErrForbidden
	}
	result, err := tx.ExecContext(ctx, `UPDATE users SET password_hash = $2, updated_at=CURRENT_TIMESTAMP WHERE id = $1`, userID, hash)
	if err != nil {
		return err
	}
	if count, _ := result.RowsAffected(); count == 0 {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM web_sessions WHERE user_id = $1`, userID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) ResetUserPasswordByUsername(ctx context.Context, username, password string) error {
	username = strings.TrimSpace(username)
	if username == "" {
		return ErrValidation
	}
	var userID string
	if err := s.db.QueryRowContext(ctx, `SELECT id FROM users WHERE lower(username)=lower($1)`, username).Scan(&userID); errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return err
	}
	return s.ResetUserPassword(ctx, userID, password)
}

func (s *Service) ListGroups(ctx context.Context) ([]Group, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, color, description FROM user_groups ORDER BY lower(name), id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Group, 0)
	for rows.Next() {
		var item Group
		if err := rows.Scan(&item.ID, &item.Name, &item.Color, &item.Description); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Service) SaveGroup(ctx context.Context, id, name, color string, description *string) (Group, error) {
	if strings.TrimSpace(name) == "" || !colorPattern.MatchString(color) {
		return Group{}, ErrValidation
	}
	var group Group
	var err error
	if id == "" {
		err = s.db.QueryRowContext(ctx, `INSERT INTO user_groups (id, name, color, description) VALUES ($1, $2, $3, $4) RETURNING id, name, color, description`, ids.New(), strings.TrimSpace(name), color, description).Scan(&group.ID, &group.Name, &group.Color, &group.Description)
	} else {
		err = s.db.QueryRowContext(ctx, `UPDATE user_groups SET name=$2, color=$3, description=$4, updated_at=CURRENT_TIMESTAMP WHERE id=$1 RETURNING id, name, color, description`, id, strings.TrimSpace(name), color, description).Scan(&group.ID, &group.Name, &group.Color, &group.Description)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return Group{}, ErrNotFound
	}
	return group, err
}

func (s *Service) ListColumns(ctx context.Context) ([]Column, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, position, wip_limit, allow_card_creation FROM board_columns ORDER BY position, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Column, 0)
	for rows.Next() {
		var item Column
		if err := rows.Scan(&item.ID, &item.Name, &item.Position, &item.WIPLimit, &item.AllowCardCreation); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Service) SaveColumn(ctx context.Context, id, name string, wipLimit *int, allowCreation ...*bool) (Column, error) {
	if strings.TrimSpace(name) == "" || (wipLimit != nil && *wipLimit <= 0) {
		return Column{}, ErrValidation
	}
	var column Column
	var allowed any
	if len(allowCreation) > 0 && allowCreation[0] != nil {
		allowed = *allowCreation[0]
	}
	var err error
	if id == "" {
		err = s.db.QueryRowContext(ctx, `INSERT INTO board_columns (id, name, position, wip_limit, allow_card_creation) VALUES ($1, $2, COALESCE((SELECT max(position) + 100 FROM board_columns), 100), $3, COALESCE($4,0)) RETURNING id, name, position, wip_limit, allow_card_creation`, ids.New(), strings.TrimSpace(name), wipLimit, allowed).Scan(&column.ID, &column.Name, &column.Position, &column.WIPLimit, &column.AllowCardCreation)
	} else {
		err = s.db.QueryRowContext(ctx, `UPDATE board_columns SET name=$2, wip_limit=$3, allow_card_creation=COALESCE($4,allow_card_creation), updated_at=CURRENT_TIMESTAMP WHERE id=$1 RETURNING id, name, position, wip_limit, allow_card_creation`, id, strings.TrimSpace(name), wipLimit, allowed).Scan(&column.ID, &column.Name, &column.Position, &column.WIPLimit, &column.AllowCardCreation)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return Column{}, ErrNotFound
	}
	return column, err
}

func (s *Service) ReorderColumns(ctx context.Context, ids []string) error {
	current, err := s.ListColumns(ctx)
	if err != nil {
		return err
	}
	if len(ids) != len(current) {
		return ErrValidation
	}
	wanted := append([]string(nil), ids...)
	sort.Strings(wanted)
	existing := make([]string, 0, len(current))
	for _, column := range current {
		existing = append(existing, column.ID)
	}
	sort.Strings(existing)
	if strings.Join(wanted, ",") != strings.Join(existing, ",") {
		return ErrValidation
	}
	tx, err := appdb.BeginWrite(ctx, s.db)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE board_columns SET position = position + 1000000, updated_at=CURRENT_TIMESTAMP`); err != nil {
		return err
	}
	for index, id := range ids {
		if _, err := tx.ExecContext(ctx, `UPDATE board_columns SET position = $2, updated_at=CURRENT_TIMESTAMP WHERE id = $1`, id, (index+1)*100); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Service) DeleteColumn(ctx context.Context, id string) error {
	var selected bool
	if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM archive_policy WHERE done_column_id=$1)`, id).Scan(&selected); err != nil {
		return err
	}
	if selected {
		return ErrDoneColumn
	}

	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM cards WHERE column_id = $1`, id).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return ErrColumnNotEmpty
	}
	result, err := s.db.ExecContext(ctx, `DELETE FROM board_columns WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) ListEpics(ctx context.Context, includeArchived bool) ([]Epic, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT e.default_assignee_id,e.id,e.name,e.description,e.color,e.is_archived,e.version,(SELECT count(*) FROM cards rc WHERE rc.epic_id=e.id AND rc.is_archived AND rc.archive_batch_id=e.archive_batch_id),e.created_at,e.updated_at,
		       (SELECT count(*) FROM cards c WHERE c.epic_id=e.id),
		       (SELECT count(*)
		          FROM cards c JOIN board_columns bc ON bc.id=c.column_id
		         WHERE c.epic_id=e.id
		           AND bc.id=(SELECT done_column_id FROM archive_policy))
		FROM epics e WHERE $1 OR NOT e.is_archived
		ORDER BY e.is_archived,lower(e.name),e.id`, includeArchived)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Epic, 0)
	for rows.Next() {
		var item Epic
		if err := rows.Scan(&item.DefaultAssigneeID, &item.ID, &item.Name, &item.Description, &item.Color, &item.IsArchived, &item.Version, &item.RestorableCards, &item.CreatedAt, &item.UpdatedAt, &item.CardCount, &item.CompletedCardCount); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Service) GetEpic(ctx context.Context, id string) (Epic, error) {
	var item Epic
	err := s.db.QueryRowContext(ctx, `
		SELECT e.default_assignee_id,e.id,e.name,e.description,e.color,e.is_archived,e.version,(SELECT count(*) FROM cards rc WHERE rc.epic_id=e.id AND rc.is_archived AND rc.archive_batch_id=e.archive_batch_id),e.created_at,e.updated_at,
		       (SELECT count(*) FROM cards c WHERE c.epic_id=e.id),
		       (SELECT count(*)
		          FROM cards c JOIN board_columns bc ON bc.id=c.column_id
		         WHERE c.epic_id=e.id
		           AND bc.id=(SELECT done_column_id FROM archive_policy))
		FROM epics e WHERE e.id=$1`, id).Scan(
		&item.DefaultAssigneeID, &item.ID, &item.Name, &item.Description, &item.Color, &item.IsArchived, &item.Version, &item.RestorableCards,
		&item.CreatedAt, &item.UpdatedAt, &item.CardCount, &item.CompletedCardCount,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Epic{}, ErrNotFound
	}
	return item, err
}

type EpicSaveOptions struct {
	DefaultAssigneeID *string
	ExpectedVersion   int64
	Actor             archive.Actor
	RestoreMode       string
}

func (s *Service) SaveEpic(ctx context.Context, id, name, color string, description *string, archived bool, options ...EpicSaveOptions) (Epic, error) {
	if strings.TrimSpace(name) == "" || !colorPattern.MatchString(color) {
		return Epic{}, ErrValidation
	}
	tx, err := appdb.BeginWrite(ctx, s.db)
	if err != nil {
		return Epic{}, err
	}
	defer tx.Rollback()
	actor := updates.Actor{}
	var assignee *string
	if len(options) > 0 {
		assignee = options[0].DefaultAssigneeID
		if assignee != nil && *assignee != "" {
			var active bool
			if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id=? AND is_active)`, *assignee).Scan(&active); err != nil {
				return Epic{}, err
			}
			if !active {
				return Epic{}, ErrValidation
			}
		}
		actor = updates.Actor{UserID: options[0].Actor.UserID, TokenID: options[0].Actor.TokenID}
	}
	if id == "" {
		if archived {
			return Epic{}, ErrValidation
		}
		id = ids.New()
		_, err := tx.ExecContext(ctx, `INSERT INTO epics(id,name,description,color,is_archived,default_assignee_id) VALUES($1,$2,$3,$4,$5,NULLIF($6,''))`, id, strings.TrimSpace(name), description, color, archived, assignee)
		if err != nil {
			return Epic{}, err
		}
		if err := updates.RecordChange(ctx, tx, actor, "project", id, "created", updates.Snapshot{}); err != nil {
			return Epic{}, err
		}
	} else {
		if len(options) != 1 || options[0].ExpectedVersion < 1 {
			return Epic{}, ErrValidation
		}
		var version int64
		if err := tx.QueryRowContext(ctx, `SELECT version FROM epics WHERE id=$1`, id).Scan(&version); errors.Is(err, sql.ErrNoRows) {
			return Epic{}, ErrNotFound
		} else if err != nil {
			return Epic{}, err
		}
		if version != options[0].ExpectedVersion {
			return Epic{}, ErrVersionConflict
		}

		var currentArchived bool
		var oldName, oldColor string
		var oldDescription sql.NullString
		if err := tx.QueryRowContext(ctx, `SELECT is_archived,name,color,description FROM epics WHERE id=$1`, id).Scan(&currentArchived, &oldName, &oldColor, &oldDescription); err != nil {
			return Epic{}, err
		}
		if currentArchived && (strings.TrimSpace(name) != oldName || color != oldColor || ((description != nil) != oldDescription.Valid) || (description != nil && *description != oldDescription.String)) {
			return Epic{}, archive.ErrReadOnly
		}
		before, err := updates.Capture(ctx, tx, "project", id)
		if err != nil {
			return Epic{}, err
		}
		if currentArchived != archived {
			if err := archive.Project(ctx, tx, options[0].Actor, id, version, archived, options[0].RestoreMode, time.Now()); err != nil {
				return Epic{}, err
			}
			if _, err := tx.ExecContext(ctx, `UPDATE epics SET default_assignee_id=NULLIF(COALESCE($5,default_assignee_id),''),name=$2,description=$3,color=$4 WHERE id=$1`, id, strings.TrimSpace(name), description, color, assignee); err != nil {
				return Epic{}, err
			}
		} else {
			if currentArchived {
				return Epic{}, archive.ErrReadOnly
			}
			if _, err := tx.ExecContext(ctx, `UPDATE epics SET default_assignee_id=NULLIF(COALESCE($5,default_assignee_id),''),name=$2,description=$3,color=$4,version=version+1,updated_at=CURRENT_TIMESTAMP WHERE id=$1`, id, strings.TrimSpace(name), description, color, assignee); err != nil {
				return Epic{}, err
			}
		}

		before.Fields["is_archived"] = archived
		if err := updates.RecordChange(ctx, tx, actor, "project", id, "updated", before); err != nil {
			return Epic{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Epic{}, err
	}
	return s.GetEpic(ctx, id)
}

func (s *Service) ListTags(ctx context.Context) ([]Tag, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, color FROM tags ORDER BY lower(name), id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Tag, 0)
	for rows.Next() {
		var item Tag
		if err := rows.Scan(&item.ID, &item.Name, &item.Color); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Service) SaveTag(ctx context.Context, id, name, color string) (Tag, error) {
	if strings.TrimSpace(name) == "" || !colorPattern.MatchString(color) {
		return Tag{}, ErrValidation
	}
	var tag Tag
	var err error
	if id == "" {
		err = s.db.QueryRowContext(ctx, `INSERT INTO tags (id,name,color) VALUES ($1,$2,$3) RETURNING id,name,color`, ids.New(), strings.TrimSpace(name), color).Scan(&tag.ID, &tag.Name, &tag.Color)
	} else {
		err = s.db.QueryRowContext(ctx, `UPDATE tags SET name=$2,color=$3,updated_at=CURRENT_TIMESTAMP WHERE id=$1 RETURNING id,name,color`, id, strings.TrimSpace(name), color).Scan(&tag.ID, &tag.Name, &tag.Color)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return Tag{}, ErrNotFound
	}
	return tag, err
}

func (s *Service) userGroupIDs(ctx context.Context, userID string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT group_id FROM group_members WHERE user_id=$1 ORDER BY group_id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func WrapValidation(field string) error { return fmt.Errorf("%w: %s", ErrValidation, field) }
