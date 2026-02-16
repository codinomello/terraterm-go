# Nome do binário
BINARY=terraterm

# Diretório principal
CMD=./cmd

# ========================
# Comandos principais
# ========================

run:
	go run $(CMD)/$(BINARY)

build:
	go build -o bin/$(BINARY) $(CMD)/$(BINARY)

clean:
	rm -rf bin

rebuild: clean build

# ========================
# Qualidade
# ========================

fmt:
	go fmt ./...

vet:
	go vet ./...

tidy:
	go mod tidy

# ========================
# Ajuda
# ========================

help:
	@echo "Comandos disponíveis:"
	@echo "  make run      -> roda o jogo"
	@echo "  make build    -> compila binário"
	@echo "  make clean    -> remove binários"
	@echo "  make rebuild  -> limpa e recompila"
	@echo "  make fmt      -> formata código"
	@echo "  make vet      -> verifica problemas"
	@echo "  make tidy     -> organiza dependências"