.PHONY: db db-down backend frontend

db:
	docker compose up -d --wait
	docker compose exec -T sql-runner psql -X -v ON_ERROR_STOP=1 -U practice_admin -d sql_practice < backend/sql-runner/write-permissions.sql

db-down:
	docker compose down

backend:
	cd backend && go run ./cmd/server

frontend:
	cd frontend && npm run dev
