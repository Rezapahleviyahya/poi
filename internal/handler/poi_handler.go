package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/user/poi/internal/domain"
	"github.com/user/poi/internal/service"
)

type POIHandler struct {
	service service.POIService
}

func NewPOIHandler(svc service.POIService) *POIHandler {
	return &POIHandler{service: svc}
}

// CreatePOI godoc
// @Summary Create a new Point of Interest
func (h *POIHandler) CreatePOI(c *gin.Context) {
	var req domain.CreatePOIRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	poi, err := h.service.CreatePOI(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "POI created successfully",
		"data":    poi,
	})
}

// GetPOIByID godoc
// @Summary Get POI by ID
func (h *POIHandler) GetPOIByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid UUID format"})
		return
	}

	poi, err := h.service.GetPOIByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if poi == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "POI not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": poi})
}

// ListPOIs godoc
// @Summary List POIs with pagination and category filtering
func (h *POIHandler) ListPOIs(c *gin.Context) {
	category := c.Query("category")
	limitStr := c.DefaultQuery("limit", "20")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 20
	}
	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	pois, err := h.service.ListPOIs(c.Request.Context(), category, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"count":  len(pois),
		"limit":  limit,
		"offset": offset,
		"data":   pois,
	})
}

// FindNearbyPOIs godoc
// @Summary Search POIs near a coordinate within a radius (meters)
func (h *POIHandler) FindNearbyPOIs(c *gin.Context) {
	var query domain.NearbyQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if query.Radius <= 0 {
		query.Radius = 5000 // default 5km
	}
	if query.Limit <= 0 {
		query.Limit = 20
	}

	nearby, err := h.service.FindNearbyPOIs(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"center": gin.H{
			"latitude":  query.Latitude,
			"longitude": query.Longitude,
		},
		"radius_meters": query.Radius,
		"count":         len(nearby),
		"data":          nearby,
	})
}

// FindByBoundingBox godoc
// @Summary Search POIs inside a bounding box (min_lng, min_lat, max_lng, max_lat)
func (h *POIHandler) FindByBoundingBox(c *gin.Context) {
	var query domain.BoundingBoxQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if query.Limit <= 0 {
		query.Limit = 50
	}

	pois, err := h.service.FindByBoundingBox(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"bbox": gin.H{
			"min_lng": query.MinLng,
			"min_lat": query.MinLat,
			"max_lng": query.MaxLng,
			"max_lat": query.MaxLat,
		},
		"count": len(pois),
		"data":  pois,
	})
}

// GetGeoJSON godoc
// @Summary Export POIs as standard GeoJSON FeatureCollection
func (h *POIHandler) GetGeoJSON(c *gin.Context) {
	category := c.Query("category")
	limitStr := c.DefaultQuery("limit", "100")
	limit, _ := strconv.Atoi(limitStr)

	geojson, err := h.service.GetGeoJSON(c.Request.Context(), category, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, geojson)
}

// GetStats godoc
// @Summary Get category counts and stats
func (h *POIHandler) GetStats(c *gin.Context) {
	stats, err := h.service.GetCategoryStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": stats})
}

// UpdatePOI godoc
// @Summary Update POI details
func (h *POIHandler) UpdatePOI(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid UUID format"})
		return
	}

	var req domain.UpdatePOIRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updatedPOI, err := h.service.UpdatePOI(c.Request.Context(), id, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if updatedPOI == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "POI not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "POI updated successfully",
		"data":    updatedPOI,
	})
}

// DeletePOI godoc
// @Summary Delete POI by ID
func (h *POIHandler) DeletePOI(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid UUID format"})
		return
	}

	if err := h.service.DeletePOI(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "POI not found or failed to delete"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "POI deleted successfully"})
}
