package security

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
)

const (
	SessionCookieName = "session_id"
	XSRFCookieName    = "XSRF-TOKEN"
	XSRFHeaderName    = "X-XSRF-TOKEN"
	SessionTTL        = 8 * time.Hour
)

// GenerateRandomToken genera un token criptográficamente aleatorio en formato hexadecimal.
func GenerateRandomToken(numBytes int) (string, error) {
	b := make([]byte, numBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// SignSessionID firma el identificador de sesión con HMAC-SHA256 usando SESSION_SECRET.
func SignSessionID(sessionID, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(sessionID))
	sig := hex.EncodeToString(mac.Sum(nil))
	return sessionID + "." + sig
}

// VerifySignedSessionID verifica la firma HMAC de la cookie session_id en tiempo constante.
func VerifySignedSessionID(cookieVal, secret string) (string, bool) {
	parts := strings.Split(cookieVal, ".")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", false
	}

	sessionID := parts[0]
	providedSig, err := hex.DecodeString(parts[1])
	if err != nil {
		return "", false
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(sessionID))
	expectedSig := mac.Sum(nil)

	if !hmac.Equal(providedSig, expectedSig) {
		return "", false
	}
	return sessionID, true
}

// SetAuthCookies emite las cookies de sesión (HttpOnly) y XSRF-TOKEN (legible por el cliente).
func SetAuthCookies(c *echo.Context, signedSessionID, xsrfToken string, expiresAt time.Time, secure bool) {
	c.SetCookie(&http.Cookie{
		Name:     SessionCookieName,
		Value:    signedSessionID,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})

	c.SetCookie(&http.Cookie{
		Name:     XSRFCookieName,
		Value:    xsrfToken,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: false,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// ClearAuthCookies expira inmediatamente las cookies de sesión y XSRF en el navegador.
func ClearAuthCookies(c *echo.Context, secure bool) {
	expiredAt := time.Unix(0, 0)

	c.SetCookie(&http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		Expires:  expiredAt,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})

	c.SetCookie(&http.Cookie{
		Name:     XSRFCookieName,
		Value:    "",
		Path:     "/",
		Expires:  expiredAt,
		MaxAge:   -1,
		HttpOnly: false,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}
