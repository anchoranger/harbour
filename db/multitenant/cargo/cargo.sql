CREATE TABLE cargos
(
    id                 bigserial PRIMARY KEY,
    name               text    NOT NULL,
    description        text    NOT NULL,
    quantity           decimal NOT NULL,
    unit_of_measure_id bigint  NOT NULL REFERENCES unit_of_measures (id),
    unit_height_m      decimal NOT NULL,
    unit_width_m       decimal NOT NULL,
    unit_length_m      decimal NOT NULL
);

-- name: CountCargos :one
WITH cargo_movements AS (
    SELECT oli.cargo_id, 'onloading'::text AS movement_stage, ol.created_at, ol.shipping_label_id
    FROM onloading_list_items oli
             JOIN onloading_labels ol ON ol.shipping_label_id = oli.onloading_label_id
    UNION ALL
    SELECT uli.cargo_id, 'unloading'::text AS movement_stage, ul.created_at, ul.shipping_label_id
    FROM unloading_list_items uli
             JOIN unloading_labels ul ON ul.shipping_label_id = uli.unloading_label_id
),
latest_movement AS (
    SELECT DISTINCT ON (cargo_id) cargo_id, movement_stage
    FROM cargo_movements
    ORDER BY cargo_id, created_at DESC, shipping_label_id DESC, movement_stage DESC
)
SELECT COUNT(*)::bigint
FROM cargos c
         LEFT JOIN latest_movement lm ON lm.cargo_id = c.id
WHERE (sqlc.narg(unit_of_measure_id)::bigint IS NULL OR c.unit_of_measure_id = sqlc.narg(unit_of_measure_id))
  AND (sqlc.narg(company_id)::bigint IS NULL OR EXISTS(
        SELECT 1
        FROM shipping_list_items sli
                 JOIN shipping_labels sl ON sl.id = sli.shipping_label_id
        WHERE sli.cargo_id = c.id
          AND (sl.company_id = sqlc.narg(company_id) OR sl.shipping_company_id = sqlc.narg(company_id))
    ))
  AND (sqlc.narg(vessel_id)::bigint IS NULL OR EXISTS(
        SELECT 1
        FROM onloading_list_items oli
                 JOIN onloading_labels ol ON ol.shipping_label_id = oli.onloading_label_id
        WHERE oli.cargo_id = c.id AND ol.vessel_id = sqlc.narg(vessel_id)
        UNION ALL
        SELECT 1
        FROM unloading_list_items uli
                 JOIN unloading_labels ul ON ul.shipping_label_id = uli.unloading_label_id
        WHERE uli.cargo_id = c.id AND ul.vessel_id = sqlc.narg(vessel_id)
    ))
  AND (sqlc.narg(container_id)::bigint IS NULL OR EXISTS(
        SELECT 1 FROM container_cargos cc
        WHERE cc.cargo_id = c.id AND cc.container_id = sqlc.narg(container_id)
    ))
  AND (sqlc.narg(latest_stage)::text IS NULL OR
       COALESCE(lm.movement_stage, 'registered') = sqlc.narg(latest_stage))
  AND (sqlc.arg(search_query)::text = '' OR
       concat_ws(' ', c.id::text, c.name, c.description) ILIKE '%' || sqlc.arg(search_query)::text || '%');

-- name: ListCargos :many
WITH cargo_movements AS (
    SELECT oli.cargo_id, 'onloading'::text AS movement_stage, ol.created_at, ol.shipping_label_id
    FROM onloading_list_items oli
             JOIN onloading_labels ol ON ol.shipping_label_id = oli.onloading_label_id
    UNION ALL
    SELECT uli.cargo_id, 'unloading'::text AS movement_stage, ul.created_at, ul.shipping_label_id
    FROM unloading_list_items uli
             JOIN unloading_labels ul ON ul.shipping_label_id = uli.unloading_label_id
),
latest_movement AS (
    SELECT DISTINCT ON (cargo_id) cargo_id, movement_stage
    FROM cargo_movements
    ORDER BY cargo_id, created_at DESC, shipping_label_id DESC, movement_stage DESC
)
SELECT c.id,
       c.name,
       c.description,
       c.quantity::double precision AS quantity,
       u.id AS unit_of_measure_id,
       u.abbreviation AS unit_of_measure_abbreviation,
       u.description AS unit_of_measure_description,
       c.unit_height_m::double precision AS unit_height_m,
       c.unit_width_m::double precision AS unit_width_m,
       c.unit_length_m::double precision AS unit_length_m,
       COALESCE(lm.movement_stage, 'registered')::text AS latest_stage
FROM cargos c
         JOIN unit_of_measures u ON u.id = c.unit_of_measure_id
         LEFT JOIN latest_movement lm ON lm.cargo_id = c.id
