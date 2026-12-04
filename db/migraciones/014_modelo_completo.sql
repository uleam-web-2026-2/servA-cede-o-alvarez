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
