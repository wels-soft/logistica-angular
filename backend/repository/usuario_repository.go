package repository

import (
	"context"
	"errors"

	"logistica-backend/models"

	"gorm.io/gorm"
)

// UsuarioRepository define las operaciones de acceso a datos para usuarios.
type UsuarioRepository interface {
	FindByUsuario(ctx context.Context, usuario string) (*models.Usuario, error)
	FindByID(ctx context.Context, id uint) (*models.Usuario, error)
}

type gormUsuarioRepository struct {
	db *gorm.DB
}

// NewUsuarioRepository crea una instancia de UsuarioRepository respaldada por GORM.
func NewUsuarioRepository(db *gorm.DB) UsuarioRepository {
	return &gormUsuarioRepository{db: db}
}

func (r *gormUsuarioRepository) FindByUsuario(ctx context.Context, usuario string) (*models.Usuario, error) {
	var user models.Usuario
	err := r.db.WithContext(ctx).Where("usuario = ?", usuario).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *gormUsuarioRepository) FindByID(ctx context.Context, id uint) (*models.Usuario, error) {
	var user models.Usuario
	err := r.db.WithContext(ctx).First(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}
