package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ReanSn0w/justkb/internal/auth"
	"github.com/ReanSn0w/justkb/internal/board"
	"github.com/ReanSn0w/justkb/internal/testdb"
)

func TestRESTContractIntegration(t *testing.T) {
	testDatabase := testdb.Open(t)
	db := testDatabase.DB
	ctx := context.Background()
	if _, err := auth.NewService(db).CreateAdmin(ctx, "admin", "Admin", "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	var columnID string
	if err := db.QueryRowContext(ctx, `SELECT id FROM board_columns ORDER BY position LIMIT 1`).Scan(&columnID); err != nil {
		t.Fatal(err)
	}
	handler := New(Dependencies{
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), StoragePath: t.TempDir(), Database: db, DB: db,
		DatabasePath: testDatabase.Path, AttachmentMaxSize: 1024, CookieSecure: false,
	})

	unauthorized := request(handler, http.MethodGet, "/api/v1/cards", "", nil, "")
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status = %d", unauthorized.Code)
	}
	login := request(handler, http.MethodPost, "/api/v1/auth/login", `{"username":"admin","password":"correct horse battery staple"}`, nil, "")
	if login.Code != http.StatusOK {
		t.Fatalf("login status = %d body=%s", login.Code, login.Body.String())
	}
	var loginPayload struct {
		CSRF string `json:"csrf_token"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &loginPayload); err != nil {
		t.Fatal(err)
	}
	cookies := login.Result().Cookies()
	if len(cookies) != 1 || loginPayload.CSRF == "" {
		t.Fatal("login did not return session and CSRF")
	}
	prefs := request(handler, http.MethodPut, "/api/v1/auth/board-filters", `{"assignee_id":"me","tag_ids":["a"]}`, cookies[0], loginPayload.CSRF)
	me := request(handler, http.MethodGet, "/api/v1/auth/me", "", cookies[0], "")
	if prefs.Code != 200 || !strings.Contains(me.Body.String(), `"board_filters":{"assignee_id":"me","tag_ids":["a"]}`) {
		t.Fatalf("preferences status %d, me %d", prefs.Code, me.Code)
	}
	profile := request(handler, http.MethodPatch, "/api/v1/auth/profile", `{"display_name":"REST Admin"}`, cookies[0], loginPayload.CSRF)
	if profile.Code != http.StatusOK || !strings.Contains(profile.Body.String(), "REST Admin") {
		t.Fatalf("profile status=%d body=%s", profile.Code, profile.Body.String())
	}
	var avatarBody bytes.Buffer
	avatarWriter := multipart.NewWriter(&avatarBody)
	avatarPart, err := avatarWriter.CreateFormFile("file", "avatar.png")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = avatarPart.Write([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
	_ = avatarWriter.Close()
	avatarRequest := httptest.NewRequest(http.MethodPost, "/api/v1/auth/avatar", &avatarBody)
	avatarRequest.Header.Set("Content-Type", avatarWriter.FormDataContentType())
	avatarRequest.Header.Set("X-CSRF-Token", loginPayload.CSRF)
	avatarRequest.AddCookie(cookies[0])
	avatarResponse := httptest.NewRecorder()
	handler.ServeHTTP(avatarResponse, avatarRequest)
	if avatarResponse.Code != http.StatusOK {
		t.Fatalf("avatar upload status=%d body=%s", avatarResponse.Code, avatarResponse.Body.String())
	}
	var avatarUser struct {
		AvatarURL string `json:"avatar_url"`
	}
	if err := json.Unmarshal(avatarResponse.Body.Bytes(), &avatarUser); err != nil || avatarUser.AvatarURL == "" {
		t.Fatalf("avatar response=%s err=%v", avatarResponse.Body.String(), err)
	}
	avatarDownload := request(handler, http.MethodGet, strings.Split(avatarUser.AvatarURL, "?")[0], "", cookies[0], "")
	if avatarDownload.Code != http.StatusOK || avatarDownload.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("avatar download status=%d type=%s", avatarDownload.Code, avatarDownload.Header().Get("Content-Type"))
	}

	unknown := request(handler, http.MethodPost, "/api/v1/cards", `{"title":"Bad","column_id":"`+columnID+`","unknown":true}`, cookies[0], loginPayload.CSRF)
	if unknown.Code != http.StatusBadRequest {
		t.Fatalf("unknown field status = %d", unknown.Code)
	}
	created := request(handler, http.MethodPost, "/api/v1/cards", `{"title":"REST card","column_id":"`+columnID+`"}`, cookies[0], loginPayload.CSRF)
	if created.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	var card struct {
		ID      string `json:"id"`
		Version int64  `json:"version"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &card); err != nil {
		t.Fatal(err)
	}
	conflict := request(handler, http.MethodPatch, "/api/v1/cards/"+card.ID, `{"expected_version":99,"title":"Conflict"}`, cookies[0], loginPayload.CSRF)
	if conflict.Code != http.StatusConflict || !strings.Contains(conflict.Body.String(), "card_version_conflict") {
		t.Fatalf("conflict status=%d body=%s", conflict.Code, conflict.Body.String())
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "notes.txt")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.WriteString(part, "hello attachment")
	_ = writer.Close()
	uploadRequest := httptest.NewRequest(http.MethodPost, "/api/v1/cards/"+card.ID+"/attachments", &body)
	uploadRequest.Header.Set("Content-Type", writer.FormDataContentType())
	uploadRequest.Header.Set("X-CSRF-Token", loginPayload.CSRF)
	uploadRequest.AddCookie(cookies[0])
	upload := httptest.NewRecorder()
	handler.ServeHTTP(upload, uploadRequest)
	if upload.Code != http.StatusCreated {
		t.Fatalf("upload status=%d body=%s", upload.Code, upload.Body.String())
	}

	createdEpic := request(handler, http.MethodPost, "/api/v1/epics", `{"name":"REST EPIC","description":"Project brief","color":"#00d1b2"}`, cookies[0], loginPayload.CSRF)
	if createdEpic.Code != http.StatusCreated {
		t.Fatalf("create epic status=%d body=%s", createdEpic.Code, createdEpic.Body.String())
	}
	var epic struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(createdEpic.Body.Bytes(), &epic); err != nil {
		t.Fatal(err)
	}
	body.Reset()
	writer = multipart.NewWriter(&body)
	part, err = writer.CreateFormFile("file", "brief.txt")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.WriteString(part, "epic attachment")
	_ = writer.Close()
	epicUploadRequest := httptest.NewRequest(http.MethodPost, "/api/v1/epics/"+epic.ID+"/attachments", &body)
	epicUploadRequest.Header.Set("Content-Type", writer.FormDataContentType())
	epicUploadRequest.Header.Set("X-CSRF-Token", loginPayload.CSRF)
	epicUploadRequest.AddCookie(cookies[0])
	epicUpload := httptest.NewRecorder()
	handler.ServeHTTP(epicUpload, epicUploadRequest)
	if epicUpload.Code != http.StatusCreated {
		t.Fatalf("epic upload status=%d body=%s", epicUpload.Code, epicUpload.Body.String())
	}
	detail := request(handler, http.MethodGet, "/api/v1/epics/"+epic.ID, "", cookies[0], "")
	if detail.Code != http.StatusOK || !strings.Contains(detail.Body.String(), "brief.txt") {
		t.Fatalf("epic detail status=%d body=%s", detail.Code, detail.Body.String())
	}
	cardComment := request(handler, http.MethodPost, "/api/v1/cards/"+card.ID+"/comments", `{"body":"Card note"}`, cookies[0], loginPayload.CSRF)
	if cardComment.Code != http.StatusCreated {
		t.Fatalf("card comment status=%d body=%s", cardComment.Code, cardComment.Body.String())
	}
	projectComment := request(handler, http.MethodPost, "/api/v1/epics/"+epic.ID+"/comments", `{"body":"Project note"}`, cookies[0], loginPayload.CSRF)
	if projectComment.Code != http.StatusCreated {
		t.Fatalf("project comment status=%d body=%s", projectComment.Code, projectComment.Body.String())
	}
	comments := request(handler, http.MethodGet, "/api/v1/cards/"+card.ID+"/comments", "", cookies[0], "")
	if comments.Code != http.StatusOK || !strings.Contains(comments.Body.String(), "Card note") {
		t.Fatalf("comments status=%d body=%s", comments.Code, comments.Body.String())
	}
}

