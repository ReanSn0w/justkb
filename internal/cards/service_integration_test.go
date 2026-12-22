package cards

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/ReanSn0w/justkb/internal/archive"
	"github.com/ReanSn0w/justkb/internal/auth"
	"github.com/ReanSn0w/justkb/internal/board"
	"github.com/ReanSn0w/justkb/internal/maintenance"
	"github.com/ReanSn0w/justkb/internal/testdb"
)

func TestCardLifecycleIntegration(t *testing.T) {
	db := testdb.Open(t).DB
	ctx := context.Background()
	user, err := auth.NewService(db).CreateAdmin(ctx, "admin", "Admin", "correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	var firstColumn, secondColumn string
	if err := db.QueryRowContext(ctx, `SELECT id FROM board_columns ORDER BY position LIMIT 1`).Scan(&firstColumn); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `SELECT id FROM board_columns ORDER BY position LIMIT 1 OFFSET 1`).Scan(&secondColumn); err != nil {
		t.Fatal(err)
	}
	tag, err := board.NewService(db).SaveTag(ctx, "", "bug", "#CC0000")
	if err != nil {
		t.Fatal(err)
	}
	tagID := tag.ID
	group, err := board.NewService(db).SaveGroup(ctx, "", "Backend", "#3366FF", nil)
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(db)
	actor := Actor{UserID: user.ID}
	card, err := service.Create(ctx, actor, CreateInput{Title: "Fix login", ColumnID: firstColumn, GroupID: group.ID, TagIDs: []string{tagID}})
	if err != nil {
		t.Fatal(err)
	}
	if card.Number != 1 || len(card.TagIDs) != 1 || len(card.Tags) != 1 || card.Tags[0].Name != "bug" || card.Group == nil || card.Group.Color != "#3366FF" || card.Version != 1 {
		t.Fatalf("card = %#v", card)
	}
	second, err := service.Create(ctx, actor, CreateInput{Title: "Second tagged card", ColumnID: firstColumn, TagIDs: []string{tagID}})
	if err != nil {
		t.Fatal(err)
	}
	page, err := service.List(ctx, Filters{TagIDs: []string{tagID}, Limit: 1})
	if err != nil || len(page.Items) != 1 || page.Items[0].ID != second.ID || page.NextCursor == "" {
		t.Fatalf("page=%#v err=%v", page, err)
	}
	nextPage, err := service.List(ctx, Filters{TagIDs: []string{tagID}, Limit: 1, Cursor: page.NextCursor})
	if err != nil || len(nextPage.Items) != 1 || nextPage.Items[0].ID != card.ID {
		t.Fatalf("next page=%#v err=%v", nextPage, err)
	}
	title := "Fix secure login"
	updated, err := service.Update(ctx, actor, card.ID, UpdateInput{ExpectedVersion: card.Version, Title: &title})
	if err != nil || updated.Version != 2 {
		t.Fatalf("updated=%#v err=%v", updated, err)
	}
	if _, err := service.Update(ctx, actor, card.ID, UpdateInput{ExpectedVersion: 1, Title: &title}); !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("conflict err=%v", err)
	}
	moved, err := service.Move(ctx, actor, card.ID, MoveInput{ExpectedVersion: updated.Version, TargetColumnID: secondColumn})
	if err != nil || moved.ColumnID != secondColumn || moved.Version != 3 {
		t.Fatalf("moved=%#v err=%v", moved, err)
	}
	movedAgain, err := service.Move(ctx, actor, card.ID, MoveInput{ExpectedVersion: moved.Version, TargetColumnID: firstColumn})
	if err != nil || movedAgain.ColumnID != firstColumn || movedAgain.Version != 4 {
		t.Fatalf("moved again=%#v err=%v", movedAgain, err)
	}
	movements, err := service.ListMovements(ctx, MovementFilters{From: time.Now().Add(-time.Hour), To: time.Now().Add(time.Hour), ActorUserID: user.ID, Limit: 1})
	if err != nil || len(movements.Items) != 1 || movements.NextCursor == "" || movements.Items[0].CardTitle != "Fix secure login" || movements.Items[0].Actor.DisplayName != "Admin" {
		t.Fatalf("movements=%#v err=%v", movements, err)
	}
	nextMovements, err := service.ListMovements(ctx, MovementFilters{From: movements.PeriodFrom, To: movements.PeriodTo, ActorUserID: user.ID, Limit: 1, Cursor: movements.NextCursor})
	if err != nil || len(nextMovements.Items) != 1 || nextMovements.Items[0].ID == movements.Items[0].ID {
		t.Fatalf("next movements=%#v err=%v", nextMovements, err)
	}
	archived, err := service.SetArchived(ctx, actor, card.ID, movedAgain.Version, true)
	if err != nil || !archived.IsArchived {
		t.Fatalf("archived=%#v err=%v", archived, err)
	}
	activity, err := service.Activity(ctx, card.ID, 20)
	if err != nil || len(activity) != 5 {
		t.Fatalf("activity=%#v err=%v", activity, err)
	}
}

