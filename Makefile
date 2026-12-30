-include .env
export

.PHONY: db db-down db-reset seed psql control sqlc run demo templ test carga

db:
	docker compose up -d --wait

db-down:
	docker compose down

db-reset:
	docker compose down -v
	docker compose up -d --wait

seed:
	docker compose exec -T db psql -U appgastos -d appgastos < db/seed.sql

psql:
	docker compose exec db psql -U appgastos -d appgastos

control:
	docker compose exec -T db psql -U appgastos -d appgastos < db/control.sql

sqlc:
	sqlc generate

run:
	go run ./cmd/app

demo:
	go test -v -count=1 ./internal/demo/

templ:
	go tool templ generate

test:
	go test -count=1 ./internal/web/

carga:
	go run ./cmd/carga
