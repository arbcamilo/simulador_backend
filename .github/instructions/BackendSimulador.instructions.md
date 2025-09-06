# Prompt para agente (Copilot/Cursor) — Backend: Simulador de Obra (Go + PostgreSQL)

> **Resumen**: Implementar **solo el backend** en **Go (1.22+)** para un *Simulador de Obra*. La arquitectura debe ser **orientada al dominio** (Domain-Driven Design) y seguir **Arquitectura Limpia (Clean Architecture)**. La base de datos será **PostgreSQL**. Por ahora **no implementar autenticación/seguridad** (el sistema debe funcionar tanto con usuarios autenticados como anónimos). El frontend (Bootstrap) se hará aparte y consumirá la API REST JSON.

---

## Requerimientos técnicos y stack (forzar al agente a usar esto)

- Go 1.22
- Framework HTTP: `github.com/gin-gonic/gin`
- Conexión DB: `github.com/jackc/pgx/v5`
- SQL type-safe code: **sqlc** (usar SQL crudo + sqlc para generar tipos y queries)
- Migraciones: `github.com/golang-migrate/migrate/v4`
- Configuración: `github.com/spf13/viper`
- Logging: `go.uber.org/zap`
- Validación DTOs: `github.com/go-playground/validator/v10`
- Background jobs / cola (opcional): Redis + `github.com/hibiken/asynq` (sí implementarlo en forma de módulos pero puede mockearse si infra no está disponible)
- Reportes: `github.com/xuri/excelize/v2` para Excel, y una librería PDF estable (si no está disponible, generar HTML y convertir en PDF con wkhtmltopdf en producción)
- Storage: S3 compatible (`github.com/minio/minio-go/v7`) o almacenamiento local para desarrollo
- Observabilidad: métricas Prometheus (`github.com/prometheus/client_golang`) y `pprof`
- Testing: `testing` estándar + `github.com/stretchr/testify` para asserts
- Linter: `golangci-lint`
- Container: `Dockerfile` y `docker-compose.yaml` con servicios: api, postgres, redis (opcional)

> Nota para el agente: **usar sqlc** como la forma principal de acceso a la base de datos (no usar ORM). Las queries complejas se colocan en archivos SQL versionados.

---

## Principios de diseño

1. **Orientado al dominio (DDD)**: separar `domain` (entidades, value objects, agregados), `application` (casos de uso / servicios), `infrastructure` (db, external clients), `interfaces` (http handlers).  
2. **Arquitectura limpia**: capas con dependencias dirigidas hacia adentro (interfaces del dominio expuestas hacia infra).  
3. **Transaccionalidad**: los casos de uso que mutan datos deben usar transacciones (pgx.Tx).  
4. **Idempotencia y jobs**: operaciones de importación y generación de reportes deben encolarse y ser idempotentes.  
5. **Documentación**: generar OpenAPI (Swagger) mínimo para todos los endpoints.

---

## Estructura mínima de proyecto (sugerida)

```
/cmd/api/main.go
/internal/config
/internal/interfaces/http (handlers, routes, middleware)
/internal/interfaces/storage (s3 local impl)
/internal/infrastructure/postgres (sqlc generated + db conn)
/internal/infrastructure/redis (asynq client)
/internal/application (usecases / services)
/internal/domain (entities, value objects, repos interfaces)
/internal/repository (implementations que usan sqlc)
/internal/jobs (handlers asynq)
/pkg/errors
/migrations
/sqlc.yaml
/openapi
/deploy/docker-compose.yaml
/Dockerfile
```

---

## Modelo de dominio resumido (tablas clave)

> Implementar migraciones SQL en `/migrations` que creen al menos las tablas listadas a continuación.

