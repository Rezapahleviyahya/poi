# Go + PostGIS Point of Interest (POI) Backend Service

A high-performance, production-ready Go backend service for managing and querying Points of Interest (POIs) using PostgreSQL and **PostGIS** geospatial extensions.

---

## 🚀 Key Features

- **PostGIS Spatial Indexing**: GiST index on `GEOGRAPHY(Point, 4326)` columns for ultra-fast spatial search execution.
- **Geospatial Distance Queries**: Find nearby locations within a target radius (in meters) using PostGIS `ST_DWithin` & `ST_Distance`.
- **Bounding Box Map Queries**: Viewport-based spatial filtering using `ST_MakeEnvelope` and `ST_Intersects`.
- **GeoJSON Output Support**: Direct conversion of PostGIS points into RFC 7946 compliant GeoJSON Feature Collections using `ST_AsGeoJSON`.
- **Standard RESTful CRUD**: Full Create, Read, Update, Delete operations for POIs with arbitrary JSONB metadata support.
- **Category Spatial Analytics**: Grouping and statistics by POI category.
- **Production Architecture**: Built using Go 1.22+, `pgx/v5` connection pool, `gin-gonic/gin` router, and standard environment configuration.

---

## 📁 Project Architecture

```
poi/
├── main.go                         # Application entry point & server lifecycle
├── db/
│   └── migrations/
│       ├── 000001_init_schema.up.sql   # PostGIS extension & table creation
│       └── 000001_init_schema.down.sql # Rollback script
├── internal/
│   ├── config/
│   │   └── config.go              # Environment configuration loader
│   ├── database/
│   │   └── postgres.go            # Pgxpool connection & PostGIS verification
│   ├── domain/
│   │   └── poi.go                 # Domain models & GeoJSON structs
│   ├── handler/
│   │   └── poi_handler.go         # REST API HTTP handlers
│   ├── repository/
│   │   └── poi_repository.go      # PostGIS SQL queries (ST_DWithin, ST_MakePoint, ST_AsGeoJSON)
│   ├── router/
│   │   └── router.go              # Gin engine & route definitions
│   └── service/
│       └── poi_service.go         # Core business logic layer
├── docker-compose.yml              # PostGIS 15 container containerization
├── Makefile                        # Dev workflows
├── requests.http                   # HTTP test collection
└── README.md
```

---

## 🛠️ Quick Start

### 1. Start PostgreSQL + PostGIS via Docker

```bash
docker compose up -d
```

This starts a PostgreSQL instance with the PostGIS extension pre-installed on port `5432`.

### 2. Run the Application

```bash
go run main.go
```
*The service automatically runs database migrations and verifies PostGIS on startup.*

### 3. Seed Sample POI Data

In a separate terminal, seed sample Points of Interest around Monas, Jakarta:

```bash
make seed
```

---

## 📡 API Reference & Example Requests

### 1. Health Check & PostGIS Connection
```bash
curl -X GET http://localhost:8080/health
```

---

### 2. Create a Point of Interest (POI)
```bash
curl -X POST http://localhost:8080/api/v1/pois \
  -H "Content-Type: application/json" \
  -d '{
    "name": "National Monument (Monas)",
    "category": "Tourism",
    "description": "Iconic 132m tower in Central Jakarta",
    "latitude": -6.175392,
    "longitude": 106.827153,
    "address": "Gambir, Central Jakarta",
    "metadata": {
      "rating": 4.8,
      "opening_hours": "08:00 - 16:00"
    }
  }'
```

---

### 3. Find Nearby POIs (Radial PostGIS Distance Search)
Find POIs within **2000 meters (2 km)** of a latitude/longitude coordinate, sorted by distance:

```bash
curl -X GET "http://localhost:8080/api/v1/pois/nearby?lat=-6.175392&lng=106.827153&radius=2000"
```

**PostGIS Query Behind the Scenes:**
```sql
SELECT id, name, category, 
       ST_Distance(location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography) AS distance_meters
FROM pois
WHERE ST_DWithin(location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography, $3)
ORDER BY distance_meters ASC;
```

---

### 4. Search POIs in Bounding Box (Map Window Bounds)
Fetch all POIs enclosed inside map viewport coordinates `(min_lng, min_lat, max_lng, max_lat)`:

```bash
curl -X GET "http://localhost:8080/api/v1/pois/bbox?min_lng=106.810000&min_lat=-6.185000&max_lng=106.840000&max_lat=-6.165000"
```

**PostGIS Query Behind the Scenes:**
```sql
SELECT id, name, category
FROM pois
WHERE ST_Intersects(location::geometry, ST_MakeEnvelope($1, $2, $3, $4, 4326));
```

---

### 5. Export POIs as Standard GeoJSON
Returns standard RFC 7946 `FeatureCollection` for direct rendering on web maps (Leaflet, Mapbox, OpenLayers):

```bash
curl -X GET "http://localhost:8080/api/v1/pois/geojson"
```

---

### 6. List POIs (Paginated & Filtered)
```bash
curl -X GET "http://localhost:8080/api/v1/pois?category=Tourism&limit=10&offset=0"
```

---

### 7. Get POI Details by ID
```bash
curl -X GET "http://localhost:8080/api/v1/pois/{POI_UUID}"
```

---

### 8. Update POI
```bash
curl -X PUT "http://localhost:8080/api/v1/pois/{POI_UUID}" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Monas Jakarta (Updated)",
    "description": "Updated description with new opening times"
  }'
```

---

### 9. Delete POI
```bash
curl -X DELETE "http://localhost:8080/api/v1/pois/{POI_UUID}"
```

---

### 10. Category Breakdown Statistics
```bash
curl -X GET "http://localhost:8080/api/v1/pois/stats"
```

---

## 🗄️ Database Schema & PostGIS Index

```sql
CREATE EXTENSION IF NOT EXISTS postgis;

CREATE TABLE pois (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    category VARCHAR(100) NOT NULL,
    description TEXT,
    location GEOGRAPHY(Point, 4326) NOT NULL,
    address TEXT,
    metadata JSONB DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- GiST Spatial Index for high performance geospatial operations
CREATE INDEX idx_pois_location ON pois USING GIST (location);
```
