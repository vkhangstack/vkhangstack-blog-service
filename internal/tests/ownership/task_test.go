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
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"

	"github.com/vkhangstack/hexagonal-architecture/internal/adapters/handler"
	"github.com/vkhangstack/hexagonal-architecture/internal/adapters/meili"
	"github.com/vkhangstack/hexagonal-architecture/internal/adapters/repository"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/domain"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/services"
	"github.com/vkhangstack/hexagonal-architecture/internal/logger"
)

// Needs disposable Postgres and Meilisearch instances, given by
// OWNERSHIP_TEST_DSN and OWNERSHIP_TEST_MEILI.
func TestTasksAreScopedToTheirCreatorAndAssignee(t *testing.T) {
	dsn, host := os.Getenv("OWNERSHIP_TEST_DSN"), os.Getenv("OWNERSHIP_TEST_MEILI")
	if dsn == "" || host == "" {
		t.Skip("OWNERSHIP_TEST_DSN and OWNERSHIP_TEST_MEILI are not set")
	}
	if logger.Log == nil {
		logger.Log = logrus.New()
	}
	ctx := context.Background()
	db := bun.NewDB(sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(dsn))), pgdialect.New())
	t.Cleanup(func() { _ = db.Close() })
	_, err := db.NewCreateTable().Model((*domain.Task)(nil)).IfNotExists().Exec(ctx)
	require.NoError(t, err)
	_, err = db.NewTruncateTable().Model((*domain.Task)(nil)).Exec(ctx)
	require.NoError(t, err)

	engine, err := meili.NewMeilisearchAdapter(ctx, meili.MeilisearchConfig{Host: host})
	require.NoError(t, err)
	index := string(domain.SearchEngineIndexNameTasks)
	wait := func(uid int64) {
		t.Helper()
		task, err := engine.GetClient().WaitForTask(uid, 20*time.Millisecond)
		require.NoError(t, err)
		require.EqualValues(t, "succeeded", task.Status, "%+v", task.Error)
	}

	alice, bob := "alice", "bob"
	repo := repository.NewDB(db, nil, nil, nil)
	for id, owner := range map[string]string{"a1": alice, "a2": alice, "b1": bob} {
		owner := owner
		task := &domain.Task{
			ID: id, TaskID: "TASK-" + id, Title: "report " + id, Status: domain.TaskStatusTodo,
			Label: "bug", Priority: domain.TaskPriorityHigh, CreatedBy: &owner,
		}
		_, err := db.NewInsert().Model(task).Exec(ctx)
		require.NoError(t, err)
		info, err := engine.AddDocument(index, task)
		require.NoError(t, err)
		wait(info.TaskUID)
	}

	tasks := handler.NewTaskHandler(services.NewTaskService(repo), services.NewSearchEngineService(engine))
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) { c.Set("user_id", c.GetHeader("X-User")) })
	router.GET("/tasks", tasks.ListTasks)
	router.GET("/tasks/cursor", tasks.ListTasksCursor)
	router.GET("/tasks/statistics", tasks.GetTaskStatistics)
	router.GET("/tasks/search", tasks.SearchTasks)
	router.GET("/tasks/:id", tasks.GetTask)
	router.PUT("/tasks/:id", tasks.UpdateTask)
	router.DELETE("/tasks/:id", tasks.DeleteTask)

	call := func(user, method, path, body string, data any) int {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("X-User", user)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code)
		var got struct {
			Error int             `json:"error"`
			Data  json.RawMessage `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
		if data != nil && got.Error == 0 {
			require.NoError(t, json.Unmarshal(got.Data, data))
		}
		return got.Error
	}
	search := func(user string) []string {
		t.Helper()
		var hits []domain.Task
		require.Zero(t, call(user, http.MethodGet, "/tasks/search?q=report", "", &hits))
		ids := []string{}
		for _, hit := range hits {
			ids = append(ids, hit.ID)
		}
		return ids
	}

	// Without the filter setting, search shows nothing instead of everything.
	require.Empty(t, search(alice))
	info, err := engine.EnableVisibilityFilter(index)
	require.NoError(t, err)
	wait(info.TaskUID)
	require.ElementsMatch(t, []string{"a1", "a2"}, search(alice))
	require.ElementsMatch(t, []string{"b1"}, search(bob))
	require.Empty(t, search(`x" OR created_by = "bob`))

	var stats struct {
		ByStatus   map[string]int `json:"by_status"`
		ByPriority map[string]int `json:"by_priority"`
	}
	require.Zero(t, call(alice, http.MethodGet, "/tasks/statistics", "", &stats))
	require.Equal(t, 2, stats.ByStatus["todo"])
	require.Equal(t, 2, stats.ByPriority["high"])

	// Bob's task is out of reach for Alice, and stays intact.
	require.NotZero(t, call(alice, http.MethodGet, "/tasks/b1", "", nil))
	require.NotZero(t, call(alice, http.MethodPut, "/tasks/b1", `{"title":"stolen"}`, nil))
	require.NotZero(t, call(alice, http.MethodDelete, "/tasks/b1", "", nil))
	var task domain.Task
	require.Zero(t, call(bob, http.MethodGet, "/tasks/b1", "", &task))
	require.Equal(t, "report b1", task.Title)

	// Owners can still change and remove their own.
	require.Zero(t, call(bob, http.MethodPut, "/tasks/b1", `{"title":"renamed"}`, &task))
	require.Equal(t, "renamed", task.Title)

	// An assignee can find and read the task, but not change it.
	carol := "carol"
	list := func(user, query string) []string {
		t.Helper()
		var page struct {
			Total int           `json:"total"`
			Tasks []domain.Task `json:"tasks"`
			Items []domain.Task `json:"items"`
		}
		require.Zero(t, call(user, http.MethodGet, query, "", &page))
		ids := []string{}
		for _, item := range append(page.Tasks, page.Items...) {
			ids = append(ids, item.ID)
		}
		require.Len(t, ids, page.Total)
		return ids
	}
	assign := func(assignee string) {
		t.Helper()
		require.Zero(t, call(bob, http.MethodPut, "/tasks/b1", `{"assignee_id":"`+assignee+`","title":"report b1"}`, &task))
		// The handler indexes in the background; index here to know when it is done.
		info, err := engine.UpdateDocument(index, &task)
		require.NoError(t, err)
		wait(info.TaskUID)
	}
	paths := []string{"/tasks", "/tasks/cursor", "/tasks?status=todo", "/tasks/cursor?created_by=bob"}
	for _, path := range paths {
		require.Empty(t, list(carol, path), path)
	}
	assign(carol)
	for _, path := range paths {
		require.Equal(t, []string{"b1"}, list(carol, path), path)
	}
	require.Empty(t, list(carol, "/tasks?status=done"))
	require.ElementsMatch(t, []string{"a1", "a2"}, list(alice, "/tasks"))
	require.Empty(t, list(alice, "/tasks?created_by=bob"))
	require.Equal(t, []string{"b1"}, search(carol))
	require.ElementsMatch(t, []string{"a1", "a2"}, search(alice))
	require.Zero(t, call(carol, http.MethodGet, "/tasks/b1", "", nil))
	require.NotZero(t, call(carol, http.MethodPut, "/tasks/b1", `{"title":"stolen"}`, nil))
	require.NotZero(t, call(carol, http.MethodDelete, "/tasks/b1", "", nil))
	require.Zero(t, call(bob, http.MethodGet, "/tasks/b1", "", &task))
	require.Equal(t, "report b1", task.Title)

	// Clearing the assignee takes the access away again.
	assign("")
	require.Empty(t, list(carol, "/tasks"))
	require.Empty(t, search(carol))
	require.NotZero(t, call(carol, http.MethodGet, "/tasks/b1", "", nil))

	// The reminder job has no user, and must still be able to save a task.
	unowned := domain.Task{
		ID: "n1", TaskID: "TASK-n1", Title: "unowned", Status: domain.TaskStatusTodo,
		Label: "bug", Priority: domain.TaskPriorityLow,
	}
	_, err = db.NewInsert().Model(&unowned).Exec(ctx)
	require.NoError(t, err)
	_, err = repo.UpdateTask(ctx, unowned.ID, unowned)
	require.NoError(t, err)

	require.Zero(t, call(bob, http.MethodDelete, "/tasks/b1", "", nil))
	require.NotZero(t, call(bob, http.MethodGet, "/tasks/b1", "", nil))
}
