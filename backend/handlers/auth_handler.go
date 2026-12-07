package handlers

import (
	"net/http"
	"strings"
	"time"

	authmw "logistica-backend/middleware"
	"logistica-backend/models"
	"logistica-backend/repository"
	"logistica-backend/security"

	"github.com/labstack/echo/v5"
	"golang.org/x/crypto/bcrypt"
)

type loginRequest struct {
	Usuario  string `json:"usuario"`
	Password string `json:"password"`
}

type authUserResponse struct {
	ID      uint   `json:"id"`
	Usuario string `json:"usuario"`
	Nombre  string `json:"nombre"`
	Rol     string `json:"rol"`
}

// AuthHandler gestiona autenticación, validación de sesión activa y logout.
type AuthHandler struct {
	usuarioRepo   repository.UsuarioRepository
	sessionRepo   repository.SessionRepository
	sessionSecret string
	cookieSecure  bool
}

// NewAuthHandler construye AuthHandler con inyección de dependencias.
func NewAuthHandler(
	usuarioRepo repository.UsuarioRepository,
	sessionRepo repository.SessionRepository,
	sessionSecret string,
	cookieSecure bool,
) *AuthHandler {
	return &AuthHandler{
		usuarioRepo:   usuarioRepo,
		sessionRepo:   sessionRepo,
		sessionSecret: sessionSecret,
		cookieSecure:  cookieSecure,
	}
}

// Login autentica usuario/password, regenera el ID de sesión para evitar
// fijación de sesión y emite las cookies session_id y XSRF-TOKEN.
func (h *AuthHandler) Login(c *echo.Context) error {
	var req loginRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Formato de solicitud inválido",
		})
	}

	req.Usuario = strings.TrimSpace(req.Usuario)
	if req.Usuario == "" || req.Password == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Debe ingresar usuario y contraseña",
		})
	}

	ctx := c.Request().Context()
	user, err := h.usuarioRepo.FindByUsuario(ctx, req.Usuario)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error interno al verificar credenciales",
		})
	}

	if user == nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "Credenciales inválidas",
		})
	}

	// Prevención de Session Fixation: si existía una cookie previa válida, se elimina
	// del servidor y siempre se genera un identificador de sesión completamente nuevo.
	if prevCookie, err := c.Cookie(security.SessionCookieName); err == nil && prevCookie.Value != "" {
		if prevID, ok := security.VerifySignedSessionID(prevCookie.Value, h.sessionSecret); ok {
			_ = h.sessionRepo.DeleteByID(ctx, prevID)
		}
	}

	newSessionID, err := security.GenerateRandomToken(32)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "No se pudo generar la sesión",
		})
	}

	xsrfToken, err := security.GenerateRandomToken(32)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "No se pudo generar el token XSRF",
		})
	}

	expiresAt := time.Now().Add(security.SessionTTL)
	session := &models.Session{
		ID:        newSessionID,
		UserID:    user.ID,
		Usuario:   user.Usuario,
		Nombre:    user.Nombre,
		XSRFToken: xsrfToken,
		ExpiresAt: expiresAt,
	}

	if err := h.sessionRepo.Create(ctx, session); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "No se pudo almacenar la sesión",
		})
	}

	signedSessionID := security.SignSessionID(newSessionID, h.sessionSecret)
	security.SetAuthCookies(c, signedSessionID, xsrfToken, expiresAt, h.cookieSecure)

	return c.JSON(http.StatusOK, authUserResponse{
		ID:      user.ID,
		Usuario: user.Usuario,
		Nombre:  user.Nombre,
		Rol:     user.Rol,
	})
}

// Me retorna los datos del usuario autenticado validado contra el backend.
func (h *AuthHandler) Me(c *echo.Context) error {
	session, _ := c.Get(authmw.ContextSessionKey).(*models.Session)
	if session == nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "Sesión no válida",
		})
	}

	user, err := h.usuarioRepo.FindByID(c.Request().Context(), session.UserID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al consultar el usuario",
		})
	}
	if user == nil {
		security.ClearAuthCookies(c, h.cookieSecure)
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "Usuario no encontrado",
		})
	}

	return c.JSON(http.StatusOK, authUserResponse{
		ID:      user.ID,
		Usuario: user.Usuario,
		Nombre:  user.Nombre,
		Rol:     user.Rol,
	})
}

// Logout destruye la sesión en PostgreSQL y expira las cookies de autenticación.
func (h *AuthHandler) Logout(c *echo.Context) error {
	session, _ := c.Get(authmw.ContextSessionKey).(*models.Session)
	if session != nil {
		if err := h.sessionRepo.DeleteByID(c.Request().Context(), session.ID); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"error": "No se pudo cerrar la sesión en el servidor",
			})
		}
	}

	security.ClearAuthCookies(c, h.cookieSecure)
	return c.JSON(http.StatusOK, map[string]string{
		"message": "Sesión cerrada correctamente",
	})
}