- `projects` (id UUID PK, name, currency, created_at)
- `simulations` (id UUID, project_id FK, type TEXT, area_m2 NUMERIC, floors INT, finish_grade TEXT, params_jsonb, created_at, updated_at)
- `typologies` (id, code, name, defaults_jsonb)
- `materials` (id, code, name, unit, category, recycled BOOL, specs_jsonb)
- `material_prices` (id, material_id FK, region TEXT, vendor TEXT NULL, unit_price NUMERIC, effective_from DATE, effective_to DATE NULL)
- `services` (id, code, name, specialty, formula_jsonb)
- `service_rates` (id, service_id, region, unit_price NUMERIC, effective_from DATE)
- `rules` (id, scope, language, expr_text, severity, active BOOL)
- `cost_estimates` (id, simulation_id FK, version INT, status TEXT, subtotal NUMERIC, aiu_total NUMERIC, contingency NUMERIC, grand_total NUMERIC, snapshot_jsonb, created_at)
- `cost_items` (id, estimate_id FK, category TEXT, ref_type TEXT, ref_id UUID NULL, quantity NUMERIC, unit TEXT, unit_price NUMERIC, subtotal NUMERIC, metadata_jsonb)
- `emission_factors` (id, ref_type, ref_id NULL, unit, co2e_per_unit NUMERIC)
- `scenarios` (id, simulation_id, name, params_jsonb, created_at)
- `scenario_results` (id, scenario_id, estimate_snapshot_jsonb, mrv_snapshot_jsonb, created_at)
- `reports` (id, simulation_id, scenario_id NULL, kind TEXT, status TEXT, storage_key TEXT, created_at, done_at)

> Incluir índices para `material_prices(material_id, region, effective_from DESC)` y claves foráneas adecuadas.

---

## Casos de uso / Endpoints (REST v1)

> El prompt debe pedir al agente que implemente todos estos endpoints con control de errores, validaciones y tests unitarios para la lógica de negocio.

### Simulaciones y proyectos
- [x] `POST /v1/projects` → crea proyecto (name, currency)  
- [x] `GET /v1/projects/{id}`  
- `POST /v1/simulations` → crea simulación (project_id, type, area_m2, floors, finish_grade, params)  
- `PUT /v1/simulations/{id}` → actualizar  
- `GET /v1/simulations/{id}` → ver simulación + última estimación (si existe)

### Catálogos
- `GET /v1/catalog/typologies`  
- `GET /v1/catalog/materials` (filtros: categoria, reciclado, region)  
- `GET /v1/catalog/materials/{id}`  
- `GET /v1/catalog/materials/{id}/prices?region=`  
- `GET /v1/catalog/services`  

### Reglas
- `GET /v1/rules`  
- `POST /v1/rules` (admin mode; pero como no hay auth, puede ser endpoint protegido en futuro)

### Estimación y cálculo
- `POST /v1/simulations/{id}/estimate` → dispara cálculo y persiste `cost_estimates` y `cost_items`; retorna estimate_id y resumen  
- `GET /v1/simulations/{id}/estimate` → recuperar estimate actual  

### Impacto ambiental (MRV)
- `GET /v1/simulations/{id}/impact` → CO2e total, CO2e evitado, RCD potencial

### Escenarios
- `POST /v1/simulations/{id}/scenarios` → crear escenario (optimista/prudente/reservado/custom)  
- `GET /v1/simulations/{id}/scenarios`  
- `POST /v1/scenarios/{id}/recompute` → recalcular

### Reportes / Exportación
- `POST /v1/reports` → solicita reporte (simulation_id, scenario_id?, kind=pdf|excel) → encola job  
- `GET /v1/reports/{id}` → estado + URL de descarga

---

## Reglas de negocio (resumen que debe implementar el agente)

1. **Motor de reglas** (evaluar expresiones CEL o JSONLogic): verificar consistencia de entrada (ej: `area_m2 > 0`, `area_m2 / floors >= 20`) y retornar lista de violaciones.  
2. **Fórmulas de partidas**: `services.formula_jsonb` define cómo calcular qty a partir de `area_m2`, `floors` u otros parámetros. Ejemplos:  
   - Piso cerámico: `qty_m2 = area_m2`  
   - Pintura interior: `qty_litros = area_m2 * 0.3`  
   - Cableado: `qty_m = area_m2 * 0.45`  