WHERE (sqlc.narg(unit_of_measure_id)::bigint IS NULL OR c.unit_of_measure_id = sqlc.narg(unit_of_measure_id))
  AND (sqlc.narg(company_id)::bigint IS NULL OR EXISTS(
        SELECT 1
        FROM shipping_list_items sli
                 JOIN shipping_labels sl ON sl.id = sli.shipping_label_id
        WHERE sli.cargo_id = c.id
          AND (sl.company_id = sqlc.narg(company_id) OR sl.shipping_company_id = sqlc.narg(company_id))
    ))
  AND (sqlc.narg(vessel_id)::bigint IS NULL OR EXISTS(
        SELECT 1
        FROM onloading_list_items oli
                 JOIN onloading_labels ol ON ol.shipping_label_id = oli.onloading_label_id
        WHERE oli.cargo_id = c.id AND ol.vessel_id = sqlc.narg(vessel_id)
        UNION ALL
        SELECT 1
        FROM unloading_list_items uli
                 JOIN unloading_labels ul ON ul.shipping_label_id = uli.unloading_label_id
        WHERE uli.cargo_id = c.id AND ul.vessel_id = sqlc.narg(vessel_id)
    ))
  AND (sqlc.narg(container_id)::bigint IS NULL OR EXISTS(
        SELECT 1 FROM container_cargos cc
        WHERE cc.cargo_id = c.id AND cc.container_id = sqlc.narg(container_id)
    ))
  AND (sqlc.narg(latest_stage)::text IS NULL OR
       COALESCE(lm.movement_stage, 'registered') = sqlc.narg(latest_stage))
  AND (sqlc.arg(search_query)::text = '' OR
       concat_ws(' ', c.id::text, c.name, c.description) ILIKE '%' || sqlc.arg(search_query)::text || '%')
ORDER BY c.id DESC
LIMIT sqlc.arg(result_limit)::integer
OFFSET sqlc.arg(result_offset)::bigint;

-- name: GetCargo :one
SELECT c.id,
       c.name,
       c.description,
       c.quantity::double precision AS quantity,
       u.id AS unit_of_measure_id,
       u.abbreviation AS unit_of_measure_abbreviation,
       u.description AS unit_of_measure_description,
       c.unit_height_m::double precision AS unit_height_m,
       c.unit_width_m::double precision AS unit_width_m,
       c.unit_length_m::double precision AS unit_length_m
FROM cargos c
         JOIN unit_of_measures u ON u.id = c.unit_of_measure_id
WHERE c.id = $1;

-- name: ListCargoCompanies :many
SELECT company.id, company.name
FROM (
         SELECT sl.company_id AS id
         FROM shipping_list_items sli
                  JOIN shipping_labels sl ON sl.id = sli.shipping_label_id
         WHERE sli.cargo_id = sqlc.arg(cargo_id)
         UNION
         SELECT sl.shipping_company_id AS id
         FROM shipping_list_items sli
                  JOIN shipping_labels sl ON sl.id = sli.shipping_label_id
         WHERE sli.cargo_id = sqlc.arg(cargo_id)
     ) related
         JOIN companies company ON company.id = related.id
ORDER BY company.name, company.id;

-- name: ListCargoContainers :many
SELECT container.id,
       container.cin,
       size.id AS size_id,
       size.width_ft,
       size.length_ft,
       size.height_ft
FROM container_cargos cc
         JOIN containers container ON container.id = cc.container_id
         JOIN container_standardized_sizes size ON size.id = container.size_id
WHERE cc.cargo_id = $1
ORDER BY container.cin, container.id;

-- name: GetLatestCargoShippingList :one
SELECT sl.id,
       sl.port_id,
       port.name AS port_name,
       sl.company_id,
       company.name AS company_name,
       sl.shipping_company_id,
       shipping_company.name AS shipping_company_name,
       sl.remarks,
       sl.created_at,
       (SELECT COUNT(*)::bigint
        FROM shipping_list_items list_item
                 JOIN shipping_list_item_images image ON image.shipping_list_item_id = list_item.id
        WHERE list_item.shipping_label_id = sl.id) AS evidence_count
FROM shipping_labels sl
         JOIN ports port ON port.id = sl.port_id
         JOIN companies company ON company.id = sl.company_id
         JOIN companies shipping_company ON shipping_company.id = sl.shipping_company_id
WHERE EXISTS(
    SELECT 1 FROM shipping_list_items item
    WHERE item.shipping_label_id = sl.id AND item.cargo_id = sqlc.arg(cargo_id)
)
ORDER BY sl.created_at DESC, sl.id DESC
LIMIT 1;

-- name: ListShippingListRoutes :many
SELECT route.order_no,
       address.id AS address_id,
       concat_ws(', ', NULLIF(address.unit_no, ''), address.address1, address.address2,
                 address.address3, address.city, address.state, address.postcode, address.country_code) AS formatted_address,
       route.callsign
