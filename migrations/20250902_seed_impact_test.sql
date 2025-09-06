
-- Crear proyecto y simulación de prueba
INSERT INTO projects (id, name, currency) VALUES ('6d952e99-2761-4a9c-ad4d-7b8e0b06e889', 'Proyecto Test', 'COP');
INSERT INTO simulations (id, project_id, type, area_m2, floors, finish_grade, params_jsonb) VALUES ('6d952e99-2761-4a9c-ad4d-7b8e0b06e889', '6d952e99-2761-4a9c-ad4d-7b8e0b06e889', 'obra', 100, 2, 'media', '{}');

-- Insertar materiales reciclados y normales
INSERT INTO materials (id, code, name, unit, category, recycled, specs_jsonb) VALUES
    ('11111111-1111-1111-1111-111111111111', 'MAT-REC-01', 'Acero reciclado', 'kg', 'estructura', true, '{"rcd_kg_per_unit": 0.2}'),
    ('22222222-2222-2222-2222-222222222222', 'MAT-REC-02', 'Hormigón reciclado', 'kg', 'estructura', true, '{"rcd_kg_per_unit": 0.5}'),
    ('33333333-3333-3333-3333-333333333333', 'MAT-NORM-01', 'Ladrillo', 'unidad', 'mampostería', false, '{}');

-- Insertar cost_estimate asociado a la simulación
INSERT INTO cost_estimates (simulation_id, version, status, subtotal, aiu_total, contingency, grand_total, snapshot_jsonb)
VALUES ('6d952e99-2761-4a9c-ad4d-7b8e0b06e889', 1, 'aprobado', 1000, 100, 50, 1150, '{}');

-- Usar los IDs autoincrementales de los materiales
-- Acero reciclado: id=1, Hormigón reciclado: id=2, Ladrillo: id=3
-- Cost_estimate: id=1

-- Insertar cost_items para materiales reciclados y normales
INSERT INTO cost_items (estimate_id, category, ref_type, ref_id, quantity, unit, unit_price, subtotal, metadata_jsonb) VALUES
    (1, 'material', 'material', '11111111-1111-1111-1111-111111111111', 100, 'kg', 2, 200, '{}'),
    (1, 'material', 'material', '22222222-2222-2222-2222-222222222222', 50, 'kg', 1, 50, '{}'),
    (1, 'material', 'material', '33333333-3333-3333-3333-333333333333', 500, 'unidad', 0.5, 250, '{}');

-- Insertar factores de emisión para materiales
INSERT INTO emission_factors (ref_type, ref_id, unit, co2e_per_unit) VALUES
    ('material', '11111111-1111-1111-1111-111111111111', 'kg', 0.3),
    ('material', '22222222-2222-2222-2222-222222222222', 'kg', 0.1),
    ('material', '33333333-3333-3333-3333-333333333333', 'unidad', 0.05);
