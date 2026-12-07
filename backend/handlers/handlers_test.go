package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"logistica-backend/handlers"
	authmw "logistica-backend/middleware"
	"logistica-backend/models"
	"logistica-backend/security"

	"github.com/labstack/echo/v5"
	"golang.org/x/crypto/bcrypt"
)

type mockUsuarioRepo struct {
	users map[string]*models.Usuario
}

func (m *mockUsuarioRepo) FindByUsuario(_ context.Context, usuario string) (*models.Usuario, error) {
	u, ok := m.users[usuario]
	if !ok {
		return nil, nil
	}
	return u, nil
}

func (m *mockUsuarioRepo) FindByID(_ context.Context, id uint) (*models.Usuario, error) {
	for _, u := range m.users {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, nil
}

type mockSessionRepo struct {
	sessions map[string]*models.Session
}

func (m *mockSessionRepo) Create(_ context.Context, s *models.Session) error {
	m.sessions[s.ID] = s
	return nil
}

func (m *mockSessionRepo) FindByID(_ context.Context, id string) (*models.Session, error) {
	s, ok := m.sessions[id]
	if !ok {
		return nil, nil
	}
	return s, nil
}

func (m *mockSessionRepo) DeleteByID(_ context.Context, id string) error {
	delete(m.sessions, id)
	return nil
}

func (m *mockSessionRepo) DeleteExpired(_ context.Context) error {
	now := time.Now()
	for id, s := range m.sessions {
		if now.After(s.ExpiresAt) {
			delete(m.sessions, id)
		}
	}
	return nil
}

type mockSucursalRepo struct {
	items  map[uint]*models.Sucursal
	nextID uint
}

func (m *mockSucursalRepo) FindAll(_ context.Context) ([]models.Sucursal, error) {
	out := make([]models.Sucursal, 0, len(m.items))
	for _, item := range m.items {
		out = append(out, *item)
	}
	return out, nil
}

func (m *mockSucursalRepo) FindByID(_ context.Context, id uint) (*models.Sucursal, error) {
	item, ok := m.items[id]
	if !ok {
		return nil, nil
	}
	copyItem := *item
	return &copyItem, nil
}

func (m *mockSucursalRepo) Create(_ context.Context, s *models.Sucursal) error {
	m.nextID++
	s.ID = m.nextID
	copyItem := *s
	m.items[s.ID] = &copyItem
	return nil
}

func (m *mockSucursalRepo) Update(_ context.Context, s *models.Sucursal) error {
	copyItem := *s
	m.items[s.ID] = &copyItem
	return nil
}

func (m *mockSucursalRepo) Delete(_ context.Context, id uint) (bool, error) {
	if _, ok := m.items[id]; !ok {
		return false, nil
	}
	delete(m.items, id)
	return true, nil
}

func setupTestEcho() (*echo.Echo, *mockSessionRepo) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("Admin2026*"), bcrypt.MinCost)
	usuarioRepo := &mockUsuarioRepo{
		users: map[string]*models.Usuario{
			"admin": {
				ID:           1,
				Usuario:      "admin",
				PasswordHash: string(hash),
				Nombre:       "Administrador WelsSoft",
				Rol:          "admin",
			},
		},
	}
	sessionRepo := &mockSessionRepo{sessions: make(map[string]*models.Session)}
	sucursalRepo := &mockSucursalRepo{items: make(map[uint]*models.Sucursal)}

	const testSecret = "test-super-secret-32-chars-minimum"
	authMW := authmw.NewAuthMiddleware(sessionRepo, testSecret, true)
	authHandler := handlers.NewAuthHandler(usuarioRepo, sessionRepo, testSecret, true)
	sucursalHandler := handlers.NewSucursalHandler(sucursalRepo)

	e := echo.New()
	e.POST("/api/login", authHandler.Login)

	protected := e.Group("/api", authMW.RequireAuth(), authMW.RequireXSRF())
	protected.GET("/me", authHandler.Me)
	protected.POST("/logout", authHandler.Logout)
	protected.GET("/sucursales", sucursalHandler.List)
	protected.POST("/sucursales", sucursalHandler.Create)
	protected.PUT("/sucursales/:id", sucursalHandler.Update)
	protected.DELETE("/sucursales/:id", sucursalHandler.Delete)

	return e, sessionRepo
}

