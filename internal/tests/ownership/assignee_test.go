package ownership

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/vkhangstack/hexagonal-architecture/internal/adapters/handler"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/domain"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/ports"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/services"
)

type fakeAccounts struct {
	ports.AccountRepository
	accounts []*domain.Account
}

func (f fakeAccounts) ListAccounts(context.Context) ([]*domain.Account, error) {
	return f.accounts, nil
}

func TestAssigneesOnlyExposeNamesOfActiveAccounts(t *testing.T) {
	email, phone := "secret@example.com", "0123"
	account := func(id, first, last, username, role, status string) *domain.Account {
		return &domain.Account{
			ID: id, FirstName: first, LastName: last, Username: username,
			Role: role, Status: status, Email: &email, PhoneNumber: &phone,
		}
	}
	list := func(accounts ...*domain.Account) string {
		gin.SetMode(gin.TestMode)
		router := gin.New()
		h := handler.NewAccountHandler(services.NewAccountService(fakeAccounts{accounts: accounts}))
		// Same shape as cmd/routes.go: the static path must win over /:id.
		router.GET("/tasks/assignees", h.ListAssignees)
		router.GET("/tasks/:id", func(c *gin.Context) { c.Status(http.StatusTeapot) })
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tasks/assignees", nil))
		require.Equal(t, http.StatusOK, rec.Code)
		var got struct {
			Data json.RawMessage `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
		return string(got.Data)
	}

	require.JSONEq(t, `[
		{"id": "2", "name": "alice Ng"},
		{"id": "1", "name": "Bob Tran"},
		{"id": "3", "name": "carol"}
	]`, list(
		account("1", "Bob", "Tran", "bob", "staff", "active"),
		account("2", "alice", "Ng", "alice", "admin", "active"),
		account("3", "", "", "carol@example.com", "guest", "active"),
		account("4", "In", "Active", "x", "staff", "inactive"),
		account("5", "In", "Vited", "y", "staff", "invited"),
		account("6", "Sus", "Pended", "z", "staff", "suspended"),
		account("7", "Super", "Admin", "root", "root", "active"),
	))
	require.JSONEq(t, `[]`, list())
}
