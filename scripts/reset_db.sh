#!/bin/bash
# Script para resetear tablas clave y aplicar migraciones y seed
set -e
DB="ecocirculardb"
USER="simulador"


psql -U $USER -d $DB <<EOF
DROP TABLE IF EXISTS cost_items, emission_factors, materials, cost_estimates, projects, simulations CASCADE;
EOF

psql -U $USER -d $DB -f migrations/001_init.up.sql
psql -U $USER -d $DB -f migrations/20250902_seed_impact_test.sql

echo "Base de datos reseteada y seed aplicado."
