-- projects
CREATE TABLE projects (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    currency TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT now()
);

-- simulations
CREATE TABLE simulations (
    id UUID PRIMARY KEY,
    project_id UUID REFERENCES projects(id),
    type TEXT NOT NULL,
    area_m2 NUMERIC NOT NULL,
    floors INT NOT NULL,
    finish_grade TEXT NOT NULL,
    params_jsonb JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now()
);

-- typologies
CREATE TABLE typologies (
    id SERIAL PRIMARY KEY,
    code TEXT NOT NULL,
    name TEXT NOT NULL,
    defaults_jsonb JSONB
);

-- materials
CREATE TABLE materials (
    id SERIAL PRIMARY KEY,
    code TEXT NOT NULL,
    name TEXT NOT NULL,
    unit TEXT NOT NULL,
    category TEXT NOT NULL,
    recycled BOOL NOT NULL,
    specs_jsonb JSONB
);

-- material_prices
CREATE TABLE material_prices (
    id SERIAL PRIMARY KEY,
    material_id INT REFERENCES materials(id),
    region TEXT NOT NULL,
    vendor TEXT,
    unit_price NUMERIC NOT NULL,
    effective_from DATE NOT NULL,
    effective_to DATE
);
CREATE INDEX idx_material_prices ON material_prices(material_id, region, effective_from DESC);

-- services
CREATE TABLE services (
    id SERIAL PRIMARY KEY,
    code TEXT NOT NULL,
    name TEXT NOT NULL,
    specialty TEXT NOT NULL,
    formula_jsonb JSONB
);

-- service_rates
CREATE TABLE service_rates (
    id SERIAL PRIMARY KEY,
    service_id INT REFERENCES services(id),
    region TEXT NOT NULL,
    unit_price NUMERIC NOT NULL,
    effective_from DATE NOT NULL
);

-- rules
CREATE TABLE rules (
    id SERIAL PRIMARY KEY,
    scope TEXT NOT NULL,
    language TEXT NOT NULL,
    expr_text TEXT NOT NULL,
    severity TEXT NOT NULL,
    active BOOL NOT NULL
);

-- cost_estimates
CREATE TABLE cost_estimates (
    id SERIAL PRIMARY KEY,
    simulation_id UUID REFERENCES simulations(id),
    version INT NOT NULL,
    status TEXT NOT NULL,
    subtotal NUMERIC NOT NULL,
    aiu_total NUMERIC NOT NULL,
    contingency NUMERIC NOT NULL,
    grand_total NUMERIC NOT NULL,
    snapshot_jsonb JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT now()
);

-- cost_items
CREATE TABLE cost_items (
    id SERIAL PRIMARY KEY,
    estimate_id INT REFERENCES cost_estimates(id),
    category TEXT NOT NULL,
    ref_type TEXT NOT NULL,
    ref_id UUID,
    quantity NUMERIC NOT NULL,
    unit TEXT NOT NULL,
    unit_price NUMERIC NOT NULL,
    subtotal NUMERIC NOT NULL,
    metadata_jsonb JSONB
);

-- emission_factors
CREATE TABLE emission_factors (
    id SERIAL PRIMARY KEY,
    ref_type TEXT NOT NULL,
    ref_id INT,
    unit TEXT NOT NULL,
    co2e_per_unit NUMERIC NOT NULL
);

-- scenarios
CREATE TABLE scenarios (
    id SERIAL PRIMARY KEY,
    simulation_id UUID REFERENCES simulations(id),
    name TEXT NOT NULL,
    params_jsonb JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT now()
);

-- scenario_results
CREATE TABLE scenario_results (
    id SERIAL PRIMARY KEY,
    scenario_id INT REFERENCES scenarios(id),
    estimate_snapshot_jsonb JSONB,
    mrv_snapshot_jsonb JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT now()
);

-- reports
CREATE TABLE reports (
    id SERIAL PRIMARY KEY,
    simulation_id UUID REFERENCES simulations(id),
    scenario_id INT,
    kind TEXT NOT NULL,
    status TEXT NOT NULL,
    storage_key TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT now(),
    done_at TIMESTAMP
);
