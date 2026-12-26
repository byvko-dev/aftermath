package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cufee/aftermath/cmd/core"
	"github.com/cufee/aftermath/cmd/frontend/logic/auth"
	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/stretchr/testify/require"
)

type expiredSessionCore struct{ core.Client }

func (expiredSessionCore) Database() database.Client { return expiredSessionDB{} }

type expiredSessionDB struct{ database.Client }

func (expiredSessionDB) FindSession(context.Context, string) (models.Session, error) {
	return models.Session{}, models.ErrSessionExpired
}

func TestExpiredSessionIsLoggedOut(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "session"})

	_, err := newContext(expiredSessionCore{}, httptest.NewRecorder(), request).SessionUser()
	require.ErrorIs(t, err, ErrSessionNotFound)
}
