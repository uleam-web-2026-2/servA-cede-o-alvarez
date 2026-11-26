-- Taller 13 · punto 1. Cada plan guarda el nombre de la cuenta que lo creó.
-- Se aplica con el usuario administrador (la API corre con api_planes y
-- AUTO_MIGRATE=false, así que no puede cambiar la tabla por su cuenta).
-- Los planes que ya existían quedan sin dueño ('') y no generan avisos.
ALTER TABLE planes ADD COLUMN IF NOT EXISTS dueno text NOT NULL DEFAULT '';
