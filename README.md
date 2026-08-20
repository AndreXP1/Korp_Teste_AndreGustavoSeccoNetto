# Korp_Teste_AndréGustavoSeccoNetto

Sistema de emissão de notas fiscais com arquitetura de microsserviços:
- **ms-estoque** (Go + Gin): cadastro de produtos e controle de saldo.
- **ms-faturamento** (Go + Gin): criação, listagem e impressão de notas fiscais.
- **frontend** (Angular): interface de produtos e notas.

## Tecnologias
- Go 1.22+ (ou compatível com os `go.mod`)
- Angular 20
- PostgreSQL

## Estrutura
- `backend\ms-estoque`
- `backend\ms-faturamento`
- `app-angular`
- `docs\database-schema.md`
- `docs\database-schema.yaml`

## Banco de dados
Criar as tabelas conforme `docs\database-schema.yaml` (DDL e descrição das entidades).

## Variáveis de ambiente

### ms-estoque
- `DB_URL`  
Exemplo:  
`postgres://usuario:senha@localhost:5432/korp_nf?sslmode=disable`

### ms-faturamento
- `DB_URL`
- `STOCK_SERVICE_URL` (opcional, default: `http://localhost:8081`)

## Como executar

### 1) Subir `ms-estoque`
```powershell
cd backend\ms-estoque
$env:DB_URL="postgres://usuario:senha@localhost:5432/korp_nf?sslmode=disable"
go run main.go
```

### 2) Subir `ms-faturamento`
```powershell
cd backend\ms-faturamento
$env:DB_URL="postgres://usuario:senha@localhost:5432/korp_nf?sslmode=disable"
$env:STOCK_SERVICE_URL="http://localhost:8081"
go run main.go
```

### 3) Subir frontend Angular
```powershell
cd app-angular
npm install
npx ng serve --proxy-config src/proxy.conf.json
```

Frontend: `http://localhost:4200`

## Endpoints principais

### ms-estoque (8081)
- `GET /health`
- `GET /products`
- `POST /products`
- `PATCH /products/:code/decrease`

### ms-faturamento (8082)
- `GET /health`
- `GET /invoices`
- `GET /invoices/:id`
- `POST /invoices`
- `POST /invoices/:id/print`

## Fluxo funcional esperado
1. Cadastrar produto.
2. Criar nota com um ou mais itens.
3. Imprimir nota (`OPEN` -> `CLOSED`).
4. Saldo dos produtos reduzido conforme quantidades da nota.

## Cenário de falha obrigatório
1. Parar `ms-estoque`.
2. Tentar imprimir nota no frontend.
3. API de faturamento retorna erro de indisponibilidade do estoque.
4. Nota permanece `OPEN`.