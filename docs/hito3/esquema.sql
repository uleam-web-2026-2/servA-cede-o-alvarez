-- ===== db\migraciones\014_modelo_completo.sql =====
CREATE TABLE IF NOT EXISTS usuarios (
    id bigserial PRIMARY KEY,
    cuenta_nombre text NOT NULL UNIQUE,
    nombre text NOT NULL,
    correo text NOT NULL UNIQUE,
    rol text NOT NULL CHECK (rol IN ('cliente', 'nutricionista'))
);

CREATE TABLE IF NOT EXISTS objetivos (
    id bigserial PRIMARY KEY,
    usuario_id bigint NOT NULL REFERENCES usuarios(id),
    peso_meta_kg double precision NOT NULL CHECK (peso_meta_kg > 0),
    calorias_diarias_meta bigint NOT NULL CHECK (calorias_diarias_meta > 0),
    fecha_inicio date NOT NULL,
    fecha_objetivo date,
    CHECK (fecha_objetivo IS NULL OR fecha_objetivo >= fecha_inicio)
);

CREATE TABLE IF NOT EXISTS alimentos (
    id bigserial PRIMARY KEY,
    nombre text NOT NULL UNIQUE,
    porcion_base_g double precision NOT NULL CHECK (porcion_base_g > 0),
    calorias_kcal double precision NOT NULL CHECK (calorias_kcal >= 0),
    proteinas_g double precision NOT NULL CHECK (proteinas_g >= 0),
    carbohidratos_g double precision NOT NULL CHECK (carbohidratos_g >= 0),
    grasas_g double precision NOT NULL CHECK (grasas_g >= 0)
);

