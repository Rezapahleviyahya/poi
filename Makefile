.PHONY: help docker-up docker-down run seed clean

help:
	@echo "Available commands:"
	@echo "  make docker-up   - Start PostgreSQL with PostGIS in Docker"
	@echo "  make docker-down - Stop Docker containers"
	@echo "  make run         - Run the Go API backend"
	@echo "  make seed        - Seed sample POI location data into PostGIS"

docker-up:
	docker compose up -d

docker-down:
	docker compose down

run:
	go run main.go

seed:
	@echo "Seeding sample POIs (Monas Jakarta & surrounding places)..."
	@curl -X POST http://localhost:8080/api/v1/pois \
		-H "Content-Type: application/json" \
		-d '{"name":"National Monument (Monas)","category":"Tourism","description":"Iconic monument in Central Jakarta","latitude":-6.175392,"longitude":106.827153,"address":"Jakarta Pusat","metadata":{"rating":4.8}}'
	@echo ""
	@curl -X POST http://localhost:8080/api/v1/pois \
		-H "Content-Type: application/json" \
		-d '{"name":"National Museum of Indonesia","category":"Museum","description":"Museum of archaeology, history, and ethnology","latitude":-6.176402,"longitude":106.821568,"address":"Jl. Medan Merdeka Barat No.12","metadata":{"rating":4.7}}'
	@echo ""
	@curl -X POST http://localhost:8080/api/v1/pois \
		-H "Content-Type: application/json" \
		-d '{"name":"Istiqlal Mosque","category":"Religious","description":"Largest mosque in Southeast Asia","latitude":-6.170200,"longitude":106.831500,"address":"Central Jakarta","metadata":{"capacity":120000}}'
	@echo ""
	@curl -X POST http://localhost:8080/api/v1/pois \
		-H "Content-Type: application/json" \
		-d '{"name":"Gambir Railway Station","category":"Transport","description":"Major train station in Central Jakarta","latitude":-6.176700,"longitude":106.830600,"address":"Gambir","metadata":{"platforms":4}}'
	@echo ""
