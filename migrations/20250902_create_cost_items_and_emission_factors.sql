-- Tabla: cost_items
CREATE TABLE IF NOT EXISTS cost_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    estimate_id UUID REFERENCES cost_estimates(id) ON DELETE CASCADE,
    category TEXT,
    ref_type TEXT,
    ref_id UUID NULL,
    quantity NUMERIC,
    unit TEXT,
    unit_price NUMERIC,
    subtotal NUMERIC,
    metadata_jsonb JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- Tabla: emission_factors
CREATE TABLE IF NOT EXISTS emission_factors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ref_type TEXT,
    ref_id UUID NULL,
    unit TEXT,
    co2e_per_unit NUMERIC
);

-- Índices útiles
CREATE INDEX IF NOT EXISTS idx_cost_items_estimate_id ON cost_items(estimate_id);
CREATE INDEX IF NOT EXISTS idx_emission_factors_ref_type_ref_id ON emission_factors(ref_type, ref_id);