CREATE TABLE IF NOT EXISTS planes_alimenticios (
    id bigserial PRIMARY KEY,
    cliente_id bigint NOT NULL REFERENCES usuarios(id),
    nutricionista_id bigint NOT NULL REFERENCES usuarios(id),
    nombre text NOT NULL,
    calorias_diarias bigint NOT NULL CHECK (calorias_diarias BETWEEN 1200 AND 3000),
    estado text NOT NULL CHECK (estado IN ('solicitado', 'en_revision', 'activo', 'finalizado')),
    creado timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS comidas (
    id bigserial PRIMARY KEY,
    plan_id bigint NOT NULL REFERENCES planes_alimenticios(id) ON DELETE CASCADE,
    dia_plan bigint NOT NULL CHECK (dia_plan > 0),
    momento text NOT NULL CHECK (momento IN ('desayuno', 'media_manana', 'almuerzo', 'media_tarde', 'cena')),
    nombre text NOT NULL
);

CREATE TABLE IF NOT EXISTS detalles_comida (
    id bigserial PRIMARY KEY,
    comida_id bigint NOT NULL REFERENCES comidas(id) ON DELETE CASCADE,
    alimento_id bigint NOT NULL REFERENCES alimentos(id),
    cantidad_g double precision NOT NULL CHECK (cantidad_g > 0),
    UNIQUE (comida_id, alimento_id)
);

CREATE TABLE IF NOT EXISTS consumos (
    id bigserial PRIMARY KEY,
    usuario_id bigint NOT NULL REFERENCES usuarios(id),
    alimento_id bigint NOT NULL REFERENCES alimentos(id),
    cantidad_g double precision NOT NULL CHECK (cantidad_g > 0),
    registrado timestamptz NOT NULL
);

CREATE TABLE IF NOT EXISTS actividades_fisicas (
    id bigserial PRIMARY KEY,
    usuario_id bigint NOT NULL REFERENCES usuarios(id),
    tipo text NOT NULL,
    duracion_min bigint NOT NULL CHECK (duracion_min BETWEEN 1 AND 1440),
    fecha_hora timestamptz NOT NULL
);

CREATE TABLE IF NOT EXISTS registros_peso (
    id bigserial PRIMARY KEY,
    usuario_id bigint NOT NULL REFERENCES usuarios(id),
    peso_kg double precision NOT NULL CHECK (peso_kg BETWEEN 20 AND 500),
    registrado timestamptz NOT NULL
);

CREATE INDEX IF NOT EXISTS objetivos_usuario_id_idx ON objetivos(usuario_id);
CREATE INDEX IF NOT EXISTS planes_alimenticios_cliente_id_idx ON planes_alimenticios(cliente_id);
CREATE INDEX IF NOT EXISTS planes_alimenticios_nutricionista_id_idx ON planes_alimenticios(nutricionista_id);
CREATE INDEX IF NOT EXISTS comidas_plan_id_idx ON comidas(plan_id);
CREATE INDEX IF NOT EXISTS detalles_comida_comida_id_idx ON detalles_comida(comida_id);
CREATE INDEX IF NOT EXISTS consumos_usuario_id_idx ON consumos(usuario_id);
CREATE INDEX IF NOT EXISTS actividades_fisicas_usuario_id_idx ON actividades_fisicas(usuario_id);
CREATE INDEX IF NOT EXISTS registros_peso_usuario_id_idx ON registros_peso(usuario_id);


-- ===== db\migraciones\015_unificar_planes.sql =====
-- Unifica el flujo histÃ³rico de /planes y la vista completa de
-- /planes-alimenticios en la tabla planes, sin perder filas ni comidas.

ALTER TABLE planes ADD COLUMN IF NOT EXISTS usuario_cliente_id bigint;
ALTER TABLE planes ADD COLUMN IF NOT EXISTS nutricionista_id bigint;
ALTER TABLE planes ADD COLUMN IF NOT EXISTS creado timestamptz;
ALTER TABLE planes ALTER COLUMN creado SET DEFAULT CURRENT_TIMESTAMP;
UPDATE planes SET creado = CURRENT_TIMESTAMP WHERE creado IS NULL;
ALTER TABLE planes ALTER COLUMN creado SET NOT NULL;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'planes'::regclass AND conname = 'planes_usuario_cliente_id_fkey') THEN
        ALTER TABLE planes ADD CONSTRAINT planes_usuario_cliente_id_fkey
            FOREIGN KEY (usuario_cliente_id) REFERENCES usuarios(id);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'planes'::regclass AND conname = 'planes_nutricionista_id_fkey') THEN
        ALTER TABLE planes ADD CONSTRAINT planes_nutricionista_id_fkey
            FOREIGN KEY (nutricionista_id) REFERENCES usuarios(id);
    END IF;
END $$;

UPDATE planes AS p
SET usuario_cliente_id = u.id
FROM usuarios AS u
WHERE p.usuario_cliente_id IS NULL
  AND p.dueno <> ''
  AND u.cuenta_nombre = p.dueno;

ALTER TABLE planes_alimenticios ADD COLUMN IF NOT EXISTS plan_unificado_id bigint;
ALTER TABLE planes_alimenticios ADD COLUMN IF NOT EXISTS comidas_migradas boolean NOT NULL DEFAULT false;

DO $$
DECLARE
    anterior record;
    nuevo_id bigint;
    cliente_legacy_id bigint;
    cuenta_cliente text;
BEGIN
    SELECT id INTO cliente_legacy_id FROM clientes ORDER BY id LIMIT 1;
    FOR anterior IN
        SELECT * FROM planes_alimenticios
        WHERE plan_unificado_id IS NULL
        ORDER BY id
    LOOP
        IF cliente_legacy_id IS NULL THEN
            RAISE EXCEPTION 'no existe un cliente legacy para migrar el plan %', anterior.id;
        END IF;
        SELECT cuenta_nombre INTO cuenta_cliente FROM usuarios WHERE id = anterior.cliente_id;
        INSERT INTO planes (
            cliente_id, usuario_cliente_id, nutricionista_id, nombre,
            calorias_diarias, estado, dueno, creado
        ) VALUES (
            cliente_legacy_id, anterior.cliente_id, anterior.nutricionista_id,
            anterior.nombre, anterior.calorias_diarias, anterior.estado,
            COALESCE(cuenta_cliente, ''), anterior.creado
        ) RETURNING id INTO nuevo_id;
        UPDATE planes_alimenticios SET plan_unificado_id = nuevo_id WHERE id = anterior.id;
    END LOOP;
