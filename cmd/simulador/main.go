package main

import (
	"log"
       "database/sql"
	// "os"
	// "database/sql"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"

	"simulador/internal/config"
	"simulador/internal/infrastructure/postgres"
	"simulador/internal/infrastructure/postgres/db"
	"simulador/internal/interfaces/http/handlers"
	"simulador/internal/application"
	"simulador/internal/repository"
)

func main() {

       viper.AutomaticEnv()
       var err error
              _, err = config.Load()
       if err != nil {
              log.Fatalf("error loading config: %v", err)
       }

       var sqldb *sql.DB
              sqldb, err = postgres.NewSQLDB()
       if err != nil {
              log.Fatalf("error conectando a PostgreSQL: %v", err)
       }
       defer sqldb.Close()

       var queries *db.Queries
              queries = db.New(sqldb)

       // Handlers principales
       var projectHandler *handlers.ProjectHandler
              projectHandler = handlers.NewProjectHandler(queries)
       var simulationRepo *repository.SimulationPostgresRepository
              simulationRepo = repository.NewSimulationPostgresRepository(queries)
       var simulationService *application.SimulationService
              simulationService = application.NewSimulationService(simulationRepo)
       var simulationHandler *handlers.SimulationHandler
              simulationHandler = handlers.NewSimulationHandler(simulationService, nil)
       var simulationGetHandler *handlers.SimulationGetHandler
              simulationGetHandler = handlers.NewSimulationGetHandler(simulationService, nil)
       var estimateRepo *repository.EstimatePostgresRepository
              estimateRepo = repository.NewEstimatePostgresRepository(queries)
       var estimateService *application.EstimateService
              estimateService = application.NewEstimateService(estimateRepo)
       var estimateHandler *handlers.EstimateHandler
              estimateHandler = handlers.NewEstimateHandler(estimateService)

       var r *gin.Engine
              r = gin.Default()

       // --- Reports ---
       reportRepo := repository.NewReportPostgresRepository(queries)
       reportService := application.NewReportService(reportRepo)
       reportHandler := handlers.NewReportHandler(reportService)
       r.POST("/v1/reports", reportHandler.CreateReport)
       r.GET("/v1/reports/:id", reportHandler.GetReportByID)
       viper.AutomaticEnv()
              _, err = config.Load()
       if err != nil {
	       log.Fatalf("error loading config: %v", err)
       }

              sqldb, err = postgres.NewSQLDB()
       if err != nil {
	       log.Fatalf("error conectando a PostgreSQL: %v", err)
       }
       defer sqldb.Close()

              queries = db.New(sqldb)

       // ...existing code...

       // --- Rules ---
       ruleRepo := repository.NewRuleMemoryRepository()
       ruleService := application.NewRuleService(ruleRepo)
       ruleHandler := handlers.NewRuleHandler(ruleService)
       r.GET("/v1/rules", ruleHandler.GetRules)
       r.POST("/v1/rules", ruleHandler.CreateRule)

       // Registro de rutas principales
       r.POST("/v1/projects", projectHandler.CreateProject)
       r.GET("/v1/projects/:id", projectHandler.GetProject)
       // ...existing code...



       sim := r.Group("/v1/simulations")
       // Endpoints de simulaciones
       sim.POST("", simulationHandler.CreateSimulation)
       sim.POST(":id/estimate", estimateHandler.CreateEstimate)
       sim.PUT(":id", simulationHandler.UpdateSimulation)
       sim.GET(":id", simulationGetHandler.GetSimulation)

       // ...existing code...

       // --- Impact ---
       impactRepo := repository.NewImpactPostgresRepository(queries)
       impactService := application.NewImpactService(impactRepo)
       impactHandler := handlers.NewImpactHandler(impactService)
       r.GET("/v1/simulations/:id/impact", impactHandler.GetImpact)



       // --- Catalog ---
       catalogRepo := repository.NewCatalogPostgresRepository(queries)
       catalogService := application.NewCatalogService(catalogRepo)
       catalogHandler := handlers.NewCatalogHandler(catalogService)
       r.GET("/v1/catalog/materials", catalogHandler.GetMaterials)
       r.GET("/v1/catalog/materials/:id", catalogHandler.GetMaterialByID)
       r.GET("/v1/catalog/materials/:id/prices", catalogHandler.GetMaterialPrices)
       r.GET("/v1/catalog/services", catalogHandler.GetServices)
       r.GET("/v1/catalog/typologies", catalogHandler.GetTypologies)



       // --- Scenarios ---
       scenarioRepo := repository.NewScenarioRepository(queries)
       scenarioService := application.NewScenarioService(scenarioRepo)
       scenarioHandler := handlers.NewScenarioHandler(scenarioService)
       r.POST("/v1/simulations/:id/scenarios", scenarioHandler.CreateScenario)
       r.GET("/v1/simulations/:id/scenarios", scenarioHandler.ListScenarios)
       r.POST("/v1/scenarios/:id/recompute", scenarioHandler.RecomputeScenario)

       log.Printf("Servidor iniciado en :%s", viper.GetString("PORT"))
       r.Run(":" + viper.GetString("PORT"))
}
