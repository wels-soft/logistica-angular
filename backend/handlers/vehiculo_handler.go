package handlers

import (
	"net/http"
	"strings"

	"logistica-backend/models"
	"logistica-backend/repository"

	"github.com/labstack/echo/v5"
)

type vehiculoRequest struct {
	Placa       string `json:"placa"`
	Marca       string `json:"marca"`
	Capacidad   string `json:"capacidad"`
	SucursalID  uint   `json:"sucursal_id"`
	ConductorID uint   `json:"conductor_id"`
}

// VehiculoHandler gestiona el CRUD de vehículos mediante API REST JSON.
type VehiculoHandler struct {
	repo          repository.VehiculoRepository
	sucursalRepo  repository.SucursalRepository
	conductorRepo repository.ConductorRepository
}

// NewVehiculoHandler construye VehiculoHandler con inyección de dependencias.
func NewVehiculoHandler(
	repo repository.VehiculoRepository,
	sucursalRepo repository.SucursalRepository,
	conductorRepo repository.ConductorRepository,
) *VehiculoHandler {
	return &VehiculoHandler{
		repo:          repo,
		sucursalRepo:  sucursalRepo,
		conductorRepo: conductorRepo,
	}
}

func normalizeAndValidateVehiculo(req *vehiculoRequest) string {
	req.Placa = strings.TrimSpace(req.Placa)
	req.Marca = strings.TrimSpace(req.Marca)
	req.Capacidad = strings.TrimSpace(req.Capacidad)

	if req.Placa == "" || req.Marca == "" || req.Capacidad == "" || req.SucursalID == 0 || req.ConductorID == 0 {
		return "Todos los campos (placa, marca, capacidad, sucursal_id, conductor_id) son obligatorios"
	}
	return ""
}

// List retorna todos los vehículos registrados con su sucursal y conductor titular.
func (h *VehiculoHandler) List(c *echo.Context) error {
	vehiculos, err := h.repo.FindAll(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al listar vehículos",
		})
	}
	return c.JSON(http.StatusOK, vehiculos)
}

// Create registra un nuevo vehículo.
func (h *VehiculoHandler) Create(c *echo.Context) error {
	var req vehiculoRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Formato JSON inválido",
		})
	}

	if msg := normalizeAndValidateVehiculo(&req); msg != "" {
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

	conductor, err := h.conductorRepo.FindByID(ctx, req.ConductorID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al verificar el conductor",
		})
	}
	if conductor == nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "El conductor seleccionado no existe",
		})
	}

	vehiculo := &models.Vehiculo{
		Placa:       req.Placa,
		Marca:       req.Marca,
		Capacidad:   req.Capacidad,
		SucursalID:  req.SucursalID,
		ConductorID: req.ConductorID,
	}

	if err := h.repo.Create(ctx, vehiculo); err != nil {
		if isUniqueViolation(err) {
			return c.JSON(http.StatusConflict, map[string]string{
				"error": "Ya existe un vehículo registrado con esa placa",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al crear el vehículo",
		})
	}

	return c.JSON(http.StatusCreated, vehiculo)
}

// Update actualiza un vehículo existente por ID.
func (h *VehiculoHandler) Update(c *echo.Context) error {
	id, err := parseUintParam(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Identificador de vehículo inválido",
		})
	}

	ctx := c.Request().Context()
	existing, err := h.repo.FindByID(ctx, id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al consultar el vehículo",
		})
	}
	if existing == nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "Vehículo no encontrado",
		})
	}

	var req vehiculoRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Formato JSON inválido",
		})
	}

	if msg := normalizeAndValidateVehiculo(&req); msg != "" {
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

	conductor, err := h.conductorRepo.FindByID(ctx, req.ConductorID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al verificar el conductor",
		})
	}
	if conductor == nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "El conductor seleccionado no existe",
		})
	}

	existing.Placa = req.Placa
	existing.Marca = req.Marca
	existing.Capacidad = req.Capacidad
	existing.SucursalID = req.SucursalID
	existing.ConductorID = req.ConductorID

	if err := h.repo.Update(ctx, existing); err != nil {
		if isUniqueViolation(err) {
			return c.JSON(http.StatusConflict, map[string]string{
				"error": "Ya existe otro vehículo registrado con esa placa",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al actualizar el vehículo",
		})
	}

	return c.JSON(http.StatusOK, existing)
}

// Delete elimina un vehículo por ID.
func (h *VehiculoHandler) Delete(c *echo.Context) error {
	id, err := parseUintParam(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Identificador de vehículo inválido",
		})
	}

	deleted, err := h.repo.Delete(c.Request().Context(), id)
	if err != nil {
		if isForeignKeyViolation(err) {
			return c.JSON(http.StatusConflict, map[string]string{
				"error": "No se puede eliminar el vehículo porque tiene envíos asociados",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al eliminar el vehículo",
		})
	}
	if !deleted {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "Vehículo no encontrado",
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Vehículo eliminado correctamente",
	})
}
