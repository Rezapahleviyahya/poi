package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/user/poi/internal/domain"
)

type POIRepository struct {
	db *pgxpool.Pool
}

func NewPOIRepository(db *pgxpool.Pool) *POIRepository {
	return &POIRepository{db: db}
}

// Create inserts a new POI into PostGIS with ST_SetSRID(ST_MakePoint(lng, lat), 4326)
func (r *POIRepository) Create(ctx context.Context, req domain.CreatePOIRequest) (*domain.POI, error) {
	metadataJSON, err := json.Marshal(req.Metadata)
	if err != nil {
		metadataJSON = []byte("{}")
	}

	query := `
		INSERT INTO pois (name, category, description, location, address, metadata)
		VALUES (
			$1, $2, $3,
			ST_SetSRID(ST_MakePoint($4, $5), 4326)::geography,
			$6, $7
		)
		RETURNING 
			id, name, category, description, 
			ST_AsGeoJSON(location)::text,
			ST_Y(location::geometry) AS latitude,
			ST_X(location::geometry) AS longitude,
			address, metadata, created_at, updated_at
	`

	var poi domain.POI
	var geojsonStr string
	var metadataRaw []byte

	err = r.db.QueryRow(ctx, query,
		req.Name, req.Category, req.Description,
		req.Longitude, req.Latitude, // Note: PostGIS ST_MakePoint takes (X/Lng, Y/Lat)
		req.Address, metadataJSON,
	).Scan(
		&poi.ID, &poi.Name, &poi.Category, &poi.Description,
		&geojsonStr, &poi.Latitude, &poi.Longitude,
		&poi.Address, &metadataRaw, &poi.CreatedAt, &poi.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to insert poi: %w", err)
	}

	poi.Location, _ = domain.ParseGeoJSONPoint(geojsonStr)
	_ = json.Unmarshal(metadataRaw, &poi.Metadata)

	return &poi, nil
}

// GetByID fetches a single POI by UUID
func (r *POIRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.POI, error) {
	query := `
		SELECT 
			id, name, category, description, 
			ST_AsGeoJSON(location)::text,
			ST_Y(location::geometry) AS latitude,
			ST_X(location::geometry) AS longitude,
			address, metadata, created_at, updated_at
		FROM pois
		WHERE id = $1
	`

	var poi domain.POI
	var geojsonStr string
	var metadataRaw []byte

	err := r.db.QueryRow(ctx, query, id).Scan(
		&poi.ID, &poi.Name, &poi.Category, &poi.Description,
		&geojsonStr, &poi.Latitude, &poi.Longitude,
		&poi.Address, &metadataRaw, &poi.CreatedAt, &poi.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to query poi by id: %w", err)
	}

	poi.Location, _ = domain.ParseGeoJSONPoint(geojsonStr)
	_ = json.Unmarshal(metadataRaw, &poi.Metadata)

	return &poi, nil
}

