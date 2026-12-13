package handlers

import (
	"net/http"
	"strings"

	"logistica-backend/models"
	"logistica-backend/repository"

	"github.com/labstack/echo/v5"
)

type envioRequest struct {
	CodigoGuia    string `json:"codigo_guia"`
	ClienteNombre string `json:"cliente_nombre"`
	CiudadDestino string `json:"ciudad_destino"`
	Estado        string `json:"estado"`
	VehiculoID    uint   `json:"vehiculo_id"`
	ConductorID   uint   `json:"conductor_id"`
	SucursalID    uint   `json:"sucursal_id"`
}

// EnvioHandler gestiona el CRUD de envíos mediante API REST JSON.
type EnvioHandler struct {
	repo          repository.EnvioRepository
	vehiculoRepo  repository.VehiculoRepository
	conductorRepo repository.ConductorRepository
	sucursalRepo  repository.SucursalRepository
}

// NewEnvioHandler construye EnvioHandler con inyección de dependencias.
func NewEnvioHandler(
	repo repository.EnvioRepository,
	vehiculoRepo repository.VehiculoRepository,
	conductorRepo repository.ConductorRepository,
	sucursalRepo repository.SucursalRepository,
) *EnvioHandler {
	return &EnvioHandler{
		repo:          repo,
		vehiculoRepo:  vehiculoRepo,
		conductorRepo: conductorRepo,
		sucursalRepo:  sucursalRepo,
	}
}

func isValidEstadoEnvio(estado string) bool {
	switch estado {
	case "Pendiente", "En Ruta", "Entregado":
		return true
	default:
		return false
	}
}

func normalizeAndValidateEnvio(req *envioRequest, allowAutoCodigo bool) string {
	req.CodigoGuia = strings.TrimSpace(req.CodigoGuia)
	req.ClienteNombre = strings.TrimSpace(req.ClienteNombre)
	req.CiudadDestino = strings.TrimSpace(req.CiudadDestino)
	req.Estado = strings.TrimSpace(req.Estado)
	if req.Estado == "" {
		req.Estado = "Pendiente"
	}

	if (!allowAutoCodigo && req.CodigoGuia == "") || req.ClienteNombre == "" || req.CiudadDestino == "" ||
		req.VehiculoID == 0 || req.ConductorID == 0 || req.SucursalID == 0 {
		if allowAutoCodigo {
			return "Los campos cliente_nombre, ciudad_destino, vehiculo_id, conductor_id y sucursal_id son obligatorios"
		}
		return "Todos los campos (codigo_guia, cliente_nombre, ciudad_destino, vehiculo_id, conductor_id, sucursal_id) son obligatorios"
	}
	if !isValidEstadoEnvio(req.Estado) {
		return "El estado debe ser 'Pendiente', 'En Ruta' o 'Entregado'"
	}
	return ""
}

// List retorna todos los envíos registrados con vehículo, conductor y sucursal.
func (h *EnvioHandler) List(c *echo.Context) error {
	envios, err := h.repo.FindAll(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al listar envíos",
		})
	}
	return c.JSON(http.StatusOK, envios)
}

// Create registra un nuevo envío.
func (h *EnvioHandler) Create(c *echo.Context) error {
	var req envioRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Formato JSON inválido",
		})
	}

	if msg := normalizeAndValidateEnvio(&req, true); msg != "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": msg,
		})
	}

	ctx := c.Request().Context()
	if req.CodigoGuia == "" || strings.EqualFold(req.CodigoGuia, "AUTO") {
		nextCodigo, err := h.repo.NextCodigoGuia(ctx)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"error": "Error al generar el código de guía secuencial",
			})
		}
		req.CodigoGuia = nextCodigo
	}

	vehiculo, err := h.vehiculoRepo.FindByID(ctx, req.VehiculoID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al verificar el vehículo",
		})
	}
	if vehiculo == nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "El vehículo seleccionado no existe",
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

	envio := &models.Envio{
		CodigoGuia:    req.CodigoGuia,
		ClienteNombre: req.ClienteNombre,
		CiudadDestino: req.CiudadDestino,
		Estado:        req.Estado,
		VehiculoID:    req.VehiculoID,
		ConductorID:   req.ConductorID,
		SucursalID:    req.SucursalID,
	}

	if err := h.repo.Create(ctx, envio); err != nil {
		if isUniqueViolation(err) {
			return c.JSON(http.StatusConflict, map[string]string{
				"error": "Ya existe un envío registrado con ese código de guía",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al crear el envío",
		})
	}

	return c.JSON(http.StatusCreated, envio)
}

// Update actualiza un envío existente por ID.
func (h *EnvioHandler) Update(c *echo.Context) error {
	id, err := parseUintParam(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Identificador de envío inválido",
		})
	}

	ctx := c.Request().Context()
	existing, err := h.repo.FindByID(ctx, id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al consultar el envío",
		})
	}
	if existing == nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "Envío no encontrado",
		})
	}

	var req envioRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Formato JSON inválido",
		})
	}

	if msg := normalizeAndValidateEnvio(&req, false); msg != "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": msg,
		})
	}

	vehiculo, err := h.vehiculoRepo.FindByID(ctx, req.VehiculoID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al verificar el vehículo",
		})
	}
	if vehiculo == nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "El vehículo seleccionado no existe",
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

	existing.CodigoGuia = req.CodigoGuia
	existing.ClienteNombre = req.ClienteNombre
	existing.CiudadDestino = req.CiudadDestino
	existing.Estado = req.Estado
	existing.VehiculoID = req.VehiculoID
	existing.ConductorID = req.ConductorID
	existing.SucursalID = req.SucursalID

	if err := h.repo.Update(ctx, existing); err != nil {
		if isUniqueViolation(err) {
			return c.JSON(http.StatusConflict, map[string]string{
				"error": "Ya existe otro envío registrado con ese código de guía",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al actualizar el envío",
		})
	}

	return c.JSON(http.StatusOK, existing)
}

// Delete elimina un envío por ID.
func (h *EnvioHandler) Delete(c *echo.Context) error {
	id, err := parseUintParam(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Identificador de envío inválido",
		})
	}

	deleted, err := h.repo.Delete(c.Request().Context(), id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Error al eliminar el envío",
		})
	}
	if !deleted {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "Envío no encontrado",
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Envío eliminado correctamente",
	})
}
