package repository

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"logistica-backend/models"

	"gorm.io/gorm"
)

// EnvioRepository define las operaciones CRUD para envíos.
type EnvioRepository interface {
	FindAll(ctx context.Context) ([]models.Envio, error)
	FindByID(ctx context.Context, id uint) (*models.Envio, error)
	FindByCodigoGuia(ctx context.Context, codigoGuia string) (*models.Envio, error)
	NextCodigoGuia(ctx context.Context) (string, error)
	Create(ctx context.Context, envio *models.Envio) error
	Update(ctx context.Context, envio *models.Envio) error
	Delete(ctx context.Context, id uint) (bool, error)
}

type gormEnvioRepository struct {
	db *gorm.DB
}

// NewEnvioRepository crea una instancia de EnvioRepository respaldada por GORM.
func NewEnvioRepository(db *gorm.DB) EnvioRepository {
	return &gormEnvioRepository{db: db}
}

func (r *gormEnvioRepository) FindAll(ctx context.Context) ([]models.Envio, error) {
	var envios []models.Envio
	err := r.db.WithContext(ctx).
		Preload("Vehiculo").
		Preload("Conductor").
		Preload("Sucursal").
		Order("id ASC").
		Find(&envios).Error
	return envios, err
}

func (r *gormEnvioRepository) FindByID(ctx context.Context, id uint) (*models.Envio, error) {
	var envio models.Envio
	err := r.db.WithContext(ctx).
		Preload("Vehiculo").
		Preload("Conductor").
		Preload("Sucursal").
		First(&envio, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &envio, nil
}

func (r *gormEnvioRepository) FindByCodigoGuia(ctx context.Context, codigoGuia string) (*models.Envio, error) {
	var envio models.Envio
	err := r.db.WithContext(ctx).
		Where("codigo_guia = ?", codigoGuia).
		First(&envio).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &envio, nil
}

func (r *gormEnvioRepository) NextCodigoGuia(ctx context.Context) (string, error) {
	var codigos []string
	if err := r.db.WithContext(ctx).
		Model(&models.Envio{}).
		Order("id DESC").
		Pluck("codigo_guia", &codigos).Error; err != nil {
		return "", err
	}
	return ComputeNextCodigoGuia(codigos), nil
}

// ComputeNextCodigoGuia calcula el siguiente código secuencial correlativo
// (por defecto formato GUIA-0001, GUIA-0002, ... o siguiendo el prefijo existente).
func ComputeNextCodigoGuia(codigos []string) string {
	maxNum := 0
	detectedPrefix := "GUIA-"
	existing := make(map[string]struct{}, len(codigos))

	for _, raw := range codigos {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		upper := strings.ToUpper(trimmed)
		existing[upper] = struct{}{}

		// Extrae el sufijo numérico final si existe
		idx := len(upper)
		for idx > 0 && upper[idx-1] >= '0' && upper[idx-1] <= '9' {
			idx--
		}
		if idx < len(upper) {
			if n, err := strconv.Atoi(upper[idx:]); err == nil && n > maxNum {
				maxNum = n
				if idx > 0 {
					detectedPrefix = upper[:idx]
				}
			}
		}
	}

	next := maxNum + 1
	for {
		candidate := fmt.Sprintf("%s%04d", detectedPrefix, next)
		if _, exists := existing[candidate]; !exists {
			return candidate
		}
		next++
	}
}

func (r *gormEnvioRepository) Create(ctx context.Context, envio *models.Envio) error {
	envio.Vehiculo = nil
	envio.Conductor = nil
	envio.Sucursal = nil
	if err := r.db.WithContext(ctx).Create(envio).Error; err != nil {
		return err
	}
	reloaded, err := r.FindByID(ctx, envio.ID)
	if err != nil {
		return err
	}
	if reloaded != nil {
		*envio = *reloaded
	}
	return nil
}

func (r *gormEnvioRepository) Update(ctx context.Context, envio *models.Envio) error {
	envio.Vehiculo = nil
	envio.Conductor = nil
	envio.Sucursal = nil
	if err := r.db.WithContext(ctx).Omit("Vehiculo", "Conductor", "Sucursal").Save(envio).Error; err != nil {
		return err
	}
	reloaded, err := r.FindByID(ctx, envio.ID)
	if err != nil {
		return err
	}
	if reloaded != nil {
		*envio = *reloaded
	}
	return nil
}

func (r *gormEnvioRepository) Delete(ctx context.Context, id uint) (bool, error) {
	res := r.db.WithContext(ctx).Delete(&models.Envio{}, id)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}
