package planes

import "gorm.io/gorm"

func Sembrar(db *gorm.DB) {
	var total int64
	db.Model(&Cliente{}).Count(&total)
	if total > 0 {
		return
	}

	datos := []Cliente{
		{
			Nombre:           "Ana Cedeno",
			Correo:           "ana@example.com",
			ObjetivoCalorico: 1600,
			Planes: []Plan{
				{
					Nombre:          "Plan inicial de almuerzos ligeros",
					CaloriasDiarias: 1600,
					Estado:          "activo",
				},
				{
					Nombre:          "Ajuste semanal con meriendas",
					CaloriasDiarias: 1500,
					Estado:          "en_revision",
				},
			},
		},
		{
			Nombre:           "Luis Alvarez",
			Correo:           "luis@example.com",
			ObjetivoCalorico: 1800,
			Planes: []Plan{
				{
					Nombre:          "Plan de cenas altas en proteina",
					CaloriasDiarias: 1800,
					Estado:          "solicitado",
				},
			},
		},
	}

	db.Create(&datos)
}
