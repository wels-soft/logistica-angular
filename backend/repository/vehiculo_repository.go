package repository

import (
	"context"
	"errors"

	"logistica-backend/models"

	"gorm.io/gorm"
)

// VehiculoRepository define las operaciones CRUD para vehículos.
type VehiculoRepository interface {
	FindAll(ctx context.Context) ([]models.Vehiculo, error)
	FindByID(ctx context.Context, id uint) (*models.Vehiculo, error)
	FindByPlaca(ctx context.Context, placa string) (*models.Vehiculo, error)
	Create(ctx context.Context, vehiculo *models.Vehiculo) error
	Update(ctx context.Context, vehiculo *models.Vehiculo) error
	Delete(ctx context.Context, id uint) (bool, error)
}

type gormVehiculoRepository struct {
	db *gorm.DB
}

// NewVehiculoRepository crea una instancia de VehiculoRepository respaldada por GORM.
func NewVehiculoRepository(db *gorm.DB) VehiculoRepository {
	return &gormVehiculoRepository{db: db}
}

func (r *gormVehiculoRepository) FindAll(ctx context.Context) ([]models.Vehiculo, error) {
	var vehiculos []models.Vehiculo
	err := r.db.WithContext(ctx).
		Preload("Sucursal").
		Preload("Conductor").
		Order("id ASC").
		Find(&vehiculos).Error
	return vehiculos, err
}

func (r *gormVehiculoRepository) FindByID(ctx context.Context, id uint) (*models.Vehiculo, error) {
	var vehiculo models.Vehiculo
	err := r.db.WithContext(ctx).
		Preload("Sucursal").
		Preload("Conductor").
		First(&vehiculo, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &vehiculo, nil
}

func (r *gormVehiculoRepository) FindByPlaca(ctx context.Context, placa string) (*models.Vehiculo, error) {
	var vehiculo models.Vehiculo
	err := r.db.WithContext(ctx).
		Where("placa = ?", placa).
		First(&vehiculo).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &vehiculo, nil
}

func (r *gormVehiculoRepository) Create(ctx context.Context, vehiculo *models.Vehiculo) error {
	vehiculo.Sucursal = nil
	vehiculo.Conductor = nil
	if err := r.db.WithContext(ctx).Create(vehiculo).Error; err != nil {
		return err
	}
	reloaded, err := r.FindByID(ctx, vehiculo.ID)
	if err != nil {
		return err
	}
	if reloaded != nil {
		*vehiculo = *reloaded
	}
	return nil
}

func (r *gormVehiculoRepository) Update(ctx context.Context, vehiculo *models.Vehiculo) error {
	vehiculo.Sucursal = nil
	vehiculo.Conductor = nil
	if err := r.db.WithContext(ctx).Omit("Sucursal", "Conductor").Save(vehiculo).Error; err != nil {
		return err
	}
	reloaded, err := r.FindByID(ctx, vehiculo.ID)
	if err != nil {
		return err
	}
	if reloaded != nil {
		*vehiculo = *reloaded
	}
	return nil
}

func (r *gormVehiculoRepository) Delete(ctx context.Context, id uint) (bool, error) {
	res := r.db.WithContext(ctx).Delete(&models.Vehiculo{}, id)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}