3. **Resolución de precios**: prioridad `material_prices` por `(material_id, region, effective_from DESC)`; si hay vendor preferido tomar su precio; si no, tomar global.  
4. **Cálculo AIU**: `total_aiu = subtotal * (admin_pct + unexpected_pct + profit_pct)`. `grand_total = subtotal + total_aiu + contingency`.
5. **MRV**: `co2e_total = Σ(qty * co2e_per_unit)`. Si `material.recycled=true`, aplicar factor de reducción y reportar CO2 evitado vs baseline. `rcd_potential = Σ(qty * rcd_kg_per_unit)`.
6. **Escenarios**: definir delta por tipo:  
   - Optimista: `-5% materials`, `-2% mano de obra`  
   - Prudente: base  
   - Reservado: `+10% materials`, `+5% mano de obra`, `+5% contingency`

> El agente debe implementar estos cálculos en servicios testables (unit tests) y exponerlos vía endpoints.

---

## Requerimientos de implementación (qué entregar)

1. Código completo del backend en Go con la estructura indicada.  
2. Migraciones SQL en `/migrations` para las tablas clave (mínimo esquema funcional).  
3. Archivo `sqlc.yaml` y queries SQL en `/db/sql/` necesarios para operaciones básicas (crear simulación, listar materiales, precios vigentes, crear estimate, listar estimate items).  
4. `docker-compose.yaml` con `api`, `postgres:15`, `redis` (opcional) y `minio` (opcional) para desarrollo.  
5. Tests unitarios para: motor de reglas, pricing resolution, estimation calculations, mrv calculations.  
6. Ejemplos de requests curl para flujos: crear simulación, calcular estimate, pedir impacto, crear y recompute escenario, solicitar reporte.  
7. OpenAPI (Swagger) generado para los endpoints expuestos.

---

## Criterios de aceptación (QA)

- `docker-compose up` aplica migraciones y arranca la API conectada a Postgres.  
- `POST /v1/simulations` → `POST /v1/simulations/{id}/estimate` → retorna `grand_total` y `subtotal` correctos según datos de prueba.  
- `GET /v1/simulations/{id}/impact` → devuelve `co2e_total` y `rcd_potential`.  
- Tests unitarios pasan (`go test ./...`).

---

## Notas específicas para Copilot/Cursor (instrucciones estilo prompt)

1. **Prioriza la calidad y tests**: escribe código legible, modular y con pruebas unitarias.  
2. **No usar ORM**: usa `sqlc` + `pgx` y queries SQL.  
3. **Implementa la lógica de negocio en `application` (casos de uso)** y deja `interfaces/http` solo como adaptadores.  
4. **Incluye ejemplos SQL** en `/migrations` y al menos 10 materiales y 5 precios de ejemplo (seed) para pruebas.  
5. **Documenta endpoints** con ejemplos en OpenAPI.  
6. **Si hay ambigüedades en fórmulas**, implementa versiones razonables y claras en el README con la fuente de la fórmula (comentarios).  
7. **Evitar seguridad por ahora**: no agregar auth; si el diseño requiere user_id, puede ser `NULL`.

---

## Entregables sugeridos para la primera iteración mínima (MVP)

1. `cmd/api` levantando servidor con rutas de catalogos y simulaciones.  
2. Migraciones + `docker-compose` para levantar Postgres.  
3. Implementación de `POST /v1/simulations` y `POST /v1/simulations/{id}/estimate` con cálculo completo que persiste `cost_estimates` y `cost_items`.  
4. `GET /v1/simulations/{id}/impact` implementado.  
5. Tests para estimation y mrv.  
6. README con instrucciones para levantar localmente y ejemplos curl.

---

## Mensaje final para el agente

> Implementa el backend completo descrito arriba con enfoque en DDD y Clean Architecture. Entregar código listo para ejecutar localmente con `docker-compose` y con tests que demuestren la corrección del motor de cálculo y MRV. No implementes autenticación por ahora. Sigue las convenciones de Go y buenas prácticas (context.Context, manejo de errores, logs estructurados).