// List fetches paginated POIs with optional category filter
func (r *POIRepository) List(ctx context.Context, category string, limit, offset int) ([]domain.POI, error) {
	query := `
		SELECT 
			id, name, category, description, 
			ST_AsGeoJSON(location)::text,
			ST_Y(location::geometry) AS latitude,
			ST_X(location::geometry) AS longitude,
			address, metadata, created_at, updated_at
		FROM pois
		WHERE ($1 = '' OR category = $1)
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(ctx, query, category, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list pois: %w", err)
	}
	defer rows.Close()

	pois := make([]domain.POI, 0)
	for rows.Next() {
		var poi domain.POI
		var geojsonStr string
		var metadataRaw []byte

		if err := rows.Scan(
			&poi.ID, &poi.Name, &poi.Category, &poi.Description,
			&geojsonStr, &poi.Latitude, &poi.Longitude,
			&poi.Address, &metadataRaw, &poi.CreatedAt, &poi.UpdatedAt,
		); err != nil {
			return nil, err
		}

		poi.Location, _ = domain.ParseGeoJSONPoint(geojsonStr)
		_ = json.Unmarshal(metadataRaw, &poi.Metadata)
		pois = append(pois, poi)
	}

	return pois, nil
}

// FindNearby performs radial distance search using PostGIS ST_DWithin and ST_Distance
func (r *POIRepository) FindNearby(ctx context.Context, q domain.NearbyQuery) ([]domain.NearbyPOI, error) {
	query := `
		SELECT 
			id, name, category, description, 
			ST_AsGeoJSON(location)::text,
			ST_Y(location::geometry) AS latitude,
			ST_X(location::geometry) AS longitude,
			address, metadata, created_at, updated_at,
			ST_Distance(
				location, 
				ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography
			) AS distance_meters
		FROM pois
		WHERE ST_DWithin(
			location, 
			ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography, 
			$3
		)
		AND ($4 = '' OR category = $4)
		ORDER BY distance_meters ASC
		LIMIT $5
	`

	rows, err := r.db.Query(ctx, query, q.Longitude, q.Latitude, q.Radius, q.Category, q.Limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query nearby pois: %w", err)
	}
	defer rows.Close()

	nearbyPOIs := make([]domain.NearbyPOI, 0)
	for rows.Next() {
		var poi domain.NearbyPOI
		var geojsonStr string
		var metadataRaw []byte

		if err := rows.Scan(
			&poi.ID, &poi.Name, &poi.Category, &poi.Description,
			&geojsonStr, &poi.Latitude, &poi.Longitude,
			&poi.Address, &metadataRaw, &poi.CreatedAt, &poi.UpdatedAt,
			&poi.DistanceMeters,
		); err != nil {
			return nil, err
		}

		poi.Location, _ = domain.ParseGeoJSONPoint(geojsonStr)
		_ = json.Unmarshal(metadataRaw, &poi.Metadata)
		nearbyPOIs = append(nearbyPOIs, poi)
	}

	return nearbyPOIs, nil
}

// FindByBoundingBox finds POIs within a rectangular geospatial window (e.g. map view)
func (r *POIRepository) FindByBoundingBox(ctx context.Context, q domain.BoundingBoxQuery) ([]domain.POI, error) {
	query := `
		SELECT 
			id, name, category, description, 
			ST_AsGeoJSON(location)::text,
			ST_Y(location::geometry) AS latitude,
			ST_X(location::geometry) AS longitude,
			address, metadata, created_at, updated_at
		FROM pois
		WHERE ST_Intersects(
			location::geometry,
			ST_MakeEnvelope($1, $2, $3, $4, 4326)
		)
		ORDER BY created_at DESC
		LIMIT $5
	`

	rows, err := r.db.Query(ctx, query, q.MinLng, q.MinLat, q.MaxLng, q.MaxLat, q.Limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query pois by bounding box: %w", err)
	}
	defer rows.Close()

	pois := make([]domain.POI, 0)
	for rows.Next() {
		var poi domain.POI
		var geojsonStr string
		var metadataRaw []byte

		if err := rows.Scan(
			&poi.ID, &poi.Name, &poi.Category, &poi.Description,
			&geojsonStr, &poi.Latitude, &poi.Longitude,
			&poi.Address, &metadataRaw, &poi.CreatedAt, &poi.UpdatedAt,
		); err != nil {
			return nil, err
		}

		poi.Location, _ = domain.ParseGeoJSONPoint(geojsonStr)
		_ = json.Unmarshal(metadataRaw, &poi.Metadata)
		pois = append(pois, poi)
	}

	return pois, nil
}

// GetCategoryStats counts POIs grouped by category
func (r *POIRepository) GetCategoryStats(ctx context.Context) ([]domain.CategoryStat, error) {
	query := `
		SELECT category, COUNT(*) as count
		FROM pois
		GROUP BY category
		ORDER BY count DESC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get category stats: %w", err)
	}
	defer rows.Close()

	stats := make([]domain.CategoryStat, 0)
	for rows.Next() {
		var stat domain.CategoryStat
		if err := rows.Scan(&stat.Category, &stat.Count); err != nil {
			return nil, err
		}
		stats = append(stats, stat)
	}

	return stats, nil
}

// Update modifies an existing POI
func (r *POIRepository) Update(ctx context.Context, id uuid.UUID, req domain.UpdatePOIRequest) (*domain.POI, error) {
	current, err := r.GetByID(ctx, id)
	if err != nil || current == nil {
		return nil, err
	}

	name := current.Name
	if req.Name != nil {
		name = *req.Name
	}
	category := current.Category
	if req.Category != nil {
		category = *req.Category
	}
	description := current.Description
	if req.Description != nil {
		description = *req.Description
	}
	address := current.Address
	if req.Address != nil {
		address = *req.Address
	}
	lat := current.Latitude
	if req.Latitude != nil {
		lat = *req.Latitude
	}
	lng := current.Longitude
	if req.Longitude != nil {
		lng = *req.Longitude
	}
	metadata := current.Metadata
	if req.Metadata != nil {
		metadata = req.Metadata
	}

	metadataJSON, _ := json.Marshal(metadata)

	query := `
		UPDATE pois
		SET name = $1,
		    category = $2,
		    description = $3,
		    location = ST_SetSRID(ST_MakePoint($4, $5), 4326)::geography,
		    address = $6,
		    metadata = $7,
		    updated_at = NOW()
		WHERE id = $8
		RETURNING 
			id, name, category, description, 
			ST_AsGeoJSON(location)::text,
			ST_Y(location::geometry) AS latitude,
			ST_X(location::geometry) AS longitude,
			address, metadata, created_at, updated_at
	`

	var poi domain.POI
	var geojsonStr string
	var metadataRaw []byte

	err = r.db.QueryRow(ctx, query,
		name, category, description,
		lng, lat,
		address, metadataJSON, id,
	).Scan(
		&poi.ID, &poi.Name, &poi.Category, &poi.Description,
		&geojsonStr, &poi.Latitude, &poi.Longitude,
		&poi.Address, &metadataRaw, &poi.CreatedAt, &poi.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to update poi: %w", err)
	}

	poi.Location, _ = domain.ParseGeoJSONPoint(geojsonStr)
	_ = json.Unmarshal(metadataRaw, &poi.Metadata)

	return &poi, nil
}

// Delete removes a POI by ID
func (r *POIRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM pois WHERE id = $1`
	res, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete poi: %w", err)
	}

	if res.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
