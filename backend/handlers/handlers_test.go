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

type mockConductorRepo struct {
	items        map[uint]*models.Conductor
	nextID       uint
	sucursalRepo *mockSucursalRepo
}

func (m *mockConductorRepo) preload(c *models.Conductor) models.Conductor {
	copyItem := *c
	if s, ok := m.sucursalRepo.items[copyItem.SucursalID]; ok {
		sc := *s
		copyItem.Sucursal = &sc
	}
	return copyItem
}

func (m *mockConductorRepo) FindAll(_ context.Context) ([]models.Conductor, error) {
	out := make([]models.Conductor, 0, len(m.items))
	for _, item := range m.items {
		out = append(out, m.preload(item))
	}
	return out, nil
}

func (m *mockConductorRepo) FindByID(_ context.Context, id uint) (*models.Conductor, error) {
	item, ok := m.items[id]
	if !ok {
		return nil, nil
	}
	copyItem := m.preload(item)
	return &copyItem, nil
}

func (m *mockConductorRepo) Create(_ context.Context, c *models.Conductor) error {
	m.nextID++
	c.ID = m.nextID
	copyItem := *c
	copyItem.Sucursal = nil
	m.items[c.ID] = &copyItem
	*c = m.preload(&copyItem)
	return nil
}

func (m *mockConductorRepo) Update(_ context.Context, c *models.Conductor) error {
	copyItem := *c
	copyItem.Sucursal = nil
	m.items[c.ID] = &copyItem
	*c = m.preload(&copyItem)
	return nil
}

func (m *mockConductorRepo) Delete(_ context.Context, id uint) (bool, error) {
	if _, ok := m.items[id]; !ok {
		return false, nil
	}
	delete(m.items, id)
	return true, nil
}

type mockVehiculoRepo struct {
	items         map[uint]*models.Vehiculo
	nextID        uint
	sucursalRepo  *mockSucursalRepo
	conductorRepo *mockConductorRepo
}

func (m *mockVehiculoRepo) preload(v *models.Vehiculo) models.Vehiculo {
	copyItem := *v
	if s, ok := m.sucursalRepo.items[copyItem.SucursalID]; ok {
		sc := *s
		copyItem.Sucursal = &sc
	}
	if c, ok := m.conductorRepo.items[copyItem.ConductorID]; ok {
		cc := *c
		copyItem.Conductor = &cc
	}
	return copyItem
}

func (m *mockVehiculoRepo) FindAll(_ context.Context) ([]models.Vehiculo, error) {
	out := make([]models.Vehiculo, 0, len(m.items))
	for _, item := range m.items {
		out = append(out, m.preload(item))
	}
	return out, nil
}

func (m *mockVehiculoRepo) FindByID(_ context.Context, id uint) (*models.Vehiculo, error) {
	item, ok := m.items[id]
	if !ok {
		return nil, nil
	}
	copyItem := m.preload(item)
	return &copyItem, nil
}

func (m *mockVehiculoRepo) Create(_ context.Context, v *models.Vehiculo) error {
	m.nextID++
	v.ID = m.nextID
	copyItem := *v
	copyItem.Sucursal = nil
	copyItem.Conductor = nil
	m.items[v.ID] = &copyItem
	*v = m.preload(&copyItem)
	return nil
}

func (m *mockVehiculoRepo) Update(_ context.Context, v *models.Vehiculo) error {
	copyItem := *v
	copyItem.Sucursal = nil
	copyItem.Conductor = nil
	m.items[v.ID] = &copyItem
	*v = m.preload(&copyItem)
	return nil
}

func (m *mockVehiculoRepo) Delete(_ context.Context, id uint) (bool, error) {
	if _, ok := m.items[id]; !ok {
		return false, nil
	}
	delete(m.items, id)
	return true, nil
}

type mockEnvioRepo struct {
	items         map[uint]*models.Envio
	nextID        uint
	vehiculoRepo  *mockVehiculoRepo
	conductorRepo *mockConductorRepo
	sucursalRepo  *mockSucursalRepo
}

func (m *mockEnvioRepo) preload(e *models.Envio) models.Envio {
	copyItem := *e
	if v, ok := m.vehiculoRepo.items[copyItem.VehiculoID]; ok {
		vc := *v
		copyItem.Vehiculo = &vc
	}
	if c, ok := m.conductorRepo.items[copyItem.ConductorID]; ok {
		cc := *c
		copyItem.Conductor = &cc
	}
	if s, ok := m.sucursalRepo.items[copyItem.SucursalID]; ok {
		sc := *s
		copyItem.Sucursal = &sc
	}
	return copyItem
}

