package router

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/user/poi/internal/handler"
)

func SetupRouter(pool *pgxpool.Pool, poiHandler *handler.POIHandler) *gin.Engine {
	r := gin.Default()

	// Global Middlewares
	r.Use(gin.Recovery())

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		err := pool.Ping(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "unhealthy",
				"db":     err.Error(),
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"database":  "connected",
			"timestamp": time.Now().UTC(),
		})
	})

	// API v1 Router Group
	v1 := r.Group("/api/v1")
	{
		pois := v1.Group("/pois")
		{
			// CRUD Endpoints
			pois.POST("", poiHandler.CreatePOI)
			pois.GET("", poiHandler.ListPOIs)
			pois.GET("/:id", poiHandler.GetPOIByID)
			pois.PUT("/:id", poiHandler.UpdatePOI)
			pois.DELETE("/:id", poiHandler.DeletePOI)

			// PostGIS Spatial Search Endpoints
			pois.GET("/nearby", poiHandler.FindNearbyPOIs)  // Radial search (lat, lng, radius in meters)
			pois.GET("/bbox", poiHandler.FindByBoundingBox) // Bounding Box search (min_lng, min_lat, max_lng, max_lat)
			pois.GET("/geojson", poiHandler.GetGeoJSON)     // GeoJSON FeatureCollection format
			pois.GET("/stats", poiHandler.GetStats)         // Category breakdown statistics
		}
	}

	return r
}
