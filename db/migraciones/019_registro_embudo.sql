-- Hito 3 · Registro desde una red social. Es idempotente.

-- El perfil guarda de dónde llegó la persona (?ref=tiktok) y si aceptó que la
-- contacten. Aceptar es opcional: por defecto, no.
ALTER TABLE usuarios ADD COLUMN IF NOT EXISTS origen text NOT NULL DEFAULT '';
ALTER TABLE usuarios ADD COLUMN IF NOT EXISTS acepta_contacto boolean NOT NULL DEFAULT false;

-- Tabla de eventos del embudo: una fila por usuario que llegó por un enlace con
-- origen. Cuándo llegó, cuándo se registró y cuándo completó la operación
-- principal (pagar su plan) usando el cupón.
CREATE TABLE IF NOT EXISTS eventos_embudo (
    id bigserial PRIMARY KEY,
    usuario_id bigint NOT NULL UNIQUE REFERENCES usuarios(id) ON DELETE CASCADE,
    origen text NOT NULL,
    llego_en timestamptz NOT NULL,
    registrado_en timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    completado_en timestamptz,
    cupon text NOT NULL DEFAULT '',
    CHECK (llego_en <= registrado_en),
    CHECK (completado_en IS NULL OR completado_en >= registrado_en)
);

CREATE INDEX IF NOT EXISTS eventos_embudo_origen_idx ON eventos_embudo (origen);
