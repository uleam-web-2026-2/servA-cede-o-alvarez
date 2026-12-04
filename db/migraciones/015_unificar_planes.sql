-- Unifica el flujo histórico de /planes y la vista completa de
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
