package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"logistica-backend/models"
	"logistica-backend/repository"

	"github.com/labstack/echo/v5"
)

type sucursalRequest struct {
	Nombre    string `json:"nombre"`
	Ciudad    string `json:"ciudad"`
	Direccion string `json:"direccion"`
	Telefono  string `json:"telefono"`
}

// SucursalHandler gestiona el CRUD de sucursales mediante API REST JSON.
type SucursalHandler struct {
	repo repository.SucursalRepository
}

// NewSucursalHandler construye SucursalHandler con inyección de dependencias.
func NewSucursalHandler(repo repository.SucursalRepository) *SucursalHandler {
	return &SucursalHandler{repo: repo}
}

func normalizeAndValidateSucursal(req *sucursalRequest) string {
	req.Nombre = strings.TrimSpace(req.Nombre)
	req.Ciudad = strings.TrimSpace(req.Ciudad)
	req.Direccion = strings.TrimSpace(req.Direccion)
	req.Telefono = strings.TrimSpace(req.Telefono)

	if req.Nombre == "" || req.Ciudad == "" || req.Direccion == "" || req.Telefono == "" {
		return "Todos los campos (nombre, ciudad, direccion, telefono) son obligatorios"
	}
	return ""
}

// List retorna todas las sucursales registradas.
func (h *SucursalHandler) List(c *echo.Context) error {
	sucursales, err := h.repo.FindAll(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al listar sucursales",
		})
	}
	return c.JSON(http.StatusOK, sucursales)
}

// Create registra una nueva sucursal.
func (h *SucursalHandler) Create(c *echo.Context) error {
	var req sucursalRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Formato JSON inválido",
		})
	}

	if msg := normalizeAndValidateSucursal(&req); msg != "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": msg,
		})
	}

	sucursal := &models.Sucursal{
		Nombre:    req.Nombre,
		Ciudad:    req.Ciudad,
		Direccion: req.Direccion,
		Telefono:  req.Telefono,
	}

	if err := h.repo.Create(c.Request().Context(), sucursal); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al crear la sucursal",
		})
	}

	return c.JSON(http.StatusCreated, sucursal)
}

// Update actualiza una sucursal existente por ID.
func (h *SucursalHandler) Update(c *echo.Context) error {
	id, err := parseUintParam(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Identificador de sucursal inválido",
		})
	}

	ctx := c.Request().Context()
	existing, err := h.repo.FindByID(ctx, id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al consultar la sucursal",
		})
	}
	if existing == nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "Sucursal no encontrada",
		})
	}

	var req sucursalRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Formato JSON inválido",
		})
	}

	if msg := normalizeAndValidateSucursal(&req); msg != "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": msg,
		})
	}

	existing.Nombre = req.Nombre
	existing.Ciudad = req.Ciudad
	existing.Direccion = req.Direccion
	existing.Telefono = req.Telefono

	if err := h.repo.Update(ctx, existing); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al actualizar la sucursal",
		})
	}

	return c.JSON(http.StatusOK, existing)
}

// Delete elimina una sucursal por ID.
func (h *SucursalHandler) Delete(c *echo.Context) error {
	id, err := parseUintParam(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Identificador de sucursal inválido",
		})
	}

	deleted, err := h.repo.Delete(c.Request().Context(), id)
	if err != nil {
		if isForeignKeyViolation(err) {
			return c.JSON(http.StatusConflict, map[string]string{
				"error": "No se puede eliminar la sucursal porque tiene conductores, vehículos o envíos asociados",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al eliminar la sucursal",
		})
	}
	if !deleted {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "Sucursal no encontrada",
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Sucursal eliminada correctamente",
	})
}

func parseUintParam(raw string) (uint, error) {
	val, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || val == 0 {
		return 0, strconv.ErrSyntax
	}
	return uint(val), nil
}
