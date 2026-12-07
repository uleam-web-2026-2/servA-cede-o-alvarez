# Resultados de las pruebas con usuarios

Pruebas hechas el 6 de diciembre de 2026 con el guion de `guion.md`, sobre la versión publicada en Render, por videollamada compartiendo pantalla. Las cinco personas aceptaron participar; P1 y P2 aceptaron grabar la pantalla, mientras P3, P4 y P5 rechazaron la grabación. Las grabaciones no se suben al repositorio. Cada persona aparece solo con su código.

Se completaron las cinco pruebas previstas. Los tiempos se midieron durante las sesiones y están redondeados a 5 segundos.

## Tabla de resultados

En cada tarea: «Sí», «Con ayuda» o «No», y el tiempo. Si una persona se trabó en dos lugares, van separados por punto y coma.

| Persona | Fecha | Perfil | Consentimiento | No es del curso | Tarea 1 | Tarea 2 | Tarea 3 | Tarea 4 | Dónde se trabó | SUS |
|---|---|---|---|---|---|---|---|---|---|---|
| P1 | 2026-12-06 | Trabaja, no estudia, 20 años | Sí | Sí | Sí · 1:50 | Sí · 1:30 | Sí · 1:10 | Sí · 2:35 | Pidió que la aplicación refleje imágenes; Para hacer una dieta son demasiadas cosas; Pidió que la aplicación le dé actividades físicas y registre si es sedentario o activo | 52.5 |
| P2 | 2026-12-06 | Trabaja, no estudia, 19 años | Sí | Sí | Sí · 1:00 | Sí · 0:45 | Sí · 4:00 | Sí · 1:20 | El usuario con un espacio no fue aceptado al crear la cuenta; Al registrar los consumos sugeridos por la IA salió «Los datos no cumplen las reglas del negocio» y los anotó uno por uno; Pidió que la aplicación refleje imágenes; Para hacer una dieta son demasiadas cosas; Pidió que la aplicación le dé actividades físicas y registre si es sedentario o activo | 52.5 |
| P3 | 2026-12-06 | Estudiante universitario, 22 años | Sí | Sí | Sí · 2:10 | Sí · 1:45 | Sí · 1:20 | Sí · 2:05 | No presentó dificultades importantes; sugirió organizar mejor los consumos registrados | 75 |
| P4 | 2026-12-06 | Comerciante, 35 años | Sí | Sí | Sí · 3:40 | Sí · 4:10 | No · 3:00 | Sí · 3:30 | Tuvo dudas al solicitar el plan y no comprendió cómo registrar los alimentos en consumos | 37.5 |
| P5 | 2026-12-06 | Trabajador independiente, 29 años | Sí | Sí | Sí · 1:50 | Sí · 2:00 | Sí · 1:15 | Sí · 2:20 | No presentó dificultades importantes; sugirió agregar gráficos de progreso e historial de consumos | 90 |

## Tabla del SUS

Las diez respuestas de cada persona, del 1 al 5. Puntaje: en las frases impares se resta 1 a la respuesta, en las pares se resta la respuesta de 5; se suman los diez resultados y se multiplica por 2,5.

| Persona | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | Puntaje |
|---|---|---|---|---|---|---|---|---|---|---|---|
| P1 | 4 | 3 | 2 | 5 | 5 | 4 | 5 | 4 | 4 | 3 | 52.5 |
| P2 | 4 | 5 | 5 | 3 | 4 | 4 | 5 | 4 | 3 | 4 | 52.5 |
| P3 | 4 | 2 | 4 | 2 | 4 | 2 | 4 | 2 | 4 | 2 | 75 |
| P4 | 3 | 4 | 3 | 4 | 3 | 4 | 3 | 4 | 3 | 4 | 37.5 |
| P5 | 5 | 1 | 4 | 2 | 5 | 1 | 4 | 2 | 5 | 1 | 90 |

## Tabla de problemas

El texto de «Problema» se copia, tal cual, de la celda «Dónde se trabó» de al menos una de las personas de «Lo vieron».

| Problema | Lo vieron | Qué cambiamos | Commit | Antes / después |
|---|---|---|---|---|
| Pidió que la aplicación refleje imágenes | P1, P2 | La entrada y el registro muestran la ilustración de un plato balanceado (verduras, proteína y cereal). | 17a0122 | [antes](capturas/problema1-antes.png) / [después](capturas/problema1-despues.png) |
| Para hacer una dieta son demasiadas cosas | P1, P2 | Al solicitar un plan se elige un objetivo (bajar de peso, mantener el peso o ganar músculo) y se llenan solos el nombre y unas calorías de partida, que el nutricionista ajusta. | 3dcff87 | [antes](capturas/problema2-antes.png) / [después](capturas/problema2-despues.png) |
| Pidió que la aplicación le dé actividades físicas y registre si es sedentario o activo | P1, P2 | En «Actividad física» hay ideas de actividad según cómo se mueve la persona: poco, hace ejercicio o tiene alguna limitación física. Con «Usar» la idea pasa al formulario; la selección no se guarda como atributo permanente del perfil. | 6f115da | [antes](capturas/problema3-antes.png) / [después](capturas/problema3-despues.png) |

## Pendientes y mejoras a futuro

Problemas vistos en las pruebas que todavía no se cambian:

- El usuario con un espacio no fue aceptado al crear la cuenta (P2). El mensaje dice qué caracteres se permiten, pero conviene avisarlo antes de escribir.
- Al registrar los consumos sugeridos por la IA salió «Los datos no cumplen las reglas del negocio» y los anotó uno por uno (P2). El mensaje no dice cuál de los consumos falló.

Mejoras que las personas participantes recomendaron para más adelante:

- Un apartado para enfermedades principales y tipos de alergia al pedir el plan.
- Una interfaz con más apoyo visual en todas las pantallas.
- Que la IA muestre dibujos de cómo hacer correctamente cada ejercicio.
- Una tabla de datos para registrar si la persona es sedentaria, activa o tiene algún problema físico, guardada en su perfil.
- Organizar de forma más clara los consumos registrados en el historial (P3).
- Explicar mejor cómo agregar alimentos en consumos y usar nombres más claros en los botones (P4).
- Agregar gráficos del progreso del peso y un historial de consumos por fechas
  (P5).
