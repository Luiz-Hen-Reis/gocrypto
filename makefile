.PHONY: default run run-with-docs build test docs clean

# Variáveis
APP_NAME=gocrypto
MAIN_FILE=cmd/server/main.go

# Tarefa padrão
default: run-with-docs

run:
	@go run $(MAIN_FILE)

run-with-docs:
	@echo "📚 Gerando documentação Swagger..."
	@swag init -g $(MAIN_FILE)
	@echo "🚀 Iniciando servidor..."
	@go run $(MAIN_FILE)

build:
	@echo "🔧 Gerando build..."
	@go build -o bin/$(APP_NAME) $(MAIN_FILE)

test:
	@echo "🧪 Executando testes..."
	@go test ./...

docs:
	@echo "📘 Gerando documentação Swagger manualmente..."
	@swag init -g $(MAIN_FILE)

clean:
	@echo "🧹 Limpando build e documentação..."
	@rm -rf bin/$(APP_NAME) ./docs
