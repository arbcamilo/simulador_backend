INSERT INTO materials (code, name, unit, category, recycled, specs_jsonb) VALUES
('MAT001', 'Cemento Portland', 'kg', 'cemento', false, '{}'),
('MAT002', 'Arena', 'm3', 'agregado', false, '{}'),
('MAT003', 'Grava', 'm3', 'agregado', false, '{}'),
('MAT004', 'Acero Corrugado', 'kg', 'acero', false, '{}'),
('MAT005', 'Ladrillo', 'unidad', 'mampostería', false, '{}'),
('MAT006', 'Bloque', 'unidad', 'mampostería', true, '{}'),
('MAT007', 'Madera', 'm3', 'madera', true, '{}'),
('MAT008', 'Pintura', 'litro', 'acabado', false, '{}'),
('MAT009', 'Cerámica', 'm2', 'acabado', false, '{}'),
('MAT010', 'Vidrio', 'm2', 'acabado', false, '{}');

INSERT INTO material_prices (material_id, region, vendor, unit_price, effective_from)
SELECT id, 'nacional', NULL, 1000 + id * 100, '2024-01-01' FROM materials WHERE id <= 5;
INSERT INTO material_prices (material_id, region, vendor, unit_price, effective_from)
SELECT id, 'regional', 'ProveedorX', 1200 + id * 80, '2024-01-01' FROM materials WHERE id > 5;