END $$;

ALTER TABLE comidas DROP CONSTRAINT IF EXISTS comidas_plan_id_fkey;

UPDATE comidas AS c
SET plan_id = pa.plan_unificado_id
FROM planes_alimenticios AS pa
WHERE c.plan_id = pa.id
  AND pa.plan_unificado_id IS NOT NULL
  AND pa.comidas_migradas = false
  AND c.plan_id <> pa.plan_unificado_id;

UPDATE planes_alimenticios
SET comidas_migradas = true
WHERE plan_unificado_id IS NOT NULL
  AND comidas_migradas = false;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'comidas'::regclass AND conname = 'comidas_plan_id_fkey') THEN
        ALTER TABLE comidas ADD CONSTRAINT comidas_plan_id_fkey
            FOREIGN KEY (plan_id) REFERENCES planes(id) ON DELETE CASCADE;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS planes_usuario_cliente_id_idx ON planes(usuario_cliente_id);
CREATE INDEX IF NOT EXISTS planes_nutricionista_id_idx ON planes(nutricionista_id);


-- ===== db\migraciones\016_cliente_id_opcional.sql =====
-- Hito 3 Â· Un cliente solicita su plan sin ficha histÃ³rica.
-- planes.cliente_id apunta a la tabla Â«clientesÂ» de los talleres. Cuando un
-- cliente solicita su propio plan, el dueÃ±o sale del token (dueno y
-- usuario_cliente_id), asÃ­ que la ficha histÃ³rica pasa a ser opcional.
-- La clave forÃ¡nea se conserva: si hay ficha, tiene que existir.
-- Es idempotente: se puede aplicar mÃ¡s de una vez.
ALTER TABLE planes ALTER COLUMN cliente_id DROP NOT NULL;


-- ===== db\migraciones\017_pagos.sql =====
CREATE SCHEMA IF NOT EXISTS cola;

CREATE TABLE IF NOT EXISTS cola.mensajes (
    id bigserial PRIMARY KEY,
    tema text NOT NULL,
    cuerpo text NOT NULL,
    creado_en timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    procesado_en timestamptz
);

CREATE INDEX IF NOT EXISTS mensajes_pendientes_idx
    ON cola.mensajes (tema, id) WHERE procesado_en IS NULL;

CREATE TABLE IF NOT EXISTS solicitudes_pago (
    id bigserial PRIMARY KEY,
    plan_id bigint NOT NULL REFERENCES planes(id),
    clave text NOT NULL UNIQUE,
    monto bigint NOT NULL CHECK (monto > 0),
    cupon text NOT NULL DEFAULT '',
    estado text NOT NULL CHECK (estado IN ('pendiente', 'aprobado', 'rechazado')),
    monto_cobrado bigint NOT NULL DEFAULT 0,
    motivo text NOT NULL DEFAULT '',
    creado timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS solicitudes_pago_plan_id_idx ON solicitudes_pago(plan_id);


-- ===== pagos\db\esquema.sql =====
CREATE TABLE IF NOT EXISTS cobros (
    clave text PRIMARY KEY,
    plan_id bigint NOT NULL,
    monto int NOT NULL CHECK (monto > 0),
    cupon text NOT NULL DEFAULT '',
    monto_cobrado int NOT NULL,
    tarjeta_final text NOT NULL,
    estado text NOT NULL CHECK (estado IN ('procesando', 'aprobado', 'rechazado')),
    motivo text NOT NULL DEFAULT '',
    creado_en timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS cupones (
    codigo text PRIMARY KEY,
    descuento int NOT NULL CHECK (descuento BETWEEN 0 AND 100),
    activo boolean NOT NULL DEFAULT true
);

INSERT INTO cupones (codigo, descuento, activo)
VALUES ('BIENVENIDA10', 10, true)
ON CONFLICT (codigo) DO NOTHING;
