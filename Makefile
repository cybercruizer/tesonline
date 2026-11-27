.PHONY: run dev test migrate docker-up docker-down clean

run:
	go run cmd/server/main.go

migrate:
	go run cmd/server/main.go --migrate

test:
	go test -v ./...

docker-up:
	docker compose up -d

docker-down:
	docker compose down

clean:
	rm -f tesonline.db server
