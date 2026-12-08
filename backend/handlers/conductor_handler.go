package handlers

import (
	"net/http"
	"strings"

	"logistica-backend/models"
	"logistica-backend/repository"

	"github.com/labstack/echo/v5"
)

type conductorRequest struct {
	NombreCompleto string `json:"nombre_completo"`
	Licencia       string `json:"licencia"`
	Telefono       string `json:"telefono"`
	SucursalID     uint   `json:"sucursal_id"`
}

// ConductorHandler gestiona el CRUD de conductores mediante API REST JSON.
type ConductorHandler struct {
	repo         repository.ConductorRepository
	sucursalRepo repository.SucursalRepository
}

// NewConductorHandler construye ConductorHandler con inyección de dependencias.
func NewConductorHandler(
	repo repository.ConductorRepository,
	sucursalRepo repository.SucursalRepository,
) *ConductorHandler {
	return &ConductorHandler{
		repo:         repo,
		sucursalRepo: sucursalRepo,
	}
}

func normalizeAndValidateConductor(req *conductorRequest) string {
	req.NombreCompleto = strings.TrimSpace(req.NombreCompleto)
	req.Licencia = strings.TrimSpace(req.Licencia)
	req.Telefono = strings.TrimSpace(req.Telefono)

	if req.NombreCompleto == "" || req.Licencia == "" || req.Telefono == "" || req.SucursalID == 0 {
		return "Todos los campos (nombre_completo, licencia, telefono, sucursal_id) son obligatorios"
	}
	return ""
}

// List retorna todos los conductores registrados con su sucursal asociada.
func (h *ConductorHandler) List(c *echo.Context) error {
	conductores, err := h.repo.FindAll(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al listar conductores",
		})
	}
	return c.JSON(http.StatusOK, conductores)
}

// Create registra un nuevo conductor.
func (h *ConductorHandler) Create(c *echo.Context) error {
	var req conductorRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Formato JSON inválido",
		})
	}

	if msg := normalizeAndValidateConductor(&req); msg != "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": msg,
		})
	}

	ctx := c.Request().Context()
	sucursal, err := h.sucursalRepo.FindByID(ctx, req.SucursalID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al verificar la sucursal",
		})
	}
	if sucursal == nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "La sucursal seleccionada no existe",
		})
	}

	conductor := &models.Conductor{
		NombreCompleto: req.NombreCompleto,
		Licencia:       req.Licencia,
		Telefono:       req.Telefono,
		SucursalID:     req.SucursalID,
	}

	if err := h.repo.Create(ctx, conductor); err != nil {
		if isUniqueViolation(err) {
			return c.JSON(http.StatusConflict, map[string]string{
				"error": "Ya existe un conductor registrado con esa licencia",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al crear el conductor",
		})
	}

	return c.JSON(http.StatusCreated, conductor)
}

// Update actualiza un conductor existente por ID.
func (h *ConductorHandler) Update(c *echo.Context) error {
	id, err := parseUintParam(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Identificador de conductor inválido",
		})
	}

	ctx := c.Request().Context()
	existing, err := h.repo.FindByID(ctx, id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al consultar el conductor",
		})
	}
	if existing == nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "Conductor no encontrado",
		})
	}

	var req conductorRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Formato JSON inválido",
		})
	}

	if msg := normalizeAndValidateConductor(&req); msg != "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": msg,
		})
	}

	sucursal, err := h.sucursalRepo.FindByID(ctx, req.SucursalID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al verificar la sucursal",
		})
	}
	if sucursal == nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "La sucursal seleccionada no existe",
		})
	}

	existing.NombreCompleto = req.NombreCompleto
	existing.Licencia = req.Licencia
	existing.Telefono = req.Telefono
	existing.SucursalID = req.SucursalID

	if err := h.repo.Update(ctx, existing); err != nil {
		if isUniqueViolation(err) {
			return c.JSON(http.StatusConflict, map[string]string{
				"error": "Ya existe otro conductor registrado con esa licencia",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al actualizar el conductor",
		})
	}

	return c.JSON(http.StatusOK, existing)
}

// Delete elimina un conductor por ID.
func (h *ConductorHandler) Delete(c *echo.Context) error {
	id, err := parseUintParam(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Identificador de conductor inválido",
		})
	}

	deleted, err := h.repo.Delete(c.Request().Context(), id)
	if err != nil {
		if isForeignKeyViolation(err) {
			return c.JSON(http.StatusConflict, map[string]string{
				"error": "No se puede eliminar el conductor porque tiene vehículos o envíos asignados",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al eliminar el conductor",
		})
	}
	if !deleted {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "Conductor no encontrado",
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Conductor eliminado correctamente",
	})
}
