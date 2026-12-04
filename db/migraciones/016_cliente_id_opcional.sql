-- Hito 3 · Un cliente solicita su plan sin ficha histórica.
-- planes.cliente_id apunta a la tabla «clientes» de los talleres. Cuando un
-- cliente solicita su propio plan, el dueño sale del token (dueno y
-- usuario_cliente_id), así que la ficha histórica pasa a ser opcional.
-- La clave foránea se conserva: si hay ficha, tiene que existir.
-- Es idempotente: se puede aplicar más de una vez.
ALTER TABLE planes ALTER COLUMN cliente_id DROP NOT NULL;
