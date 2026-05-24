run-local:
	docker compose up db cache -d
	sleep 3 && go run ./cmd/api/main.go

run-compose:
	docker compose up --build -d

down:
	docker compose down

down-volumes:
	docker compose down -v

enter-db:
	docker compose exec db psql -U postgres -d ws-caching

enter-cache:
	docker compose exec cache redis-cli