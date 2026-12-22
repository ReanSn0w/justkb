package mcpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ReanSn0w/justkb/internal/auth"
	"github.com/ReanSn0w/justkb/internal/board"
	"github.com/ReanSn0w/justkb/internal/cards"
	"github.com/ReanSn0w/justkb/internal/testdb"
	"github.com/ReanSn0w/justkb/internal/tokens"
	"github.com/ReanSn0w/justkb/internal/updates"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type bearerTransport struct {
	secret string
	base   http.RoundTripper
}

func (t bearerTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	clone := request.Clone(request.Context())
	clone.Header = request.Header.Clone()
	clone.Header.Set("Authorization", "Bearer "+t.secret)
	return t.base.RoundTrip(clone)
}

func TestMCPIntegration(t *testing.T) {
	db := testdb.Open(t).DB
	ctx := context.Background()
	user, err := auth.NewService(db).CreateAdmin(ctx, "admin", "Admin", "correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	boardService := board.NewService(db)
	group, err := boardService.SaveGroup(ctx, "", "Backend", "#00d1b2", nil)
	if err != nil {
		t.Fatal(err)
	}
	groupID := group.ID
	if err := boardService.SetUserGroups(ctx, user.ID, []string{groupID}); err != nil {
		t.Fatal(err)
	}
	created, err := tokens.NewService(db).Create(ctx, user.ID, "mcp test", []string{"cards:read", "cards:write"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var columnID string
	if err := db.QueryRowContext(ctx, `SELECT id FROM board_columns ORDER BY position LIMIT 1`).Scan(&columnID); err != nil {
		t.Fatal(err)
	}

	httpServer := httptest.NewServer(NewHandler(db))
	defer httpServer.Close()
	response, err := http.Post(httpServer.URL, "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("missing bearer status=%d", response.StatusCode)
	}

	client := mcp.NewClient(&mcp.Implementation{Name: "jkb-test", Version: "1.0.0"}, nil)
	transport := &mcp.StreamableClientTransport{
		Endpoint:             httpServer.URL,
		HTTPClient:           &http.Client{Transport: bearerTransport{secret: created.Secret, base: http.DefaultTransport}},
		DisableStandaloneSSE: true,
	}
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	listed, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed.Tools) != 23 {
		t.Fatalf("tool count=%d", len(listed.Tools))
	}
	currentUser, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "get_current_user", Arguments: map[string]any{}})
	if err != nil || currentUser.IsError {
		t.Fatalf("get_current_user result=%#v err=%v", currentUser, err)
	}
	currentUserJSON, err := json.Marshal(currentUser.StructuredContent)
	if err != nil || !strings.Contains(string(currentUserJSON), user.ID) || !strings.Contains(string(currentUserJSON), groupID) || !strings.Contains(string(currentUserJSON), created.ID) {
		t.Fatalf("get_current_user content=%s err=%v", currentUserJSON, err)
	}
	columns, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_columns", Arguments: map[string]any{}})
	if err != nil || columns.IsError {
		t.Fatalf("list_columns result=%#v err=%v", columns, err)
	}
	project, err := boardService.SaveEpic(ctx, "", "Events", "#112233", nil, false)
	if err != nil {
		t.Fatal(err)
	}
	createdCard, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "create_card", Arguments: map[string]any{"title": "MCP card", "column_id": columnID, "epic_id": project.ID}})
	if err != nil || createdCard.IsError {
		t.Fatalf("create_card result=%#v err=%v", createdCard, err)
	}
	var cardID string
	if err := db.QueryRowContext(ctx, `SELECT id FROM cards WHERE title='MCP card'`).Scan(&cardID); err != nil {
		t.Fatal(err)
	}
	var secondColumnID string
	if err := db.QueryRowContext(ctx, `SELECT id FROM board_columns ORDER BY position LIMIT 1 OFFSET 1`).Scan(&secondColumnID); err != nil {
		t.Fatal(err)
	}
	movedCard, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "move_card", Arguments: map[string]any{"card_id": cardID, "expected_version": 1, "target_column_id": secondColumnID}})
	if err != nil || movedCard.IsError {
		t.Fatalf("move_card result=%#v err=%v", movedCard, err)
	}
	listedMovements, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_card_movements", Arguments: map[string]any{
		"from": time.Now().Add(-time.Hour).Format(time.RFC3339),
		"to":   time.Now().Add(time.Hour).Format(time.RFC3339),
	}})
	if err != nil || listedMovements.IsError {
		t.Fatalf("list_card_movements result=%#v err=%v", listedMovements, err)
	}
	movementsJSON, err := json.Marshal(listedMovements.StructuredContent)
	if err != nil || !strings.Contains(string(movementsJSON), "MCP card") || !strings.Contains(string(movementsJSON), "Admin") || !strings.Contains(string(movementsJSON), secondColumnID) {
		t.Fatalf("list_card_movements content=%s err=%v", movementsJSON, err)
	}
	addedComment, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "add_comment", Arguments: map[string]any{"card_id": cardID, "body": "Use the discussion requirement"}})
	if err != nil || addedComment.IsError {
		t.Fatalf("add_comment result=%#v err=%v", addedComment, err)
	}
	eventPage, err := updates.NewService(db).List(ctx, project.ID, "", 100)
	if err != nil || len(eventPage.Items) != 4 {
		t.Fatalf("MCP events: %+v %v", eventPage, err)
	}
	for i, kind := range []string{"card.created", "card.moved", "comment.created"} {
		e := eventPage.Items[i+1]
		if e.Type != kind || e.ActorTokenID == nil || *e.ActorTokenID != created.ID || e.ActorUserID == nil || *e.ActorUserID != user.ID {
			t.Fatalf("MCP event: %+v", e)
		}
	}
	listedComments, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_comments", Arguments: map[string]any{"card_id": cardID}})
	if err != nil || listedComments.IsError {
		t.Fatalf("list_comments result=%#v err=%v", listedComments, err)
	}
	commentsJSON, err := json.Marshal(listedComments.StructuredContent)
	if err != nil || !strings.Contains(string(commentsJSON), "Use the discussion requirement") {
		t.Fatalf("list_comments content=%s err=%v", commentsJSON, err)
	}
	conflict, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "update_card", Arguments: map[string]any{"card_id": cardID, "expected_version": 99, "title": "Conflict"}})
	if err != nil || !conflict.IsError {
		t.Fatalf("conflict result=%#v err=%v", conflict, err)
	}
	conflictText, ok := conflict.Content[0].(*mcp.TextContent)
	if !ok || !strings.Contains(conflictText.Text, "card_version_conflict") {
		t.Fatalf("conflict content=%#v", conflict.Content)
	}
	var version int64
	if err := db.QueryRowContext(ctx, `SELECT version FROM cards WHERE id=$1`, cardID).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO users(id,username,display_name,password_hash) VALUES ('extra','extra','Extra','unused')`); err != nil {
		t.Fatal(err)
	}
	assigned, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "assign_card", Arguments: map[string]any{
		"card_id": cardID, "expected_version": version, "assignee_ids": []string{user.ID, "extra"},
	}})
	if err != nil || assigned.IsError {
		t.Fatalf("assign_card result=%#v err=%v", assigned, err)
	}
	reported, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_card_movements", Arguments: map[string]any{
		"assignee_id": "extra", "card_id": cardID,
		"from": time.Now().Add(-time.Hour).Format(time.RFC3339),
		"to":   time.Now().Add(time.Hour).Format(time.RFC3339),
	}})
	if err != nil || reported.IsError {
		t.Fatalf("additional assignee report=%#v err=%v", reported, err)
	}
	reportJSON, err := json.Marshal(reported.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	var report cards.MovementPage
	if err := json.Unmarshal(reportJSON, &report); err != nil {
		t.Fatal(err)
	}
	if len(report.Items) != 1 || len(report.Items[0].CurrentAssignees) != 2 || report.Items[0].CurrentAssignees[1].ID != "extra" {
		t.Fatalf("additional assignee report=%s", reportJSON)
	}
	cleared, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "assign_card", Arguments: map[string]any{
		"card_id": cardID, "expected_version": version + 1, "assignee_id": nil,
	}})
	if err != nil || cleared.IsError {
		t.Fatalf("legacy clear result=%#v err=%v", cleared, err)
	}
	var primary string
	if err := db.QueryRowContext(ctx, `SELECT assignee_id FROM cards WHERE id=$1`, cardID).Scan(&primary); err != nil || primary != "extra" {
		t.Fatalf("legacy clear primary=%s err=%v", primary, err)
	}
	var actorTokenID string
	if err := db.QueryRowContext(ctx, `SELECT actor_token_id FROM card_activity WHERE action='created' ORDER BY created_at DESC LIMIT 1`).Scan(&actorTokenID); err != nil {
		t.Fatal(err)
	}
	if actorTokenID != created.ID {
		t.Fatalf("actor token=%s want=%s", actorTokenID, created.ID)
	}
}

func TestMemberProjectWrites(t *testing.T) {
	ctx := context.Background()
	db := testdb.Open(t).DB
	boardService := board.NewService(db)
	user, err := boardService.CreateUser(ctx, "member", "Member", "", "member", "correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	original, err := boardService.SaveEpic(ctx, "", "Existing project", "#112233", nil, false)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(NewHandler(db))
	t.Cleanup(server.Close)

	connect := func(t *testing.T, scope string) *mcp.ClientSession {
		t.Helper()
		token, err := tokens.NewService(db).Create(ctx, user.ID, scope, []string{scope}, nil)
		if err != nil {
			t.Fatal(err)
		}
		client := mcp.NewClient(&mcp.Implementation{Name: "project-test", Version: "1"}, nil)
		session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
			Endpoint: server.URL, DisableStandaloneSSE: true,
			HTTPClient: &http.Client{Transport: bearerTransport{secret: token.Secret, base: http.DefaultTransport}},
		}, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = session.Close() })
		return session
	}
	checkError := func(t *testing.T, session *mcp.ClientSession, params *mcp.CallToolParams, code string) {
		t.Helper()
		result, err := session.CallTool(ctx, params)
		if err != nil || result == nil || !result.IsError || len(result.Content) != 1 {
			t.Fatalf("%s: result = %+v, err = %v", params.Name, result, err)
		}
		message, ok := result.Content[0].(*mcp.TextContent)
		if !ok {
			t.Fatalf("%s: unexpected content: %#v", params.Name, result.Content[0])
		}
		var payload struct {
			Code string `json:"code"`
		}
		if err := json.Unmarshal([]byte(message.Text), &payload); err != nil || payload.Code != code {
			t.Fatalf("%s: expected %q, got %s", params.Name, code, message.Text)
		}
	}

	t.Run("write scope", func(t *testing.T) {
		session := connect(t, "cards:write")
		result, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "create_epic",
			Arguments: map[string]any{"name": "Member project", "epic_id": original.ID, "restore_mode": "", "expected_version": 0},
		})
		if err != nil || result == nil || result.IsError {
			t.Fatalf("create project: result = %+v, err = %v", result, err)
		}
		data, err := json.Marshal(result.StructuredContent)
		if err != nil {
			t.Fatal(err)
		}
		var project board.Epic
		if err := json.Unmarshal(data, &project); err != nil {
			t.Fatal(err)
		}
		if project.ID == "" || project.ID == original.ID || project.Name != "Member project" || project.IsArchived {
			t.Fatalf("unexpected project: %+v", project)
		}
		saved, err := boardService.GetEpic(ctx, original.ID)
		if err != nil || saved.Name != original.Name || saved.Version != original.Version {
			t.Fatalf("original project changed: project = %+v, err = %v", saved, err)
		}

		update := &mcp.CallToolParams{Name: "update_epic", Arguments: map[string]any{"epic_id": original.ID, "name": "Renamed", "expected_version": original.Version}}
		checkError(t, connect(t, "cards:read"), update, "insufficient_scope")
		if result, err := session.CallTool(ctx, update); err != nil || result.IsError {
			t.Fatalf("update project: result = %+v, err = %v", result, err)
		}
		saved, err = boardService.GetEpic(ctx, original.ID)
		if err != nil || saved.Name != "Renamed" || saved.Version != original.Version+1 {
			t.Fatalf("updated project = %+v, err = %v", saved, err)
		}
		checkError(t, session, &mcp.CallToolParams{Name: "update_epic", Arguments: map[string]any{"epic_id": "", "name": "Not a creation", "expected_version": 1}}, "validation_failed")
	})

	t.Run("read scope", func(t *testing.T) {
		checkError(t, connect(t, "cards:read"), &mcp.CallToolParams{
			Name: "create_epic", Arguments: map[string]any{"name": "Read-only project", "restore_mode": "", "expected_version": 0},
		}, "insufficient_scope")
	})
}

func TestArchiveToolsEnforceRoleAndScope(t *testing.T) {
	for _, tc := range []struct {
		name, role        string
		scopes            []string
		readOK, restoreOK bool
	}{
		{"admin", "admin", []string{"cards:read", "cards:write"}, true, true},
		{"member", "member", []string{"cards:read", "cards:write"}, true, true},
		{"read-only", "admin", []string{"cards:read"}, true, false},
		{"write-only", "admin", []string{"cards:write"}, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			db := testdb.Open(t).DB
			user, err := board.NewService(db).CreateUser(ctx, "actor", "Actor", "", tc.role, "correct horse battery staple")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(`INSERT INTO epics(id,name,color,is_archived) VALUES('p','Archived','#112233',1)`); err != nil {
				t.Fatal(err)
			}
			token, err := tokens.NewService(db).Create(ctx, user.ID, "archive test", tc.scopes, nil)
			if err != nil {
				t.Fatal(err)
			}
			server := httptest.NewServer(NewHandler(db))
			defer server.Close()
			client := mcp.NewClient(&mcp.Implementation{Name: "archive-test", Version: "1"}, nil)
			session, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: server.URL, HTTPClient: &http.Client{Transport: bearerTransport{secret: token.Secret, base: http.DefaultTransport}}, DisableStandaloneSSE: true}, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer session.Close()
			result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_archive", Arguments: map[string]any{}})
			if err != nil || result.IsError == tc.readOK {
				t.Fatalf("read result=%+v err=%v", result, err)
			}
			result, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "restore_epic", Arguments: map[string]any{"epic_id": "p", "expected_version": 1, "mode": "project_only"}})
			if err != nil || result.IsError == tc.restoreOK {
				t.Fatalf("restore result=%+v err=%v", result, err)
			}
			if tc.restoreOK {
				var actor string
				if err := db.QueryRow(`SELECT actor_user_id FROM archive_events WHERE entity_id='p'`).Scan(&actor); err != nil || actor != user.ID {
					t.Fatalf("actor=%s err=%v", actor, err)
				}
			}
		})
	}
}
