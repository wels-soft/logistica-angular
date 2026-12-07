package middleware

import (
	"crypto/subtle"
	"net/http"
	"time"

	"logistica-backend/models"
	"logistica-backend/repository"
	"logistica-backend/security"

	"github.com/labstack/echo/v5"
)

const ContextSessionKey = "auth_session"

// AuthMiddleware valida sesiones por cookie HttpOnly y tokens XSRF en peticiones mutadoras.
type AuthMiddleware struct {
	sessionRepo   repository.SessionRepository
	sessionSecret string
	cookieSecure  bool
}

// NewAuthMiddleware construye el middleware de autenticación y XSRF mediante DI.
func NewAuthMiddleware(sessionRepo repository.SessionRepository, sessionSecret string, cookieSecure bool) *AuthMiddleware {
	return &AuthMiddleware{
		sessionRepo:   sessionRepo,
		sessionSecret: sessionSecret,
		cookieSecure:  cookieSecure,
	}
}

// RequireAuth valida la cookie session_id, su firma HMAC, existencia en DB y expiración.
func (m *AuthMiddleware) RequireAuth() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			cookie, err := c.Cookie(security.SessionCookieName)
			if err != nil || cookie.Value == "" {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "Sesión no iniciada o cookie ausente",
				})
			}

			sessionID, ok := security.VerifySignedSessionID(cookie.Value, m.sessionSecret)
			if !ok {
				security.ClearAuthCookies(c, m.cookieSecure)
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "Sesión inválida",
				})
			}

			ctx := c.Request().Context()
			session, err := m.sessionRepo.FindByID(ctx, sessionID)
			if err != nil {
				return c.JSON(http.StatusInternalServerError, map[string]string{
					"error": "Error al validar la sesión",
				})
			}
			if session == nil {
				security.ClearAuthCookies(c, m.cookieSecure)
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "Sesión no encontrada o cerrada",
				})
			}

			if time.Now().After(session.ExpiresAt) {
				_ = m.sessionRepo.DeleteByID(ctx, session.ID)
				security.ClearAuthCookies(c, m.cookieSecure)
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "La sesión ha expirado",
				})
			}

			c.Set(ContextSessionKey, session)
			return next(c)
		}
	}
}

// RequireXSRF valida que toda petición mutadora (POST, PUT, PATCH, DELETE)
// incluya el header X-XSRF-TOKEN coincidente con la cookie XSRF-TOKEN y la sesión.
func (m *AuthMiddleware) RequireXSRF() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			method := c.Request().Method
			if method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions {
				return next(c)
			}

			session, _ := c.Get(ContextSessionKey).(*models.Session)
			if session == nil {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "Sesión no autenticada",
				})
			}

			xsrfCookie, err := c.Cookie(security.XSRFCookieName)
			if err != nil || xsrfCookie.Value == "" {
				return c.JSON(http.StatusForbidden, map[string]string{
					"error": "Cookie XSRF-TOKEN faltante",
				})
			}

			xsrfHeader := c.Request().Header.Get(security.XSRFHeaderName)
			if xsrfHeader == "" {
				return c.JSON(http.StatusForbidden, map[string]string{
					"error": "Cabecera X-XSRF-TOKEN faltante",
				})
			}

			cookieMatchesHeader := subtle.ConstantTimeCompare([]byte(xsrfCookie.Value), []byte(xsrfHeader)) == 1
			sessionMatchesHeader := subtle.ConstantTimeCompare([]byte(session.XSRFToken), []byte(xsrfHeader)) == 1
			if !cookieMatchesHeader || !sessionMatchesHeader {
				return c.JSON(http.StatusForbidden, map[string]string{
					"error": "Token XSRF inválido",
				})
			}

			return next(c)
		}
	}
}
