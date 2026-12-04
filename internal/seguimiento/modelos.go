package seguimiento

import "time"

// Usuario es el perfil de negocio vinculado a una cuenta de autenticación.
// CuentaNombre no se expone: permite aplicar permisos usando la identidad del JWT.
type Usuario struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	CuentaNombre string `gorm:"not null;uniqueIndex" json:"-"`
	Nombre       string `gorm:"not null" json:"nombre"`
	Correo       string `gorm:"not null;uniqueIndex" json:"correo"`
	Rol          string `gorm:"not null" json:"rol"`
}

type Objetivo struct {
	ID                  uint       `gorm:"primaryKey" json:"id"`
	UsuarioID           uint       `gorm:"not null;index" json:"usuario_id"`
	PesoMetaKg          float64    `gorm:"not null" json:"peso_meta_kg"`
	CaloriasDiariasMeta int        `gorm:"not null" json:"calorias_diarias_meta"`
	FechaInicio         time.Time  `gorm:"not null;type:date" json:"fecha_inicio"`
	FechaObjetivo       *time.Time `gorm:"type:date" json:"fecha_objetivo,omitempty"`
}

type Alimento struct {
	ID             uint    `gorm:"primaryKey" json:"id"`
	Nombre         string  `gorm:"not null;uniqueIndex" json:"nombre"`
	PorcionBaseG   float64 `gorm:"not null" json:"porcion_base_g"`
	CaloriasKcal   float64 `gorm:"not null" json:"calorias_kcal"`
	ProteinasG     float64 `gorm:"not null" json:"proteinas_g"`
	CarbohidratosG float64 `gorm:"not null" json:"carbohidratos_g"`
	GrasasG        float64 `gorm:"not null" json:"grasas_g"`
}

type PlanAlimenticio struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	ClienteID       uint      `gorm:"not null;index" json:"cliente_id"`
	NutricionistaID uint      `gorm:"not null;index" json:"nutricionista_id"`
	Nombre          string    `gorm:"not null" json:"nombre"`
	CaloriasDiarias int       `gorm:"not null" json:"calorias_diarias"`
	Estado          string    `gorm:"not null" json:"estado"`
	Creado          time.Time `gorm:"not null;autoCreateTime" json:"creado"`
}

type Comida struct {
	ID      uint   `gorm:"primaryKey" json:"id"`
	PlanID  uint   `gorm:"not null;index" json:"plan_id"`
	DiaPlan int    `gorm:"not null" json:"dia_plan"`
	Momento string `gorm:"not null" json:"momento"`
	Nombre  string `gorm:"not null" json:"nombre"`
}

type DetalleComida struct {
	ID         uint    `gorm:"primaryKey" json:"id"`
	ComidaID   uint    `gorm:"not null;index" json:"comida_id"`
	AlimentoID uint    `gorm:"not null;index" json:"alimento_id"`
	CantidadG  float64 `gorm:"not null" json:"cantidad_g"`
}

type Consumo struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UsuarioID  uint      `gorm:"not null;index" json:"usuario_id"`
	AlimentoID uint      `gorm:"not null;index" json:"alimento_id"`
	CantidadG  float64   `gorm:"not null" json:"cantidad_g"`
	Registrado time.Time `gorm:"not null" json:"registrado"`
}

type ActividadFisica struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UsuarioID   uint      `gorm:"not null;index" json:"usuario_id"`
	Tipo        string    `gorm:"not null" json:"tipo"`
	DuracionMin int       `gorm:"not null" json:"duracion_min"`
	FechaHora   time.Time `gorm:"not null" json:"fecha_hora"`
}

type RegistroPeso struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UsuarioID  uint      `gorm:"not null;index" json:"usuario_id"`
	PesoKg     float64   `gorm:"not null" json:"peso_kg"`
	Registrado time.Time `gorm:"not null" json:"registrado"`
}

func Modelos() []any {
	return []any{&Usuario{}, &Objetivo{}, &Alimento{}, &PlanAlimenticio{}, &Comida{}, &DetalleComida{}, &Consumo{}, &ActividadFisica{}, &RegistroPeso{}}
}

// ModelosParaBorrar respeta el orden inverso de las claves foráneas.
func ModelosParaBorrar() []any {
	return []any{&RegistroPeso{}, &ActividadFisica{}, &Consumo{}, &DetalleComida{}, &Comida{}, &PlanAlimenticio{}, &Alimento{}, &Objetivo{}, &Usuario{}}
}

func (Usuario) TableName() string         { return "usuarios" }
func (Objetivo) TableName() string        { return "objetivos" }
func (Alimento) TableName() string        { return "alimentos" }
func (PlanAlimenticio) TableName() string { return "planes_alimenticios" }
func (Comida) TableName() string          { return "comidas" }
func (DetalleComida) TableName() string   { return "detalles_comida" }
func (Consumo) TableName() string         { return "consumos" }
func (ActividadFisica) TableName() string { return "actividades_fisicas" }
func (RegistroPeso) TableName() string    { return "registros_peso" }