func TestCardOrderingIntegration(t *testing.T) {
	db := testdb.Open(t).DB
	ctx := context.Background()
	user, err := auth.NewService(db).CreateAdmin(ctx, "order-admin", "Order Admin", "correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	var firstColumn, secondColumn string
	if err := db.QueryRowContext(ctx, `SELECT id FROM board_columns ORDER BY position LIMIT 1`).Scan(&firstColumn); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `SELECT id FROM board_columns ORDER BY position LIMIT 1 OFFSET 1`).Scan(&secondColumn); err != nil {
		t.Fatal(err)
	}
	service := NewService(db)
	actor := Actor{UserID: user.ID}
	first, err := service.Create(ctx, actor, CreateInput{Title: "First", ColumnID: firstColumn})
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.Create(ctx, actor, CreateInput{Title: "Second", ColumnID: firstColumn})
	if err != nil {
		t.Fatal(err)
	}
	third, err := service.Create(ctx, actor, CreateInput{Title: "Third", ColumnID: firstColumn})
	if err != nil {
		t.Fatal(err)
	}
	page, err := service.List(ctx, Filters{ColumnID: firstColumn, Limit: 2})
	if err != nil || len(page.Items) != 2 || page.Items[0].ID != third.ID || page.Items[1].ID != second.ID || page.NextCursor == "" {
		t.Fatalf("first page=%#v err=%v", page, err)
	}
	nextPage, err := service.List(ctx, Filters{ColumnID: firstColumn, Limit: 2, Cursor: page.NextCursor})
	if err != nil || len(nextPage.Items) != 1 || nextPage.Items[0].ID != first.ID {
		t.Fatalf("next page=%#v err=%v", nextPage, err)
	}

	moved, err := service.Move(ctx, actor, first.ID, MoveInput{
		ExpectedVersion: first.Version,
		TargetColumnID:  secondColumn,
	})
	if err != nil || moved.ColumnID != secondColumn {
		t.Fatalf("move between columns=%#v err=%v", moved, err)
	}
	moved, err = service.Move(ctx, actor, first.ID, MoveInput{
		ExpectedVersion: moved.Version,
		TargetColumnID:  firstColumn,
		BeforeCardID:    third.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	moved, err = service.Move(ctx, actor, first.ID, MoveInput{
		ExpectedVersion: moved.Version,
		TargetColumnID:  firstColumn,
		AfterCardID:     second.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	ordered, err := service.List(ctx, Filters{ColumnID: firstColumn, Limit: 10})
	if err != nil || len(ordered.Items) != 3 || ordered.Items[0].ID != third.ID || ordered.Items[1].ID != second.ID || ordered.Items[2].ID != first.ID {
		t.Fatalf("ordered=%#v err=%v", ordered, err)
	}
}

func TestMultipleAssigneesKeepLegacyWritesAndFiltersCompatible(t *testing.T) {
	db := testdb.Open(t).DB
	ctx := context.Background()
	if _, err := db.Exec(`INSERT INTO users(id,username,display_name,password_hash,is_active)
		VALUES ('first','first','First','unused',0), ('second','second','Second','unused',1),
		       ('third','third','Third','unused',1)`); err != nil {
		t.Fatal(err)
	}
	var columnID string
	if err := db.QueryRow(`SELECT id FROM board_columns ORDER BY position LIMIT 1`).Scan(&columnID); err != nil {
		t.Fatal(err)
	}
	service := NewService(db)
	actor := Actor{UserID: "second"}
	card, err := service.Create(ctx, actor, CreateInput{Title: "Existing", ColumnID: columnID, AssigneeID: "first"})
	if err != nil || !slices.Equal(card.AssigneeIDs, []string{"first"}) {
		t.Fatalf("legacy create: %#v, %v", card, err)
	}
	card, err = service.Update(ctx, actor, card.ID, UpdateInput{ExpectedVersion: card.Version, AssigneeIDs: []string{"first", "second", "third"}})
	if err != nil || !slices.Equal(card.AssigneeIDs, []string{"first", "second", "third"}) || card.Assignee == nil || card.Assignee.ID != "first" {
		t.Fatalf("set assignees: %#v, %v", card, err)
	}
	for _, filter := range []string{"second", "me"} {
		page, err := service.List(ctx, Filters{AssigneeID: filter, CurrentUserID: "second"})
		if err != nil || len(page.Items) != 1 || page.Items[0].ID != card.ID {
			t.Fatalf("filter %s: %#v, %v", filter, page, err)
		}
	}
	title := "Preserve all assignees"
	card, err = service.Update(ctx, actor, card.ID, UpdateInput{ExpectedVersion: card.Version, Title: &title})
	if err != nil || !slices.Equal(card.AssigneeIDs, []string{"first", "second", "third"}) {
		t.Fatalf("unrelated update: %#v, %v", card, err)
	}
	for _, ids := range [][]string{{"missing"}, {"second", "second"}} {
		if _, err := service.Update(ctx, actor, card.ID, UpdateInput{ExpectedVersion: card.Version, AssigneeIDs: ids}); !errors.Is(err, ErrValidation) {
			t.Fatalf("invalid assignees: %v", err)
		}
	}
	clearPrimary := ""
	card, err = service.Update(ctx, actor, card.ID, UpdateInput{ExpectedVersion: card.Version, AssigneeID: &clearPrimary})
	if err != nil || !slices.Equal(card.AssigneeIDs, []string{"second", "third"}) || card.Assignee == nil || card.Assignee.ID != "second" {
		t.Fatalf("legacy clear: %#v, %v", card, err)
	}
	if _, err := service.Update(ctx, actor, card.ID, UpdateInput{ExpectedVersion: card.Version - 1, AssigneeIDs: []string{}}); !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("stale clear: %v", err)
	}
	card, err = service.Update(ctx, actor, card.ID, UpdateInput{ExpectedVersion: card.Version, AssigneeIDs: []string{}})
	if err != nil || len(card.AssigneeIDs) != 0 || card.Assignee != nil {
		t.Fatalf("clear all: %#v, %v", card, err)
	}
	page, err := service.List(ctx, Filters{AssigneeID: "none"})
	if err != nil || len(page.Items) != 1 || page.Items[0].ID != card.ID {
		t.Fatalf("filter none: %#v, %v", page, err)
	}
}

func TestMovementReportIncludesAdditionalAssignees(t *testing.T) {
	db := testdb.Open(t).DB
	ctx := context.Background()
	if _, err := db.Exec(`INSERT INTO users(id,username,display_name,password_hash,is_active)
 VALUES ('primary','primary','Primary','unused',1), ('additional','additional','Additional','unused',1), ('other','other','Other','unused',1)`); err != nil {
		t.Fatal(err)
	}
	var columnID string
	if err := db.QueryRow(`SELECT id FROM board_columns ORDER BY position LIMIT 1`).Scan(&columnID); err != nil {
		t.Fatal(err)
	}
	service := NewService(db)
	actor := Actor{UserID: "primary"}
	card, err := service.Create(ctx, actor, CreateInput{Title: "Shared work", ColumnID: columnID, AssigneeIDs: []string{"primary", "additional"}})
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		card, err = service.Move(ctx, actor, card.ID, MoveInput{ExpectedVersion: card.Version, TargetColumnID: columnID})
		if err != nil {
			t.Fatal(err)
		}
	}
	filters := MovementFilters{From: time.Now().Add(-time.Hour), To: time.Now().Add(time.Hour)}
	for _, id := range []string{"", "primary", "additional"} {
		t.Run("assignee="+id, func(t *testing.T) {
			f := filters
			f.AssigneeID = id
			f.Limit = 1
			page, err := service.ListMovements(ctx, f)
			if err != nil {
				t.Fatal(err)
			}
			if len(page.Items) != 1 || page.NextCursor == "" {
				t.Fatalf("page=%#v", page)
			}
			first := page.Items[0]
			if first.CurrentAssignee == nil || first.CurrentAssignee.ID != "primary" || len(first.CurrentAssignees) != 2 || first.CurrentAssignees[0].ID != "primary" || first.CurrentAssignees[1].ID != "additional" {
				t.Fatalf("movement=%#v", first)
			}
			f.Cursor = page.NextCursor
			next, err := service.ListMovements(ctx, f)
			if err != nil {
				t.Fatal(err)
			}
			if len(next.Items) != 1 || next.Items[0].ID == first.ID || next.NextCursor != "" {
				t.Fatalf("next=%#v", next)
			}
		})
	}
	filters.AssigneeID = "other"
	page, err := service.ListMovements(ctx, filters)
	if err != nil || len(page.Items) != 0 {
		t.Fatalf("unrelated assignee: page=%#v err=%v", page, err)
	}
	_, err = service.Update(ctx, actor, card.ID, UpdateInput{ExpectedVersion: card.Version, AssigneeIDs: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	filters.AssigneeID = "additional"
	page, err = service.ListMovements(ctx, filters)
	if err != nil || len(page.Items) != 0 {
		t.Fatalf("removed assignee: page=%#v err=%v", page, err)
	}
	filters.AssigneeID = ""
	page, err = service.ListMovements(ctx, filters)
	if err != nil || len(page.Items) != 2 {
		t.Fatalf("unassigned movements: page=%#v err=%v", page, err)
	}
	for _, movement := range page.Items {
		if movement.CurrentAssignee != nil || movement.CurrentAssignees == nil || len(movement.CurrentAssignees) != 0 {
			t.Fatalf("unassigned movement=%#v", movement)
		}
	}
}

func TestColumnTimerOnlyChangesOnEntry(t *testing.T) {
	db := testdb.Open(t).DB
	ctx := context.Background()
	user, err := auth.NewService(db).CreateAdmin(ctx, "timer", "Timer", "correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(db)
	actor := Actor{UserID: user.ID}
	var done, other string
	if err := db.QueryRow(`SELECT done_column_id FROM archive_policy`).Scan(&done); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT id FROM board_columns WHERE id<>$1 LIMIT 1`, done).Scan(&other); err != nil {
		t.Fatal(err)
	}
	c, err := service.Create(ctx, actor, CreateInput{Title: "Timer", ColumnID: done})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE cards SET column_entered_at='2020-01-01 00:00:00' WHERE id=$1`, c.ID); err != nil {
		t.Fatal(err)
	}
	c, err = service.Move(ctx, actor, c.ID, MoveInput{ExpectedVersion: c.Version, TargetColumnID: done})
	if err != nil {
		t.Fatal(err)
	}
	description := "Changed"
	c, err = service.Update(ctx, actor, c.ID, UpdateInput{ExpectedVersion: c.Version, Description: &description})
	if err != nil {
		t.Fatal(err)
	}
	var before time.Time
	if err := db.QueryRow(`SELECT column_entered_at FROM cards WHERE id=$1`, c.ID).Scan(&before); err != nil || before.Year() != 2020 {
		t.Fatalf("timer reset by edit: %v %v", before, err)
	}
	c, err = service.Move(ctx, actor, c.ID, MoveInput{ExpectedVersion: c.Version, TargetColumnID: other})
	if err != nil {
		t.Fatal(err)
	}
	c, err = service.Move(ctx, actor, c.ID, MoveInput{ExpectedVersion: c.Version, TargetColumnID: done})
	if err != nil {
		t.Fatal(err)
	}
	var after time.Time
	if err := db.QueryRow(`SELECT column_entered_at FROM cards WHERE id=$1`, c.ID).Scan(&after); err != nil || !after.After(before) {
		t.Fatalf("timer not reset: %v %v", after, err)
	}
}

func TestMoveAndAutomaticArchiveSerialize(t *testing.T) {
	db := testdb.Open(t).DB
	ctx := context.Background()
	if _, err := db.Exec(`INSERT INTO users(id,username,display_name,password_hash) VALUES('race','race','Race','unused');UPDATE archive_policy SET cards_enabled=1`); err != nil {
		t.Fatal(err)
	}
	var done, other string
	if err := db.QueryRow(`SELECT done_column_id FROM archive_policy`).Scan(&done); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT id FROM board_columns WHERE id<>$1 LIMIT 1`, done).Scan(&other); err != nil {
		t.Fatal(err)
	}
	s := NewService(db)
	actor := Actor{UserID: "race"}
	for i := 0; i < 10; i++ {
		c, err := s.Create(ctx, actor, CreateInput{Title: "Concurrent", ColumnID: done})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`UPDATE cards SET column_entered_at='2020-01-01' WHERE id=$1`, c.ID); err != nil {
			t.Fatal(err)
		}
		start := make(chan struct{})
		moved := make(chan error, 1)
		archived := make(chan error, 1)
		go func() {
			<-start
			_, err := s.Move(ctx, actor, c.ID, MoveInput{ExpectedVersion: 1, TargetColumnID: other})
			moved <- err
		}()
		go func() { <-start; _, err := archive.NewService(db).RunOnce(ctx, &maintenance.Gate{}); archived <- err }()
		close(start)
		moveErr := <-moved
		if err := <-archived; err != nil {
			t.Fatal(err)
		}
		current, err := s.Get(ctx, c.ID)
		if err != nil {
			t.Fatal(err)
		}
		if current.IsArchived {
			if current.ColumnID != done || !errors.Is(moveErr, archive.ErrReadOnly) {
				t.Fatalf("archive winner: %+v %v", current, moveErr)
			}
		} else if current.ColumnID != other || moveErr != nil {
			t.Fatalf("move winner: %+v %v", current, moveErr)
		}
		var count int
		if err := db.QueryRow(`SELECT count(*) FROM archive_events WHERE entity_id=$1`, c.ID).Scan(&count); err != nil || count > 1 {
			t.Fatalf("duplicate event: %d %v", count, err)
		}
	}
}

func TestChangingCardProjectRefreshesBothCompletionIntervals(t *testing.T) {
	db := testdb.Open(t).DB
	ctx := context.Background()
	s := NewService(db)
	if _, err := db.Exec(`INSERT INTO users(id,username,display_name,password_hash) VALUES('u','u','User','unused');INSERT INTO epics(id,name,color) VALUES('a','A','#112233'),('b','B','#112233');`); err != nil {
		t.Fatal(err)
	}
	var done string
	if err := db.QueryRow(`SELECT done_column_id FROM archive_policy`).Scan(&done); err != nil {
		t.Fatal(err)
	}
	c, err := s.Create(ctx, Actor{UserID: "u"}, CreateInput{Title: "Done", ColumnID: done, EpicID: "a"})
	if err != nil {
		t.Fatal(err)
	}
	next := "b"
	if _, err = s.Update(ctx, Actor{UserID: "u"}, c.ID, UpdateInput{ExpectedVersion: c.Version, EpicID: &next}); err != nil {
		t.Fatal(err)
	}
	var completed int
	if err := db.QueryRow(`SELECT count(*) FROM epics WHERE (id='a' AND completed_since IS NULL) OR (id='b' AND completed_since IS NOT NULL)`).Scan(&completed); err != nil || completed != 2 {
		t.Fatalf("both intervals=%d err=%v", completed, err)
	}
}

func TestProjectAssignmentDefault(t *testing.T) {
	db := testdb.Open(t).DB
	ctx := context.Background()
	user, err := auth.NewService(db).CreateAdmin(ctx, "admin", "Admin", "correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	var column string
	if err = db.QueryRow(`SELECT id FROM board_columns WHERE allow_card_creation LIMIT 1`).Scan(&column); err != nil {
		t.Fatal(err)
	}
	b := board.NewService(db)
	project, err := b.SaveEpic(ctx, "", "Test", "#123456", nil, false, board.EpicSaveOptions{DefaultAssigneeID: &user.ID, Actor: archive.Actor{UserID: user.ID}})
	if err != nil {
		t.Fatal(err)
	}
	create := func(ids []string, want []string) {
		t.Helper()
		c, err := NewService(db).Create(ctx, Actor{UserID: user.ID}, CreateInput{Title: "Task", ColumnID: column, EpicID: project.ID, AssigneeIDs: ids})
		if err != nil || !slices.Equal(c.AssigneeIDs, want) {
			t.Fatalf("got %v want %v err %v", c.AssigneeIDs, want, err)
		}
	}
	create(nil, []string{user.ID})
	create([]string{}, nil)
	empty := ""
	_, err = b.SaveEpic(ctx, project.ID, "Test", "#123456", nil, false, board.EpicSaveOptions{ExpectedVersion: project.Version, DefaultAssigneeID: &empty, Actor: archive.Actor{UserID: user.ID}})
	if err != nil {
		t.Fatal(err)
	}
	create(nil, nil)
}