---

*Fin del prompt.*

# Prompt para agente (Copilot/Cursor) — Backend: Simulador de Obra (Go + PostgreSQL)

> **Resumen**: Implementar **solo el backend** en **Go (1.22+)** para un *Simulador de Obra*. La arquitectura debe ser **orientada al dominio** (Domain-Driven Design) y seguir **Arquitectura Limpia (Clean Architecture)**. La base de datos será **PostgreSQL**. Por ahora **no implementar autenticación/seguridad** (el sistema debe funcionar tanto con usuarios autenticados como anónimos). El frontend (Bootstrap) se hará aparte y consumirá la API REST JSON.

---

## Requerimientos técnicos y stack (forzar al agente a usar esto)

- Go 1.22
- Framework HTTP: `github.com/gin-gonic/gin`
- Conexión DB: `github.com/jackc/pgx/v5`
- SQL type-safe code: **sqlc** (usar SQL crudo + sqlc para generar tipos y queries)
- Migraciones: `github.com/golang-migrate/migrate/v4`
- Configuración: `github.com/spf13/viper`
- Logging: `go.uber.org/zap`
- Validación DTOs: `github.com/go-playground/validator/v10`
- Background jobs / cola (opcional): Redis + `github.com/hibiken/asynq` (sí implementarlo en forma de módulos pero puede mockearse si infra no está disponible)
- Reportes: `github.com/xuri/excelize/v2` para Excel, y una librería PDF estable (si no está disponible, generar HTML y convertir en PDF con wkhtmltopdf en producción)
- Storage: S3 compatible (`github.com/minio/minio-go/v7`) o almacenamiento local para desarrollo
- Observabilidad: métricas Prometheus (`github.com/prometheus/client_golang`) y `pprof`
- Testing: `testing` estándar + `github.com/stretchr/testify` para asserts
- Linter: `golangci-lint`
- Container: `Dockerfile` y `docker-compose.yaml` con servicios: api, postgres, redis (opcional)

> Nota para el agente: **usar sqlc** como la forma principal de acceso a la base de datos (no usar ORM). Las queries complejas se colocan en archivos SQL versionados.

---

## Principios de diseño

1. **Orientado al dominio (DDD)**: separar `domain` (entidades, value objects, agregados), `application` (casos de uso / servicios), `infrastructure` (db, external clients), `interfaces` (http handlers).  
2. **Arquitectura limpia**: capas con dependencias dirigidas hacia adentro (interfaces del dominio expuestas hacia infra).  
3. **Transaccionalidad**: los casos de uso que mutan datos deben usar transacciones (pgx.Tx).  
4. **Idempotencia y jobs**: operaciones de importación y generación de reportes deben encolarse y ser idempotentes.  
5. **Documentación**: generar OpenAPI (Swagger) mínimo para todos los endpoints.

---

## Estructura mínima de proyecto (sugerida)

```
/cmd/api/main.go
/internal/config
/internal/interfaces/http (handlers, routes, middleware)
/internal/interfaces/storage (s3 local impl)
/internal/infrastructure/postgres (sqlc generated + db conn)
/internal/infrastructure/redis (asynq client)
/internal/application (usecases / services)
/internal/domain (entities, value objects, repos interfaces)
/internal/repository (implementations que usan sqlc)
/internal/jobs (handlers asynq)
/pkg/errors
/migrations
/sqlc.yaml
/openapi
/deploy/docker-compose.yaml
/Dockerfile
```

---

## Modelo de dominio resumido (tablas clave)

> Implementar migraciones SQL en `/migrations` que creen al menos las tablas listadas a continuación.

