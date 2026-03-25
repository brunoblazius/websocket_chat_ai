.PHONY: help build up down stop clean restart logs logs-app logs-mysql logs-redis test dev shell ps

help: ## Mostra esta mensagem de ajuda
	@echo "Comandos disponíveis:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

build: ## Constrói as imagens Docker
	docker-compose build

up: ## Inicia todos os serviços (app, MySQL, Redis)
	docker-compose up -d

down: ## Para e remove todos os containers
	docker-compose down

stop: ## Para todos os containers sem removê-los
	docker-compose stop

clean: down ## Para os containers e remove volumes
	docker-compose down -v
	docker system prune -f

restart: down up ## Reinicia todos os serviços

logs: ## Mostra os logs de todos os serviços
	docker-compose logs -f

logs-app: ## Mostra os logs da aplicação
	docker-compose logs -f app

logs-mysql: ## Mostra os logs do MySQL
	docker-compose logs -f mysql

logs-redis: ## Mostra os logs do Redis
	docker-compose logs -f redis

test: ## Executa os testes
	go test -v ./...

dev: ## Roda em modo desenvolvimento (sem Docker)
	go run ./cmd/service

rebuild: ## Reconstrói e reinicia todos os serviços
	docker-compose down
	docker-compose build --no-cache
	docker-compose up -d

shell: ## Abre um shell no container da aplicação
	docker exec -it websocket-app sh

shell-mysql: ## Abre o MySQL CLI
	docker exec -it websocket-mysql mysql -uroot -proot websocket_db

shell-redis: ## Abre o Redis CLI
	docker exec -it websocket-redis redis-cli

redis-ping: ## Verifica se o Redis está respondendo
	@echo "=== Testando conexão com Redis ==="
	@docker exec websocket-redis redis-cli ping || redis-cli ping

redis-keys: ## Lista todas as chaves armazenadas no Redis
	@echo "=== Chaves no Redis ==="
	@docker exec websocket-redis redis-cli keys '*' || redis-cli keys '*'

redis-memory: ## Mostra informações de memória do Redis
	@echo "=== Memória do Redis ==="
	@docker exec websocket-redis redis-cli info memory || redis-cli info memory

redis-data: ## Mostra todos os dados armazenados no Redis
	@echo "=== Dados no Redis ==="
	@docker exec websocket-redis redis-cli --scan --pattern '*' | while read key; do \
		echo "\n🔑 $$key:"; \
		docker exec websocket-redis redis-cli get "$$key"; \
	done || \
	redis-cli --scan --pattern '*' | while read key; do \
		echo "\n🔑 $$key:"; \
		redis-cli get "$$key"; \
	done

ps: ## Lista todos os containers do projeto
	docker-compose ps

status: ## Mostra o status dos serviços
	@echo "=== Status dos Serviços ==="
	@docker-compose ps
