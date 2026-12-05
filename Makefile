.PHONY: up down down-clean logs db-shell redis-cli test-click test-webhook format

# ---------------------------------------------------------
# INFRASTRUCTURE LIFECYCLE
# ---------------------------------------------------------

# Boot the entire infrastructure in the background
up:
	docker-compose up -d --build

# Safely stop containers without deleting your local Postgres data
down:
	docker-compose down

# CRITICAL for dev: Stops containers AND wipes the database/redis volumes for a clean slate
down-clean:
	docker-compose down -v
	@echo "All volumes destroyed. Next 'make up' will re-run initial_schema.sql"

# Tail logs for all services (press Ctrl+C to exit)
logs:
	docker-compose logs -f

# ---------------------------------------------------------
# DATABASE & CACHE ACCESS
# ---------------------------------------------------------

# Access the PostgreSQL database directly
db-shell:
	docker exec -it ratewise-postgres psql -U postgres -d ratewise

# Access the Redis cache to verify Rust is writing odds
redis-cli:
	docker exec -it ratewise-redis redis-cli

# ---------------------------------------------------------
# API SIMULATION (TESTING)
# ---------------------------------------------------------

# Simulate a user clicking an affiliate link (Generates the DeviceHash)
test-click:
	curl -i -X GET "http://localhost:8080/go/sportybet?sub=default_ratewise" \
		-H "User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64)" \
		-H "Accept-Language: en-US,en;q=0.9" \
		-H "X-Device-Fingerprint: test-fingerprint-123"

# Simulate a SportyBet deposit webhook hitting your ledger
test-webhook:
	curl -i -X POST "http://localhost:8080/webhook/sportybet" \
		-H "Authorization: Bearer YOUR_SECURE_S2S_TOKEN" \
		-H "Content-Type: application/json" \
		-d '{"subid": "TRK-TEST-123", "tx_ref": "DEP-999-ABC", "type": "deposit", "net_revenue": 15000}'

# ---------------------------------------------------------
# CODE QUALITY
# ---------------------------------------------------------

# Format both Go and Rust codebases instantly
format:
	@echo "Formatting Go..."
	cd apps/tracking-engine && go fmt ./...
	cd packages/shared-go && go fmt ./...
	@echo "Formatting Rust..."
	cd apps/odds-poller && cargo fmt