func findCookie(cookies []*http.Cookie, name string) *http.Cookie {
	for _, c := range cookies {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func TestAuthAndSecurityFlows(t *testing.T) {
	e, sessionRepo := setupTestEcho()

	// 1. Login fallido -> 401
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"usuario":"admin","password":"wrong"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on bad login, got %d", rec.Code)
	}

	// 2. Acceso sin sesión -> 401
	req = httptest.NewRequest(http.MethodGet, "/api/sucursales", nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without session, got %d", rec.Code)
	}

	// 3. Login exitoso -> 200 + cookies seguras
	req = httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"usuario":"admin","password":"Admin2026*"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on valid login, got %d: %s", rec.Code, rec.Body.String())
	}

	cookies := rec.Result().Cookies()
	sessCookie1 := findCookie(cookies, security.SessionCookieName)
	xsrfCookie1 := findCookie(cookies, security.XSRFCookieName)
	if sessCookie1 == nil || xsrfCookie1 == nil {
		t.Fatalf("expected session_id and XSRF-TOKEN cookies, got %+v", cookies)
	}
	if !sessCookie1.HttpOnly || !sessCookie1.Secure || sessCookie1.SameSite != http.SameSiteLaxMode || sessCookie1.Path != "/" {
		t.Fatalf("unexpected session_id cookie flags: %+v", sessCookie1)
	}
	if xsrfCookie1.HttpOnly || !xsrfCookie1.Secure || xsrfCookie1.SameSite != http.SameSiteLaxMode || xsrfCookie1.Path != "/" {
		t.Fatalf("unexpected XSRF-TOKEN cookie flags: %+v", xsrfCookie1)
	}

	// 4. Regeneración de session_id en login consecutivo (prevención Session Fixation)
	req = httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"usuario":"admin","password":"Admin2026*"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	req.AddCookie(sessCookie1)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on second login, got %d", rec.Code)
	}
	cookies2 := rec.Result().Cookies()
	sessCookie2 := findCookie(cookies2, security.SessionCookieName)
	xsrfCookie2 := findCookie(cookies2, security.XSRFCookieName)
	if sessCookie2 == nil || sessCookie2.Value == sessCookie1.Value {
		t.Fatalf("expected regenerated session_id on re-login")
	}
	if len(sessionRepo.sessions) != 1 {
		t.Fatalf("expected old session to be replaced, found %d active sessions", len(sessionRepo.sessions))
	}

	// 5. POST sin cabecera X-XSRF-TOKEN -> 403
	body := `{"nombre":"Sede Norte","ciudad":"Bogotá","direccion":"Calle 100 #15-20","telefono":"6015551234"}`
	req = httptest.NewRequest(http.MethodPost, "/api/sucursales", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	req.AddCookie(sessCookie2)
	req.AddCookie(xsrfCookie2)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without X-XSRF-TOKEN header, got %d", rec.Code)
	}

	// 6. CRUD completo con sesión + X-XSRF-TOKEN
	// Create -> 201
	req = httptest.NewRequest(http.MethodPost, "/api/sucursales", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	req.Header.Set(security.XSRFHeaderName, xsrfCookie2.Value)
	req.AddCookie(sessCookie2)
	req.AddCookie(xsrfCookie2)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on create sucursal, got %d: %s", rec.Code, rec.Body.String())
	}
	var created models.Sucursal
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("invalid create JSON response: %v", err)
	}

	// Update -> 200
	updateBody, _ := json.Marshal(map[string]string{
		"nombre":    "Sede Norte Actualizada",
		"ciudad":    "Bogotá",
		"direccion": "Calle 100 #15-99",
		"telefono":  "6015559999",
	})
	req = httptest.NewRequest(http.MethodPut, "/api/sucursales/1", bytes.NewReader(updateBody))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	req.Header.Set(security.XSRFHeaderName, xsrfCookie2.Value)
	req.AddCookie(sessCookie2)
	req.AddCookie(xsrfCookie2)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on update sucursal, got %d: %s", rec.Code, rec.Body.String())
	}

	// Delete -> 200
	req = httptest.NewRequest(http.MethodDelete, "/api/sucursales/1", nil)
	req.Header.Set(security.XSRFHeaderName, xsrfCookie2.Value)
	req.AddCookie(sessCookie2)
	req.AddCookie(xsrfCookie2)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on delete sucursal, got %d", rec.Code)
	}

	// 7. Logout -> 200 + destruye sesión en servidor + 401 al reusar cookie
	req = httptest.NewRequest(http.MethodPost, "/api/logout", nil)
	req.Header.Set(security.XSRFHeaderName, xsrfCookie2.Value)
	req.AddCookie(sessCookie2)
	req.AddCookie(xsrfCookie2)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on logout, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/me", nil)
	req.AddCookie(sessCookie2)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 after logout, got %d", rec.Code)
	}
}
