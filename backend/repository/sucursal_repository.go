package repository

import (
	"context"
	"errors"

	"logistica-backend/models"

	"gorm.io/gorm"
)

// SucursalRepository define las operaciones CRUD para sucursales.
type SucursalRepository interface {
	FindAll(ctx context.Context) ([]models.Sucursal, error)
	FindByID(ctx context.Context, id uint) (*models.Sucursal, error)
	Create(ctx context.Context, sucursal *models.Sucursal) error
	Update(ctx context.Context, sucursal *models.Sucursal) error
	Delete(ctx context.Context, id uint) (bool, error)
}

type gormSucursalRepository struct {
	db *gorm.DB
}

// NewSucursalRepository crea una instancia de SucursalRepository respaldada por GORM.
func NewSucursalRepository(db *gorm.DB) SucursalRepository {
	return &gormSucursalRepository{db: db}
}

func (r *gormSucursalRepository) FindAll(ctx context.Context) ([]models.Sucursal, error) {
	var sucursales []models.Sucursal
	err := r.db.WithContext(ctx).Order("id ASC").Find(&sucursales).Error
	return sucursales, err
}

func (r *gormSucursalRepository) FindByID(ctx context.Context, id uint) (*models.Sucursal, error) {
	var sucursal models.Sucursal
	err := r.db.WithContext(ctx).First(&sucursal, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &sucursal, nil
}

func (r *gormSucursalRepository) Create(ctx context.Context, sucursal *models.Sucursal) error {
	return r.db.WithContext(ctx).Create(sucursal).Error
}

func (r *gormSucursalRepository) Update(ctx context.Context, sucursal *models.Sucursal) error {
	return r.db.WithContext(ctx).Save(sucursal).Error
}

func (r *gormSucursalRepository) Delete(ctx context.Context, id uint) (bool, error) {
	res := r.db.WithContext(ctx).Delete(&models.Sucursal{}, id)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}
