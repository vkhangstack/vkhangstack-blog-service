package ownership

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"

	"github.com/vkhangstack/hexagonal-architecture/internal/adapters/handler"
	"github.com/vkhangstack/hexagonal-architecture/internal/adapters/repository"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/domain"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/services"
	"github.com/vkhangstack/hexagonal-architecture/internal/logger"
)

// Needs a disposable Postgres database, given by OWNERSHIP_TEST_DSN.
func TestNotesAndTimetablesAreScopedToTheirOwner(t *testing.T) {
	dsn := os.Getenv("OWNERSHIP_TEST_DSN")
	if dsn == "" {
		t.Skip("OWNERSHIP_TEST_DSN is not set")
	}
	if logger.Log == nil {
		logger.Log = logrus.New()
	}
	ctx := context.Background()
	db := bun.NewDB(sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(dsn))), pgdialect.New())
	t.Cleanup(func() { _ = db.Close() })
	for _, model := range []any{
		(*domain.Note)(nil), (*domain.NoteTag)(nil), (*domain.Tag)(nil), (*domain.TimetableEntry)(nil),
	} {
		_, err := db.NewCreateTable().Model(model).IfNotExists().Exec(ctx)
		require.NoError(t, err)
		_, err = db.NewTruncateTable().Model(model).Exec(ctx)
		require.NoError(t, err)
	}
	alice, bob := "alice", "bob"
	for id, owner := range map[string]string{"a1": alice, "a2": alice, "b1": bob} {
		owner := owner
		_, err := db.NewInsert().Model(&domain.Note{
			ID: id, Title: id, Status: "ACTIVE", SourceUrl: []string{}, CreatedBy: &owner,
		}).Exec(ctx)
		require.NoError(t, err)
		_, err = db.NewInsert().Model(&domain.TimetableEntry{
			ID: id, AuthorID: owner, CreatedBy: owner, Subject: id, DayOfWeek: 1,
			StartTime: "08:00", EndTime: "09:00", Color: "blue",
		}).Exec(ctx)
		require.NoError(t, err)
	}
	_, err := db.NewInsert().Model(&domain.NoteTag{NoteID: "b1", TagID: "t1"}).Exec(ctx)
	require.NoError(t, err)

	repo := repository.NewDB(db, nil, nil, nil)
	notes := handler.NewNoteHandler(*services.NewNoteService(repo))
	timetables := handler.NewTimetableHandler(services.NewTimetableService(repo))

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) { c.Set("user_id", c.GetHeader("X-User")) })
	router.GET("/notes", notes.ListNotes)
	router.GET("/notes/cursor", notes.ListNotesCursor)
	router.GET("/notes/:id", notes.GetNote)
	router.PUT("/notes/:id", notes.UpdateNote)
	router.DELETE("/notes/:id", notes.DeleteNote)
	router.GET("/timetables", timetables.ListTimetableEntries)
	router.GET("/timetables/cursor", timetables.ListTimetableEntriesCursor)

	call := func(user, method, path, body string) (int, map[string]any) {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("X-User", user)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code)
		var got struct {
			Error int            `json:"error"`
			Data  map[string]any `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
		return got.Error, got.Data
	}

	for path, key := range map[string]string{
		"/notes":                       "notes",
		"/notes?created_by=bob":        "notes",
		"/notes/cursor?limit=10":       "items",
		"/notes/cursor?created_by=bob": "items",
		"/timetables":                  "timetables",
		"/timetables?day_of_week=1":    "timetables",
		"/timetables?page=1&limit=10":  "timetables",
		"/timetables/cursor?limit=10":  "timetables",
	} {
		code, data := call(alice, http.MethodGet, path, "")
		require.Zero(t, code, path)
		require.EqualValues(t, 2, data["total"], path)
		require.Len(t, data[key], 2, path)
	}

	// Bob's note is out of reach for Alice, and stays intact.
	for _, r := range [][2]string{
		{http.MethodGet, ""}, {http.MethodPut, `{"title":"stolen"}`}, {http.MethodDelete, ""},
	} {
		code, _ := call(alice, r[0], "/notes/b1", r[1])
		require.NotZero(t, code, r[0])
	}
	code, data := call(bob, http.MethodGet, "/notes/b1", "")
	require.Zero(t, code)
	require.Equal(t, "b1", data["title"])
	tags, err := db.NewSelect().Model((*domain.NoteTag)(nil)).Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, tags)

	// Owners can still change and remove their own.
	code, _ = call(bob, http.MethodPut, "/notes/b1", `{"title":"renamed"}`)
	require.Zero(t, code)
	_, data = call(bob, http.MethodGet, "/notes/b1", "")
	require.Equal(t, "renamed", data["title"])
	code, _ = call(bob, http.MethodDelete, "/notes/b1", "")
	require.Zero(t, code)
	_, data = call(bob, http.MethodGet, "/notes", "")
	require.EqualValues(t, 0, data["total"])
}
