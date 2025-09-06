
package handlers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"simulador/internal/application"
)

type CatalogHandler struct {
	App *application.CatalogService
}

func NewCatalogHandler(app *application.CatalogService) *CatalogHandler {
	return &CatalogHandler{App: app}
}

func (h *CatalogHandler) GetMaterials(c *gin.Context) {
	materials, err := h.App.GetMaterials(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, materials)
}

func (h *CatalogHandler) GetTypologies(c *gin.Context) {
	typologies, err := h.App.GetTypologies(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, typologies)
}

func (h *CatalogHandler) GetMaterialByID(c *gin.Context) {
	id := c.Param("id")
	material, err := h.App.GetMaterialByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, material)
}

func (h *CatalogHandler) GetMaterialPrices(c *gin.Context) {
	id := c.Param("id")
	region := c.Query("region")
	prices, err := h.App.ListMaterialPricesByMaterialIDAndRegion(c.Request.Context(), id, region)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, prices)
}

func (h *CatalogHandler) GetServices(c *gin.Context) {
	services, err := h.App.ListServices(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, services)
}
