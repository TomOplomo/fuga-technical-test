# make up            start the API and PostgreSQL in the background
# make up LOGS=1     same, then stream the API logs (Ctrl+C to quit, the API keeps running)
# make down          stop everything and delete containers and volumes (database included)
# make psql          open psql in the database

.PHONY: up down psql

up:
	docker compose up -d --build
ifdef LOGS
	docker compose logs -f api
endif

down:
	docker compose down -v

psql:
	docker compose exec db sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'
