# Simulador de Obra — Backend (Go + PostgreSQL)

## Descripción
Backend RESTful para simulación de costos, escenarios y análisis de impacto ambiental en proyectos de construcción. Arquitectura Clean Architecture + DDD. Base de datos PostgreSQL. API JSON lista para consumo por frontend.

## Stack y dependencias
- Go 1.22+
- Gin (HTTP): github.com/gin-gonic/gin
- PostgreSQL 15+
- pgx + sqlc (queries type-safe)
- Migraciones: golang-migrate
- Configuración: viper
- Logging: zap
- Validación: go-playground/validator
- Docker Compose para desarrollo local

## Estructura del proyecto
```
/cmd/api/main.go
/internal/config
/internal/interfaces/http/handlers
/internal/infrastructure/postgres/db (sqlc)
/internal/application (servicios/casos de uso)
/internal/domain (entidades/repositorios)
/internal/repository (implementaciones sqlc)
/migrations
/db/sql (queries sqlc)
/deploy/docker-compose.yaml
/Dockerfile
```

## Endpoints principales

### Proyectos y simulaciones
- `POST   /v1/projects` — Crear proyecto
- `GET    /v1/projects/:id` — Obtener proyecto
- `POST   /v1/simulations` — Crear simulación
- `PUT    /v1/simulations/:id` — Actualizar simulación
- `GET    /v1/simulations/:id` — Ver simulación y última estimación

### Estimaciones y cálculo
- `POST   /v1/simulations/:id/estimate` — Calcular y guardar estimación
- `GET    /v1/simulations/:id/estimate` — Obtener estimación actual

### Impacto ambiental
- `GET    /v1/simulations/:id/impact` — CO2e total, CO2e evitado, RCD potencial

### Catálogos
- `GET    /v1/catalog/typologies`
- `GET    /v1/catalog/materials`
- `GET    /v1/catalog/materials/:id`
- `GET    /v1/catalog/materials/:id/prices?region=`
- `GET    /v1/catalog/services`

### Reglas
- `GET    /v1/rules`
- `POST   /v1/rules`

### Escenarios
- `POST   /v1/simulations/:id/scenarios` — Crear escenario
- `GET    /v1/simulations/:id/scenarios` — Listar escenarios
- `POST   /v1/scenarios/:id/recompute` — Recomputa escenario (enviar `{}` como body)

### Reportes
- `POST   /v1/reports` — Solicitar reporte (PDF/Excel)
- `GET    /v1/reports/:id` — Consultar estado/descarga

## Ejemplos de uso (curl)

Crear proyecto:
```sh
curl -X POST http://localhost:8080/v1/projects -H 'Content-Type: application/json' -d '{"name":"Mi Proyecto","currency":"COP"}'
```

Crear simulación:
```sh
curl -X POST http://localhost:8080/v1/simulations -H 'Content-Type: application/json' -d '{"project_id":"<uuid>","type":"residencial","area_m2":100,"floors":2,"finish_grade":"medio","params":{}}'
```

Calcular estimación:
```sh
curl -X POST http://localhost:8080/v1/simulations/<sim_id>/estimate
```

Obtener impacto ambiental:
```sh
curl http://localhost:8080/v1/simulations/<sim_id>/impact
```

Crear escenario:
```sh
curl -X POST http://localhost:8080/v1/simulations/<sim_id>/scenarios -H 'Content-Type: application/json' -d '{"name":"optimista","params":{}}'
```

Recomputar escenario:
```sh
curl -X POST http://localhost:8080/v1/scenarios/<escenario_id>/recompute -H 'Content-Type: application/json' -d '{}'
```

Solicitar reporte:
```sh
curl -X POST http://localhost:8080/v1/reports -H 'Content-Type: application/json' -d '{"simulation_id":"<sim_id>","kind":"pdf","status":"pending"}'
```

## Levantar localmente

1. Clona el repo y entra al directorio.
2. Ejecuta:
```sh
docker compose up --build
```
3. La API estará en http://localhost:8080

## Notas
- Para recompute de escenarios, siempre enviar un body JSON (aunque sea `{}`) para evitar error EOF.
- El backend no implementa autenticación.
- Las migraciones y seeds se aplican automáticamente al levantar el contenedor.
- Para desarrollo local, puedes usar tu propio PostgreSQL y configurar las variables de entorno.

## Licencia
MIT