func TestMemberProjectLifecycle(t *testing.T) {
	testDatabase := testdb.Open(t)
	db := testDatabase.DB
	if _, err := board.NewService(db).CreateUser(context.Background(), "member", "Member", "", "member", "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	handler := New(Dependencies{
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), StoragePath: t.TempDir(), Database: db, DB: db,
		DatabasePath: testDatabase.Path, AttachmentMaxSize: 1024,
	})

	const path = "/api/v1/epics"
	const payload = `{"name":"Member project","color":"#00d1b2"}`
	unauthorized := request(handler, http.MethodPost, path, payload, nil, "")
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("create without session: status = %d, body = %s", unauthorized.Code, unauthorized.Body.String())
	}

	login := request(handler, http.MethodPost, "/api/v1/auth/login", `{"username":"member","password":"correct horse battery staple"}`, nil, "")
	if login.Code != http.StatusOK {
		t.Fatalf("login: status = %d, body = %s", login.Code, login.Body.String())
	}
	var session struct {
		CSRF string `json:"csrf_token"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	cookies := login.Result().Cookies()
	if len(cookies) != 1 || session.CSRF == "" {
		t.Fatal("login did not return session and CSRF")
	}

	noCSRF := request(handler, http.MethodPost, path, payload, cookies[0], "")
	if noCSRF.Code != http.StatusForbidden || !strings.Contains(noCSRF.Body.String(), `"invalid_csrf"`) {
		t.Fatalf("create without CSRF: status = %d, body = %s", noCSRF.Code, noCSRF.Body.String())
	}

	created := request(handler, http.MethodPost, path, payload, cookies[0], session.CSRF)
	if created.Code != http.StatusCreated {
		t.Fatalf("create: status = %d, body = %s", created.Code, created.Body.String())
	}
	var project board.Epic
	if err := json.Unmarshal(created.Body.Bytes(), &project); err != nil {
		t.Fatal(err)
	}
	if project.ID == "" || project.Name != "Member project" || project.IsArchived {
		t.Fatalf("unexpected project: %+v", project)
	}

	updated := request(handler, http.MethodPatch, path+"/"+project.ID, `{"name":"Renamed","color":"#00d1b2","expected_version":1}`, cookies[0], session.CSRF)
	if updated.Code != http.StatusOK || !strings.Contains(updated.Body.String(), `"name":"Renamed"`) {
		t.Fatalf("update as member: status = %d, body = %s", updated.Code, updated.Body.String())
	}
	url := path + "/" + project.ID
	archive := `{"name":"Renamed","color":"#00d1b2","expected_version":2,"is_archived":true}`
	if r := request(handler, http.MethodPatch, url, archive, cookies[0], ""); r.Code != http.StatusForbidden {
		t.Fatalf("archive without CSRF: %d", r.Code)
	}
	if r := request(handler, http.MethodPatch, url, archive, cookies[0], session.CSRF); r.Code != http.StatusOK {
		t.Fatalf("archive: %d %s", r.Code, r.Body.String())
	}
	if r := request(handler, http.MethodPost, url+"/restore", `{"expected_version":3,"mode":"project_only"}`, cookies[0], session.CSRF); r.Code != http.StatusOK {
		t.Fatalf("restore: %d %s", r.Code, r.Body.String())
	}
	if r := request(handler, http.MethodPatch, url, archive, cookies[0], session.CSRF); r.Code != http.StatusConflict {
		t.Fatalf("stale archive: %d %s", r.Code, r.Body.String())
	}
}

func request(handler http.Handler, method, path, body string, cookie *http.Cookie, csrf string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	if csrf != "" {
		req.Header.Set("X-CSRF-Token", csrf)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	return response
}
