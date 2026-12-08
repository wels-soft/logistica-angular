package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"logistica-backend/handlers"
	authmw "logistica-backend/middleware"
	"logistica-backend/models"
	"logistica-backend/repository"
	"logistica-backend/security"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Carga opcional de archivo .env en desarrollo (en producción se usan variables del entorno).
	_ = godotenv.Load()
	_ = godotenv.Load("../.env")

	dbDSN := strings.TrimSpace(os.Getenv("DB_DSN"))
	sessionSecret := strings.TrimSpace(os.Getenv("SESSION_SECRET"))
	allowedOrigin := strings.TrimSpace(os.Getenv("ALLOWED_ORIGIN"))
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8086"
	}

	if dbDSN == "" || sessionSecret == "" || allowedOrigin == "" {
		log.Fatal("Faltan variables de entorno obligatorias: DB_DSN, SESSION_SECRET y ALLOWED_ORIGIN")
	}

	cookieSecure := !strings.EqualFold(strings.TrimSpace(os.Getenv("COOKIE_SECURE")), "false")

	db, err := gorm.Open(postgres.Open(dbDSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("No se pudo conectar a PostgreSQL: %v", err)
	}

	if err := models.AutoMigrateAndSeed(db); err != nil {
		log.Fatalf("Error en migración o seeder de base de datos: %v", err)
	}

	// Inyección de dependencias
	usuarioRepo := repository.NewUsuarioRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	sucursalRepo := repository.NewSucursalRepository(db)
	conductorRepo := repository.NewConductorRepository(db)
	vehiculoRepo := repository.NewVehiculoRepository(db)
	envioRepo := repository.NewEnvioRepository(db)

	authMiddleware := authmw.NewAuthMiddleware(sessionRepo, sessionSecret, cookieSecure)
	authHandler := handlers.NewAuthHandler(usuarioRepo, sessionRepo, sessionSecret, cookieSecure)
	sucursalHandler := handlers.NewSucursalHandler(sucursalRepo)
	conductorHandler := handlers.NewConductorHandler(conductorRepo, sucursalRepo)
	vehiculoHandler := handlers.NewVehiculoHandler(vehiculoRepo, sucursalRepo, conductorRepo)
	envioHandler := handlers.NewEnvioHandler(envioRepo, vehiculoRepo, conductorRepo, sucursalRepo)

	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     parseAllowedOrigins(allowedOrigin),
		AllowCredentials: true,
		AllowMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodDelete,
			http.MethodOptions,
		},
		AllowHeaders: []string{
			echo.HeaderOrigin,
			echo.HeaderContentType,
			echo.HeaderAccept,
			security.XSRFHeaderName,
		},
	}))

	// Endpoints públicos
	e.GET("/api/health", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})
	e.POST("/api/login", authHandler.Login)

	// Endpoints protegidos por sesión HttpOnly + validación XSRF en mutaciones
	protected := e.Group("/api", authMiddleware.RequireAuth(), authMiddleware.RequireXSRF())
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

	log.Printf("Backend API iniciado en puerto :%s (CORS: %s, CookieSecure: %v)", port, allowedOrigin, cookieSecure)
	if err := e.Start(":" + port); err != nil {
		log.Fatalf("Error al iniciar el servidor Echo: %v", err)
	}
}

func parseAllowedOrigins(raw string) []string {
	parts := strings.Split(raw, ",")
	origins := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}
	return origins
}