func (m *mockEnvioRepo) FindAll(_ context.Context) ([]models.Envio, error) {
	out := make([]models.Envio, 0, len(m.items))
	for _, item := range m.items {
		out = append(out, m.preload(item))
	}
	return out, nil
}

func (m *mockEnvioRepo) FindByID(_ context.Context, id uint) (*models.Envio, error) {
	item, ok := m.items[id]
	if !ok {
		return nil, nil
	}
	copyItem := m.preload(item)
	return &copyItem, nil
}

func (m *mockEnvioRepo) Create(_ context.Context, e *models.Envio) error {
	m.nextID++
	e.ID = m.nextID
	copyItem := *e
	copyItem.Vehiculo = nil
	copyItem.Conductor = nil
	copyItem.Sucursal = nil
	m.items[e.ID] = &copyItem
	*e = m.preload(&copyItem)
	return nil
}

func (m *mockEnvioRepo) Update(_ context.Context, e *models.Envio) error {
	copyItem := *e
	copyItem.Vehiculo = nil
	copyItem.Conductor = nil
	copyItem.Sucursal = nil
	m.items[e.ID] = &copyItem
	*e = m.preload(&copyItem)
	return nil
}

func (m *mockEnvioRepo) Delete(_ context.Context, id uint) (bool, error) {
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
	conductorRepo := &mockConductorRepo{
		items:        make(map[uint]*models.Conductor),
		sucursalRepo: sucursalRepo,
	}
	vehiculoRepo := &mockVehiculoRepo{
		items:         make(map[uint]*models.Vehiculo),
		sucursalRepo:  sucursalRepo,
		conductorRepo: conductorRepo,
	}
	envioRepo := &mockEnvioRepo{
		items:         make(map[uint]*models.Envio),
		vehiculoRepo:  vehiculoRepo,
		conductorRepo: conductorRepo,
		sucursalRepo:  sucursalRepo,
	}

	const testSecret = "test-super-secret-32-chars-minimum"
	authMW := authmw.NewAuthMiddleware(sessionRepo, testSecret, true)
	authHandler := handlers.NewAuthHandler(usuarioRepo, sessionRepo, testSecret, true)
	sucursalHandler := handlers.NewSucursalHandler(sucursalRepo)
	conductorHandler := handlers.NewConductorHandler(conductorRepo, sucursalRepo)
	vehiculoHandler := handlers.NewVehiculoHandler(vehiculoRepo, sucursalRepo, conductorRepo)
	envioHandler := handlers.NewEnvioHandler(envioRepo, vehiculoRepo, conductorRepo, sucursalRepo)

	e := echo.New()
	e.POST("/api/login", authHandler.Login)

	protected := e.Group("/api", authMW.RequireAuth(), authMW.RequireXSRF())
	protected.GET("/me", authHandler.Me)
	protected.POST("/logout", authHandler.Logout)
	protected.GET("/sucursales", sucursalHandler.List)
	protected.POST("/sucursales", sucursalHandler.Create)
	protected.PUT("/sucursales/:id", sucursalHandler.Update)
	protected.DELETE("/sucursales/:id", sucursalHandler.Delete)

	protected.GET("/conductores", conductorHandler.List)
	protected.POST("/conductores", conductorHandler.Create)
	protected.PUT("/conductores/:id", conductorHandler.Update)
	protected.DELETE("/conductores/:id", conductorHandler.Delete)

	protected.GET("/vehiculos", vehiculoHandler.List)
	protected.POST("/vehiculos", vehiculoHandler.Create)
	protected.PUT("/vehiculos/:id", vehiculoHandler.Update)
	protected.DELETE("/vehiculos/:id", vehiculoHandler.Delete)

	protected.GET("/envios", envioHandler.List)
	protected.POST("/envios", envioHandler.Create)
	protected.PUT("/envios/:id", envioHandler.Update)
	protected.DELETE("/envios/:id", envioHandler.Delete)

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

func TestRelationalCRUDFlows(t *testing.T) {
	e, _ := setupTestEcho()

	// Login
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"usuario":"admin","password":"Admin2026*"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on login, got %d", rec.Code)
	}

	cookies := rec.Result().Cookies()
	sessCookie := findCookie(cookies, security.SessionCookieName)
	xsrfCookie := findCookie(cookies, security.XSRFCookieName)

	doJSON := func(method, path, payload string) *httptest.ResponseRecorder {
		var bodyReader *strings.Reader
		if payload != "" {
			bodyReader = strings.NewReader(payload)
		}
		var r *http.Request
		if bodyReader != nil {
			r = httptest.NewRequest(method, path, bodyReader)
			r.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		} else {
			r = httptest.NewRequest(method, path, nil)
		}
		if method != http.MethodGet {
			r.Header.Set(security.XSRFHeaderName, xsrfCookie.Value)
		}
		r.AddCookie(sessCookie)
		r.AddCookie(xsrfCookie)
		rr := httptest.NewRecorder()
		e.ServeHTTP(rr, r)
		return rr
	}

	// 1. Crear Sucursal
	rr := doJSON(http.MethodPost, "/api/sucursales", `{"nombre":"Sede Central","ciudad":"Lima","direccion":"Av. Argentina 1234","telefono":"014567890"}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating sucursal, got %d: %s", rr.Code, rr.Body.String())
	}

	// 2. Crear Conductor con sucursal inválida -> 400
	rr = doJSON(http.MethodPost, "/api/conductores", `{"nombre_completo":"Carlos Pérez","licencia":"Q-123456","telefono":"999888777","sucursal_id":99}`)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 with invalid sucursal_id, got %d", rr.Code)
	}

	// 3. Crear Conductor válido -> 201 + Sucursal preloaded
	rr = doJSON(http.MethodPost, "/api/conductores", `{"nombre_completo":"Carlos Pérez","licencia":"Q-123456","telefono":"999888777","sucursal_id":1}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating conductor, got %d: %s", rr.Code, rr.Body.String())
	}
	var conductor models.Conductor
	if err := json.Unmarshal(rr.Body.Bytes(), &conductor); err != nil || conductor.Sucursal == nil || conductor.Sucursal.Nombre != "Sede Central" {
		t.Fatalf("expected preloaded sucursal in conductor response, got %s", rr.Body.String())
	}

	// 4. Crear Vehiculo -> 201 + Sucursal y Conductor preloaded
	rr = doJSON(http.MethodPost, "/api/vehiculos", `{"placa":"ABC-123","marca":"Volvo FH","capacidad":"4 a 11 t (Camión sencillo)","sucursal_id":1,"conductor_id":1}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating vehiculo, got %d: %s", rr.Code, rr.Body.String())
	}
	var vehiculo models.Vehiculo
	if err := json.Unmarshal(rr.Body.Bytes(), &vehiculo); err != nil || vehiculo.Conductor == nil || vehiculo.Sucursal == nil {
		t.Fatalf("expected preloaded relations in vehiculo response, got %s", rr.Body.String())
	}

	// 5. Crear Envio con estado inválido -> 400
	rr = doJSON(http.MethodPost, "/api/envios", `{"codigo_guia":"GUIA-001","cliente_nombre":"Empresa ACME","ciudad_destino":"Arequipa","estado":"Cancelado","vehiculo_id":1,"conductor_id":1,"sucursal_id":1}`)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 with invalid estado, got %d", rr.Code)
	}

	// 6. Crear Envio válido -> 201 + 3 relaciones preloaded
	rr = doJSON(http.MethodPost, "/api/envios", `{"codigo_guia":"GUIA-001","cliente_nombre":"Empresa ACME","ciudad_destino":"Arequipa","estado":"Pendiente","vehiculo_id":1,"conductor_id":1,"sucursal_id":1}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating envio, got %d: %s", rr.Code, rr.Body.String())
	}
	var envio models.Envio
	if err := json.Unmarshal(rr.Body.Bytes(), &envio); err != nil || envio.Vehiculo == nil || envio.Conductor == nil || envio.Sucursal == nil {
		t.Fatalf("expected all 3 preloaded relations in envio response, got %s", rr.Body.String())
	}

	// 7. Actualizar estado de Envio -> En Ruta -> 200
	rr = doJSON(http.MethodPut, "/api/envios/1", `{"codigo_guia":"GUIA-001","cliente_nombre":"Empresa ACME","ciudad_destino":"Arequipa","estado":"En Ruta","vehiculo_id":1,"conductor_id":1,"sucursal_id":1}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 updating envio, got %d: %s", rr.Code, rr.Body.String())
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &envio); err != nil || envio.Estado != "En Ruta" {
		t.Fatalf("expected estado En Ruta, got %s", rr.Body.String())
	}

	// 8. Listar endpoints
	for _, path := range []string{"/api/conductores", "/api/vehiculos", "/api/envios"} {
		rr = doJSON(http.MethodGet, path, "")
		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200 on GET %s, got %d", path, rr.Code)
		}
	}

	// 9. Eliminar en orden inverso
	for _, path := range []string{"/api/envios/1", "/api/vehiculos/1", "/api/conductores/1"} {
		rr = doJSON(http.MethodDelete, path, "")
		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200 on DELETE %s, got %d: %s", path, rr.Code, rr.Body.String())
		}
	}
}
