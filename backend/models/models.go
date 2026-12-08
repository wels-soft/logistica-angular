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

// Conductor representa a un chofer asignado a una sucursal.
type Conductor struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	NombreCompleto string    `gorm:"size:150;not null" json:"nombre_completo"`
	Licencia       string    `gorm:"uniqueIndex;size:60;not null" json:"licencia"`
	Telefono       string    `gorm:"size:40;not null" json:"telefono"`
	SucursalID     uint      `gorm:"index;not null" json:"sucursal_id"`
	Sucursal       *Sucursal `gorm:"foreignKey:SucursalID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"sucursal,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (Conductor) TableName() string {
	return "conductores"
}

// Vehiculo representa una unidad de transporte asignada a una sucursal y un conductor titular.
type Vehiculo struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	Placa       string     `gorm:"uniqueIndex;size:20;not null" json:"placa"`
	Marca       string     `gorm:"size:100;not null" json:"marca"`
	Capacidad   string     `gorm:"size:100;not null" json:"capacidad"`
	SucursalID  uint       `gorm:"index;not null" json:"sucursal_id"`
	Sucursal    *Sucursal  `gorm:"foreignKey:SucursalID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"sucursal,omitempty"`
	ConductorID uint       `gorm:"index;not null" json:"conductor_id"`
	Conductor   *Conductor `gorm:"foreignKey:ConductorID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"conductor,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func (Vehiculo) TableName() string {
	return "vehiculos"
}

// Envio representa una guía de despacho asociada a un vehículo, conductor y sucursal de origen.
type Envio struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	CodigoGuia    string     `gorm:"uniqueIndex;size:60;not null" json:"codigo_guia"`
	ClienteNombre string     `gorm:"size:150;not null" json:"cliente_nombre"`
	CiudadDestino string     `gorm:"size:100;not null" json:"ciudad_destino"`
	Estado        string     `gorm:"size:30;not null;default:Pendiente" json:"estado"`
	VehiculoID    uint       `gorm:"index;not null" json:"vehiculo_id"`
	Vehiculo      *Vehiculo  `gorm:"foreignKey:VehiculoID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"vehiculo,omitempty"`
	ConductorID   uint       `gorm:"index;not null" json:"conductor_id"`
	Conductor     *Conductor `gorm:"foreignKey:ConductorID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"conductor,omitempty"`
	SucursalID    uint       `gorm:"index;not null" json:"sucursal_id"`
	Sucursal      *Sucursal  `gorm:"foreignKey:SucursalID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"sucursal,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func (Envio) TableName() string {
	return "envios"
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
	if err := db.AutoMigrate(&Usuario{}, &Sucursal{}, &Conductor{}, &Vehiculo{}, &Envio{}, &Session{}); err != nil {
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

	return seedDemoData(db)
}

func seedDemoData(db *gorm.DB) error {
	var sucCount int64
	if err := db.Model(&Sucursal{}).Count(&sucCount).Error; err != nil {
		return err
	}

	if sucCount == 0 {
		sucursales := []Sucursal{
			{
				Nombre:    "Matriz Guayaquil",
				Ciudad:    "Guayaquil",
				Direccion: "Av. Juan Tanca Marengo Km 4.5",
				Telefono:  "042680410",
			},
			{
				Nombre:    "Sede Quito",
				Ciudad:    "Quito",
				Direccion: "Av. Galo Plaza Lasso N54-120",
				Telefono:  "022410820",
			},
		}
		if err := db.Create(&sucursales).Error; err != nil {
			return err
		}
		log.Println("Seeder: 2 sucursales iniciales creadas (Matriz Guayaquil, Sede Quito).")
	}

	var condCount int64
	if err := db.Model(&Conductor{}).Count(&condCount).Error; err != nil {
		return err
	}

	if condCount == 0 {
		var sucursales []Sucursal
		if err := db.Order("id ASC").Limit(2).Find(&sucursales).Error; err != nil {
			return err
		}
		if len(sucursales) > 0 {
			suc1 := sucursales[0]
			suc2 := sucursales[0]
			if len(sucursales) > 1 {
				suc2 = sucursales[1]
			}
			conductores := []Conductor{
				{
					NombreCompleto: "Carlos Andrade Vera",
					Licencia:       "GYE-09241855",
					Telefono:       "0991234567",
					SucursalID:     suc1.ID,
				},
				{
					NombreCompleto: "Luis Morales Paredes",
					Licencia:       "UIO-17182934",
					Telefono:       "0987654321",
					SucursalID:     suc2.ID,
				},
			}
			if err := db.Create(&conductores).Error; err != nil {
				return err
			}
			log.Println("Seeder: 2 conductores iniciales creados.")
		}
	}

	var vehCount int64
	if err := db.Model(&Vehiculo{}).Count(&vehCount).Error; err != nil {
		return err
	}

	if vehCount == 0 {
		var conductores []Conductor
		if err := db.Order("id ASC").Limit(2).Find(&conductores).Error; err != nil {
			return err
		}
		if len(conductores) >= 2 {
			vehiculos := []Vehiculo{
				{
					Placa:       "GBA-4510",
					Marca:       "HINO GH (Camión sencillo)",
					Capacidad:   "4 a 11 t (Camión sencillo)",
					SucursalID:  conductores[0].SucursalID,
					ConductorID: conductores[0].ID,
				},
				{
					Placa:       "PBA-8821",
					Marca:       "Kenworth T800 (Tractomula)",
					Capacidad:   "28 a 34 t (Tractomula / Mula)",
					SucursalID:  conductores[1].SucursalID,
					ConductorID: conductores[1].ID,
				},
			}
			if err := db.Create(&vehiculos).Error; err != nil {
				return err
			}
			log.Println("Seeder: 2 vehículos iniciales creados.")
		}
	}

	return nil
}
