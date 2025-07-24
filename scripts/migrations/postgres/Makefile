ENV_FILE=../../../.env

include $(ENV_FILE)

# Автоматически экспортировать переменные из .env
export $(shell sed 's/=.*//' $(ENV_FILE))

DB_URL=postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@$(POSTGRES_HOST):$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable

MIG_DIR=../../../deployments/local/migrations/

# Обозначние команд (чтобы make не принимал их за названия файлов)
.PHONY: migrate-up migrate-down migrate-force

migrate-up:
	migrate -database "$(DB_URL)" -path "$(MIG_DIR)" up

migrate-down:
	migrate -database "$(DB_URL)" -path "$(MIG_DIR)" down

migrate-force:
	ifndef VERSION
		$(error VERSION not set. Usage: make migrate-force VERSION=1)
	endif
		migrate -database "$(DB_URL)" -path "$(MIG_DIR)" force $(VERSION)

migrate-version:
	migrate -database "$(DB_URL)" -path "$(MIG_DIR)" version