- `projects` (id UUID PK, name, currency, created_at)
- `simulations` (id UUID, project_id FK, type TEXT, area_m2 NUMERIC, floors INT, finish_grade TEXT, params_jsonb, created_at, updated_at)
- `typologies` (id, code, name, defaults_jsonb)
- `materials` (id, code, name, unit, category, recycled BOOL, specs_jsonb)
- `material_prices` (id, material_id FK, region TEXT, vendor TEXT NULL, unit_price NUMERIC, effective_from DATE, effective_to DATE NULL)
- `services` (id, code, name, specialty, formula_jsonb)
- `service_rates` (id, service_id, region, unit_price NUMERIC, effective_from DATE)
- `rules` (id, scope, language, expr_text, severity, active BOOL)
- `cost_estimates` (id, simulation_id FK, version INT, status TEXT, subtotal NUMERIC, aiu_total NUMERIC, contingency NUMERIC, grand_total NUMERIC, snapshot_jsonb, created_at)
- `cost_items` (id, estimate_id FK, category TEXT, ref_type TEXT, ref_id UUID NULL, quantity NUMERIC, unit TEXT, unit_price NUMERIC, subtotal NUMERIC, metadata_jsonb)
- `emission_factors` (id, ref_type, ref_id NULL, unit, co2e_per_unit NUMERIC)
- `scenarios` (id, simulation_id, name, params_jsonb, created_at)
- `scenario_results` (id, scenario_id, estimate_snapshot_jsonb, mrv_snapshot_jsonb, created_at)
- `reports` (id, simulation_id, scenario_id NULL, kind TEXT, status TEXT, storage_key TEXT, created_at, done_at)

> Incluir índices para `material_prices(material_id, region, effective_from DESC)` y claves foráneas adecuadas.

---

## Casos de uso / Endpoints (REST v1)

> El prompt debe pedir al agente que implemente todos estos endpoints con control de errores, validaciones y tests unitarios para la lógica de negocio.

### Simulaciones y proyectos
- `POST /v1/projects` → crea proyecto (name, currency)  
- `GET /v1/projects/{id}`  
- `POST /v1/simulations` → crea simulación (project_id, type, area_m2, floors, finish_grade, params)  
- `PUT /v1/simulations/{id}` → actualizar  
- `GET /v1/simulations/{id}` → ver simulación + última estimación (si existe)

### Catálogos
- `GET /v1/catalog/typologies`  
- `GET /v1/catalog/materials` (filtros: categoria, reciclado, region)  
- `GET /v1/catalog/materials/{id}`  
- `GET /v1/catalog/materials/{id}/prices?region=`  
- `GET /v1/catalog/services`  

### Reglas
- `GET /v1/rules`  
- `POST /v1/rules` (admin mode; pero como no hay auth, puede ser endpoint protegido en futuro)

### Estimación y cálculo
- `POST /v1/simulations/{id}/estimate` → dispara cálculo y persiste `cost_estimates` y `cost_items`; retorna estimate_id y resumen  
- `GET /v1/simulations/{id}/estimate` → recuperar estimate actual  

### Impacto ambiental (MRV)
- `GET /v1/simulations/{id}/impact` → CO2e total, CO2e evitado, RCD potencial

### Escenarios
- `POST /v1/simulations/{id}/scenarios` → crear escenario (optimista/prudente/reservado/custom)  
- `GET /v1/simulations/{id}/scenarios`  
- `POST /v1/scenarios/{id}/recompute` → recalcular

### Reportes / Exportación
- `POST /v1/reports` → solicita reporte (simulation_id, scenario_id?, kind=pdf|excel) → encola job  
- `GET /v1/reports/{id}` → estado + URL de descarga

---

## Reglas de negocio (resumen que debe implementar el agente)

1. **Motor de reglas** (evaluar expresiones CEL o JSONLogic): verificar consistencia de entrada (ej: `area_m2 > 0`, `area_m2 / floors >= 20`) y retornar lista de violaciones.  
2. **Fórmulas de partidas**: `services.formula_jsonb` define cómo calcular qty a partir de `area_m2`, `floors` u otros parámetros. Ejemplos:  
   - Piso cerámico: `qty_m2 = area_m2`  
   - Pintura interior: `qty_litros = area_m2 * 0.3`  
   - Cableado: `qty_m = area_m2 * 0.45`  
