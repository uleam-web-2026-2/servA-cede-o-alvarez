package seguimiento

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

// Sembrar crea un conjunto pequeño y repetible para que todas las relaciones
// del modelo completo se puedan recorrer desde el cliente y las pruebas manuales.
func Sembrar(db *gorm.DB) error {
	usuarios := []Usuario{
		{CuentaNombre: "cliente_demo", Nombre: "Cliente Demo", Correo: "cliente.demo@example.com", Rol: "cliente"},
		{CuentaNombre: "cliente_dos_demo", Nombre: "Segundo Cliente Demo", Correo: "cliente.dos@example.com", Rol: "cliente"},
		{CuentaNombre: "nutricionista_demo", Nombre: "Nutricionista Demo", Correo: "nutricionista.demo@example.com", Rol: "nutricionista"},
	}
	for i := range usuarios {
		if err := db.Where("cuenta_nombre = ?", usuarios[i].CuentaNombre).FirstOrCreate(&usuarios[i]).Error; err != nil {
			return fmt.Errorf("sembrar usuario: %w", err)
		}
	}

	alimentos := []Alimento{
		{Nombre: "Avena", PorcionBaseG: 100, CaloriasKcal: 389, ProteinasG: 16.9, CarbohidratosG: 66.3, GrasasG: 6.9},
		{Nombre: "Banano", PorcionBaseG: 100, CaloriasKcal: 89, ProteinasG: 1.1, CarbohidratosG: 22.8, GrasasG: 0.3},
		{Nombre: "Pechuga de pollo", PorcionBaseG: 100, CaloriasKcal: 165, ProteinasG: 31, CarbohidratosG: 0, GrasasG: 3.6},
	}
	for i := range alimentos {
		if err := db.Where("nombre = ?", alimentos[i].Nombre).FirstOrCreate(&alimentos[i]).Error; err != nil {
			return fmt.Errorf("sembrar alimento: %w", err)
		}
	}

	var total int64
	if err := db.Model(&Objetivo{}).Count(&total).Error; err != nil {
		return err
	}
	if total == 0 {
		inicio := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
		fin := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
		if err := db.Create(&Objetivo{UsuarioID: usuarios[0].ID, PesoMetaKg: 65, CaloriasDiariasMeta: 1800, FechaInicio: inicio, FechaObjetivo: &fin}).Error; err != nil {
			return err
		}
	}
	var plan PlanAlimenticio
	err := db.Where("usuario_cliente_id = ?", usuarios[0].ID).Order("id").First(&plan).Error
	if err == gorm.ErrRecordNotFound {
		// Reutiliza un plan del flujo histórico: no crea otra entidad paralela.
		var primero struct{ ID uint }
		if err := db.Table("planes").Select("id").Order("id").Limit(1).Scan(&primero).Error; err != nil {
			return err
		}
		if primero.ID == 0 {
			return fmt.Errorf("no existe un plan base para sembrar el modelo completo")
		}
		if err := db.Table("planes").Where("id = ?", primero.ID).Updates(map[string]any{
			"usuario_cliente_id": usuarios[0].ID,
			"nutricionista_id":   usuarios[2].ID,
			"creado":             time.Now().UTC(),
		}).Error; err != nil {
			return err
		}
		if err := db.First(&plan, primero.ID).Error; err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	if err := db.Model(&Comida{}).Where("plan_id = ?", plan.ID).Count(&total).Error; err != nil {
		return err
	}
	if total == 0 {
		comida := Comida{PlanID: plan.ID, DiaPlan: 1, Momento: "desayuno", Nombre: "Avena con banano"}
		if err := db.Create(&comida).Error; err != nil {
			return err
		}
		detalles := []DetalleComida{{ComidaID: comida.ID, AlimentoID: alimentos[0].ID, CantidadG: 50}, {ComidaID: comida.ID, AlimentoID: alimentos[1].ID, CantidadG: 100}}
		if err := db.Create(&detalles).Error; err != nil {
			return err
		}
	}
	return nil
}
