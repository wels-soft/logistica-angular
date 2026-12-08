package repository

import (
	"context"
	"errors"

	"logistica-backend/models"

	"gorm.io/gorm"
)

// ConductorRepository define las operaciones CRUD para conductores.
type ConductorRepository interface {
	FindAll(ctx context.Context) ([]models.Conductor, error)
	FindByID(ctx context.Context, id uint) (*models.Conductor, error)
	FindByLicencia(ctx context.Context, licencia string) (*models.Conductor, error)
	Create(ctx context.Context, conductor *models.Conductor) error
	Update(ctx context.Context, conductor *models.Conductor) error
	Delete(ctx context.Context, id uint) (bool, error)
}

type gormConductorRepository struct {
	db *gorm.DB
}

// NewConductorRepository crea una instancia de ConductorRepository respaldada por GORM.
func NewConductorRepository(db *gorm.DB) ConductorRepository {
	return &gormConductorRepository{db: db}
}

func (r *gormConductorRepository) FindAll(ctx context.Context) ([]models.Conductor, error) {
	var conductores []models.Conductor
	err := r.db.WithContext(ctx).
		Preload("Sucursal").
		Order("id ASC").
		Find(&conductores).Error
	return conductores, err
}

func (r *gormConductorRepository) FindByID(ctx context.Context, id uint) (*models.Conductor, error) {
	var conductor models.Conductor
	err := r.db.WithContext(ctx).
		Preload("Sucursal").
		First(&conductor, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &conductor, nil
}

func (r *gormConductorRepository) FindByLicencia(ctx context.Context, licencia string) (*models.Conductor, error) {
	var conductor models.Conductor
	err := r.db.WithContext(ctx).
		Where("licencia = ?", licencia).
		First(&conductor).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &conductor, nil
}

func (r *gormConductorRepository) Create(ctx context.Context, conductor *models.Conductor) error {
	conductor.Sucursal = nil
	if err := r.db.WithContext(ctx).Create(conductor).Error; err != nil {
		return err
	}
	reloaded, err := r.FindByID(ctx, conductor.ID)
	if err != nil {
		return err
	}
	if reloaded != nil {
		*conductor = *reloaded
	}
	return nil
}

func (r *gormConductorRepository) Update(ctx context.Context, conductor *models.Conductor) error {
	conductor.Sucursal = nil
	if err := r.db.WithContext(ctx).Omit("Sucursal").Save(conductor).Error; err != nil {
		return err
	}
	reloaded, err := r.FindByID(ctx, conductor.ID)
	if err != nil {
		return err
	}
	if reloaded != nil {
		*conductor = *reloaded
	}
	return nil
}

func (r *gormConductorRepository) Delete(ctx context.Context, id uint) (bool, error) {
	res := r.db.WithContext(ctx).Delete(&models.Conductor{}, id)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}