FROM shipping_routes route
         JOIN addresses address ON address.id = route.address_id
WHERE route.shipping_label_id = $1
ORDER BY route.order_no;

-- name: ListShippingListCargoReferences :many
SELECT cargo.id, cargo.name
FROM shipping_list_items item
         JOIN cargos cargo ON cargo.id = item.cargo_id
WHERE item.shipping_label_id = $1
ORDER BY item.id;

-- name: ListCargoShippingMovements :many
SELECT movement.*
FROM (
         SELECT 'onloading'::text AS movement_type,
                ol.shipping_label_id AS movement_id,
                ol.shipping_label_id,
                vessel.id AS vessel_id,
                vessel.name AS vessel_name,
                ol.remarks,
                ol.created_at,
                (SELECT COUNT(*)::bigint
                 FROM onloading_list_items item
                          JOIN onloading_list_item_images image ON image.onloading_list_item_id = item.id
                 WHERE item.onloading_label_id = ol.shipping_label_id) AS evidence_count
         FROM onloading_labels ol
                  JOIN vessels vessel ON vessel.id = ol.vessel_id
         WHERE EXISTS(
             SELECT 1 FROM onloading_list_items item
             WHERE item.onloading_label_id = ol.shipping_label_id
               AND item.cargo_id = sqlc.arg(cargo_id)
         )
         UNION ALL
         SELECT 'unloading'::text AS movement_type,
                ul.shipping_label_id AS movement_id,
                ul.shipping_label_id,
                vessel.id AS vessel_id,
                vessel.name AS vessel_name,
                ul.remarks,
                ul.created_at,
                (SELECT COUNT(*)::bigint
                 FROM unloading_list_items item
                          JOIN unloading_list_item_images image ON image.unloading_list_item_id = item.id
                 WHERE item.unloading_label_id = ul.shipping_label_id) AS evidence_count
         FROM unloading_labels ul
                  JOIN vessels vessel ON vessel.id = ul.vessel_id
         WHERE EXISTS(
             SELECT 1 FROM unloading_list_items item
             WHERE item.unloading_label_id = ul.shipping_label_id
               AND item.cargo_id = sqlc.arg(cargo_id)
         )
     ) movement
ORDER BY movement.created_at DESC, movement.movement_id DESC;

-- name: ListOnloadingMovementCargoReferences :many
SELECT cargo.id, cargo.name
FROM onloading_list_items item
         JOIN cargos cargo ON cargo.id = item.cargo_id
WHERE item.onloading_label_id = $1
ORDER BY item.id;

-- name: ListUnloadingMovementCargoReferences :many
SELECT cargo.id, cargo.name
FROM unloading_list_items item
         JOIN cargos cargo ON cargo.id = item.cargo_id
WHERE item.unloading_label_id = $1
ORDER BY item.id;

-- name: CargoUnitOfMeasureExists :one
SELECT EXISTS(SELECT 1 FROM unit_of_measures WHERE id = $1);

-- name: CreateCargo :one
INSERT INTO cargos (name, description, quantity, unit_of_measure_id, unit_height_m, unit_width_m, unit_length_m)
VALUES (sqlc.arg(name), sqlc.arg(description), sqlc.arg(quantity)::double precision, sqlc.arg(unit_of_measure_id),
        sqlc.arg(unit_height_m)::double precision, sqlc.arg(unit_width_m)::double precision,
        sqlc.arg(unit_length_m)::double precision)
RETURNING id;

-- name: UpdateCargo :execrows
UPDATE cargos
SET name               = CASE WHEN sqlc.arg(update_name)::boolean THEN sqlc.arg(name)::text ELSE name END,
    description        = CASE WHEN sqlc.arg(update_description)::boolean THEN sqlc.arg(description)::text ELSE description END,
    quantity           = CASE WHEN sqlc.arg(update_quantity)::boolean THEN sqlc.arg(quantity)::double precision ELSE quantity END,
    unit_of_measure_id = CASE WHEN sqlc.arg(update_unit_of_measure)::boolean THEN sqlc.arg(unit_of_measure_id)::bigint ELSE unit_of_measure_id END,
    unit_height_m      = CASE WHEN sqlc.arg(update_unit_height)::boolean THEN sqlc.arg(unit_height_m)::double precision ELSE unit_height_m END,
    unit_width_m       = CASE WHEN sqlc.arg(update_unit_width)::boolean THEN sqlc.arg(unit_width_m)::double precision ELSE unit_width_m END,
    unit_length_m      = CASE WHEN sqlc.arg(update_unit_length)::boolean THEN sqlc.arg(unit_length_m)::double precision ELSE unit_length_m END
WHERE id = sqlc.arg(cargo_id);

-- name: ListUnitOfMeasures :many
SELECT id, abbreviation, description
FROM unit_of_measures
ORDER BY abbreviation, id;
