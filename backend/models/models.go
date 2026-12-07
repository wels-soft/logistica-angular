package models

import (
	"log"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Usuario representa a un usuario autenticable del sistema.
type Usuario struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Usuario      string    `gorm:"uniqueIndex;size:100;not null" json:"usuario"`
	PasswordHash string    `gorm:"column:password_hash;not null" json:"-"`
	Nombre       string    `gorm:"size:150;not null" json:"nombre"`
	Rol          string    `gorm:"size:50;not null;default:admin" json:"rol"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (Usuario) TableName() string {
	return "usuarios"
}

// Sucursal representa una sede logística gestionada por el sistema.
type Sucursal struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Nombre    string    `gorm:"size:150;not null" json:"nombre"`
	Ciudad    string    `gorm:"size:100;not null" json:"ciudad"`
	Direccion string    `gorm:"size:255;not null" json:"direccion"`
	Telefono  string    `gorm:"size:40;not null" json:"telefono"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Sucursal) TableName() string {
	return "sucursales"
}

// Session almacena las sesiones activas en base de datos para permitir
// invalidación real en servidor y protección contra fijación de sesión.
type Session struct {
	ID        string    `gorm:"primaryKey;size:128" json:"-"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	Usuario   string    `gorm:"size:100;not null" json:"usuario"`
	Nombre    string    `gorm:"size:150;not null" json:"nombre"`
	XSRFToken string    `gorm:"size:128;not null" json:"-"`
	ExpiresAt time.Time `gorm:"index;not null" json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

func (Session) TableName() string {
	return "sessions"
}

// AutoMigrateAndSeed ejecuta las migraciones de GORM e inserta el usuario
// administrador inicial si aún no existe.
func AutoMigrateAndSeed(db *gorm.DB) error {
	if err := db.AutoMigrate(&Usuario{}, &Sucursal{}, &Session{}); err != nil {
		return err
	}

	var count int64
	if err := db.Model(&Usuario{}).Where("usuario = ?", "admin").Count(&count).Error; err != nil {
		return err
	}

	if count == 0 {
		hash, err := bcrypt.GenerateFromPassword([]byte("Admin2026*"), bcrypt.DefaultCost)
		if err != nil {
			return err
		}

		admin := Usuario{
			Usuario:      "admin",
			PasswordHash: string(hash),
			Nombre:       "Administrador WelsSoft",
			Rol:          "admin",
		}
		if err := db.Create(&admin).Error; err != nil {
			return err
		}
		log.Println("Seeder: usuario inicial 'admin' creado correctamente.")
	}

	return nil
}
