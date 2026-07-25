package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// GeoJSON Point representation
type Point struct {
	Type        string    `json:"type" example:"Point"`
	Coordinates []float64 `json:"coordinates" example:"[106.827153, -6.175392]"` // [Longitude, Latitude]
}

// Main POI Entity
type POI struct {
	ID          uuid.UUID              `json:"id"`
	Name        string                 `json:"name"`
	Category    string                 `json:"category"`
	Description string                 `json:"description,omitempty"`
	Location    Point                  `json:"location"`
	Latitude    float64                `json:"latitude"`
	Longitude   float64                `json:"longitude"`
	Address     string                 `json:"address,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// POI with distance information (for spatial queries)
type NearbyPOI struct {
	POI
	DistanceMeters float64 `json:"distance_meters"`
}

// Create Request Payload
type CreatePOIRequest struct {
	Name        string                 `json:"name" binding:"required"`
	Category    string                 `json:"category" binding:"required"`
	Description string                 `json:"description"`
	Latitude    float64                `json:"latitude" binding:"required,gte=-90,lte=90"`
	Longitude   float64                `json:"longitude" binding:"required,gte=-180,lte=180"`
	Address     string                 `json:"address"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// Update Request Payload
type UpdatePOIRequest struct {
	Name        *string                `json:"name"`
	Category    *string                `json:"category"`
	Description *string                `json:"description"`
	Latitude    *float64               `json:"latitude" binding:"omitempty,gte=-90,lte=90"`
	Longitude   *float64               `json:"longitude" binding:"omitempty,gte=-180,lte=180"`
	Address     *string                `json:"address"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// Nearby Search Request Parameters
type NearbyQuery struct {
	Latitude  float64 `form:"lat" binding:"required,gte=-90,lte=90"`
	Longitude float64 `form:"lng" binding:"required,gte=-180,lte=180"`
	Radius    float64 `form:"radius,default=5000"` // in meters (default 5km)
	Category  string  `form:"category"`
	Limit     int     `form:"limit,default=20"`
}

// Bounding Box Request Parameters
type BoundingBoxQuery struct {
	MinLng float64 `form:"min_lng" binding:"required,gte=-180,lte=180"`
	MinLat float64 `form:"min_lat" binding:"required,gte=-90,lte=90"`
	MaxLng float64 `form:"max_lng" binding:"required,gte=-180,lte=180"`
	MaxLat float64 `form:"max_lat" binding:"required,gte=-90,lte=90"`
	Limit  int     `form:"limit,default=50"`
}

// Category Statistics
type CategoryStat struct {
	Category string `json:"category"`
	Count    int64  `json:"count"`
}

// GeoJSON FeatureCollection response format (standard GIS format)
type GeoJSONFeature struct {
	Type       string                 `json:"type"` // "Feature"
	Geometry   Point                  `json:"geometry"`
	Properties map[string]interface{} `json:"properties"`
}

type GeoJSONFeatureCollection struct {
	Type     string           `json:"type"` // "FeatureCollection"
	Features []GeoJSONFeature `json:"features"`
}

// Helper to convert raw JSON string from PostGIS ST_AsGeoJSON into Point struct
func ParseGeoJSONPoint(geojsonStr string) (Point, error) {
	var pt Point
	err := json.Unmarshal([]byte(geojsonStr), &pt)
	return pt, err
}
