-- name: BuscarPlan :one
SELECT p.id,
       p.cliente_id,
       p.nombre,
       p.calorias_diarias,
       p.estado,
       p.dueno,
       p.usuario_cliente_id,
       p.nutricionista_id,
       p.creado,
       c.id AS cliente_id_ref,
       c.nombre AS cliente_nombre,
       c.correo AS cliente_correo,
       c.objetivo_calorico AS cliente_objetivo_calorico
FROM planes AS p
LEFT JOIN clientes AS c ON c.id = p.cliente_id
WHERE p.id = $1;

-- name: GuardarPlan :execrows
UPDATE planes
SET cliente_id = $2,
    nombre = $3,
    calorias_diarias = $4,
    estado = $5,
    usuario_cliente_id = $6,
    nutricionista_id = $7
WHERE id = $1;