3. **Resolución de precios**: prioridad `material_prices` por `(material_id, region, effective_from DESC)`; si hay vendor preferido tomar su precio; si no, tomar global.  
4. **Cálculo AIU**: `total_aiu = subtotal * (admin_pct + unexpected_pct + profit_pct)`. `grand_total = subtotal + total_aiu + contingency`.
5. **MRV**: `co2e_total = Σ(qty * co2e_per_unit)`. Si `material.recycled=true`, aplicar factor de reducción y reportar CO2 evitado vs baseline. `rcd_potential = Σ(qty * rcd_kg_per_unit)`.
6. **Escenarios**: definir delta por tipo:  
   - Optimista: `-5% materials`, `-2% mano de obra`  
   - Prudente: base  
   - Reservado: `+10% materials`, `+5% mano de obra`, `+5% contingency`

> El agente debe implementar estos cálculos en servicios testables (unit tests) y exponerlos vía endpoints.

---

## Requerimientos de implementación (qué entregar)

1. Código completo del backend en Go con la estructura indicada.  
2. Migraciones SQL en `/migrations` para las tablas clave (mínimo esquema funcional).  
3. Archivo `sqlc.yaml` y queries SQL en `/db/sql/` necesarios para operaciones básicas (crear simulación, listar materiales, precios vigentes, crear estimate, listar estimate items).  
4. `docker-compose.yaml` con `api`, `postgres:15`, `redis` (opcional) y `minio` (opcional) para desarrollo.  
5. Tests unitarios para: motor de reglas, pricing resolution, estimation calculations, mrv calculations.  
6. Ejemplos de requests curl para flujos: crear simulación, calcular estimate, pedir impacto, crear y recompute escenario, solicitar reporte.  
7. OpenAPI (Swagger) generado para los endpoints expuestos.

---

## Criterios de aceptación (QA)

- `docker-compose up` aplica migraciones y arranca la API conectada a Postgres.  
- `POST /v1/simulations` → `POST /v1/simulations/{id}/estimate` → retorna `grand_total` y `subtotal` correctos según datos de prueba.  
- `GET /v1/simulations/{id}/impact` → devuelve `co2e_total` y `rcd_potential`.  
- Tests unitarios pasan (`go test ./...`).

---

## Notas específicas para Copilot/Cursor (instrucciones estilo prompt)

1. **Prioriza la calidad y tests**: escribe código legible, modular y con pruebas unitarias.  
2. **No usar ORM**: usa `sqlc` + `pgx` y queries SQL.  
3. **Implementa la lógica de negocio en `application` (casos de uso)** y deja `interfaces/http` solo como adaptadores.  
4. **Incluye ejemplos SQL** en `/migrations` y al menos 10 materiales y 5 precios de ejemplo (seed) para pruebas.  
5. **Documenta endpoints** con ejemplos en OpenAPI.  
6. **Si hay ambigüedades en fórmulas**, implementa versiones razonables y claras en el README con la fuente de la fórmula (comentarios).  
7. **Evitar seguridad por ahora**: no agregar auth; si el diseño requiere user_id, puede ser `NULL`.

---

## Entregables sugeridos para la primera iteración mínima (MVP)

1. `cmd/api` levantando servidor con rutas de catalogos y simulaciones.  
2. Migraciones + `docker-compose` para levantar Postgres.  
3. Implementación de `POST /v1/simulations` y `POST /v1/simulations/{id}/estimate` con cálculo completo que persiste `cost_estimates` y `cost_items`.  
4. `GET /v1/simulations/{id}/impact` implementado.  
5. Tests para estimation y mrv.  
6. README con instrucciones para levantar localmente y ejemplos curl.

---

## Mensaje final para el agente

> Implementa el backend completo descrito arriba con enfoque en DDD y Clean Architecture. Entregar código listo para ejecutar localmente con `docker-compose` y con tests que demuestren la corrección del motor de cálculo y MRV. No implementes autenticación por ahora. Sigue las convenciones de Go y buenas prácticas (context.Context, manejo de errores, logs estructurados).


---

*Fin del prompt.*

