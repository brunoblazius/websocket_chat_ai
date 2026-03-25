# 📡 WebSocket Chat + AI Service

Sistema de chat em tempo real com WebSocket e integração de IA usando OpenAI, construído com **Go** e seguindo **Arquitetura Hexagonal (Clean Architecture)**.

---

## 📑 Índice

* [Visão Geral](#visão-geral)
* [Arquitetura](#arquitetura)
* [Tecnologias](#tecnologias)
* [Estrutura do Projeto](#estrutura-do-projeto)
* [Configuração](#configuração)
* [Comandos Disponíveis](#comandos-disponíveis)
* [Endpoints](#endpoints)
* [Como Usar](#como-usar)
* [Fluxo de Dados](#fluxo-de-dados)
* [Troubleshooting](#troubleshooting)
* [Licença](#licença)
* [Autor](#autor)

---

# 👀 Visão Geral

Este projeto é um servidor WebSocket que oferece duas funcionalidades principais:

1. **Chat em Tempo Real** — Chat multiusuário com streaming bidirecional.
2. **IA Conversacional** — Integração com OpenAI, incluindo *streaming de tokens* em tempo real.

### Características

* Comunicação em tempo real via WebSocket
* Persistência de mensagens no Redis
* Histórico de conversas
* Streaming de respostas da IA
* Arquitetura hexagonal (Clean Architecture)
* Suporte a Docker e Docker Compose
* Logs estruturados com Zerolog

---

# 🏛 Arquitetura

O projeto segue os princípios da **Arquitetura Hexagonal (Ports & Adapters)**.

```
┌─────────────────────────────────────────────┐
│                PRESENTATION                 │
│        (HTTP/WebSocket Handlers)            │
│   /ws       /ws/ai       /history           │
└─────────────────────────────────────────────┘
                   │
                   ▼
┌─────────────────────────────────────────────┐
│                APPLICATION                  │
│          (Services / Use Cases)             │
│      ChatService        AIService           │
└─────────────────────────────────────────────┘
                   │
                   ▼
┌─────────────────────────────────────────────┐
│                    DOMAIN                   │
│          (Models / Entities / Ports)        │
│       Message, Client, Interfaces           │
└─────────────────────────────────────────────┘
                   │
                   ▼
┌─────────────────────────────────────────────┐
│              INFRASTRUCTURE                 │
│       Redis Repository, OpenAI Adapter      │
└─────────────────────────────────────────────┘
```

---

# 🧩 Tecnologias

* **Go 1.23**
* **Gorilla WebSocket**
* **OpenAI Go SDK**
* **Redis**
* **Docker & Docker Compose**
* **Zerolog**
* **Viper**

---

# 🗂 Estrutura do Projeto

```
websocket/
├── cmd/
│   └── service/
│       └── main.go                   # Entry point
├── internal/
│   ├── core/                         # Domínio
│   │   ├── models/                   # Entidades
│   │   │   └── message.go
│   │   ├── ports/                    # Interfaces
│   │   │   ├── ai_client.go
│   │   │   └── memory_repository.go
│   │   └── services/                 # Regras de negócio
│   │       ├── chat_service.go
│       └── ai_service.go
│   ├── adapters/
│   │   ├── api/http/                 # Handlers WebSocket & HTTP
│   │   │   ├── handler.go
│   │   │   ├── ai_handler.go
│   │   │   ├── hub.go
│   │   │   └── client.go
│   │   ├── repository/               # Persistência
│   │   │   ├── memory/
│   │   │   │   ├── memory_repository.go
│   │   │   │   └── redis_memory.go
│   │   └── ai/
│   │       └── openai/
│   │           └── openai_adapter.go
│   └── infrastructure/
│       └── db/
│           ├── redis_client.go
│           └── interface/
│               └── chat_repository.go
├── app/
│   └── module.go                     # Injeção de dependências
├── configs/
│   └── config.yaml
├── docker-compose.yml
├── Dockerfile
├── Makefile
└── .env
```

---

# ⚙️ Configuração

## Pré-requisitos

* Go 1.23+
* Docker & Docker Compose
* Redis (local ou via Docker)

## Variáveis de Ambiente

Crie o arquivo `.env`:

```env
REDIS_HOST=redis
REDIS_PORT=6379

OPENAI_KEY=sk-...

PORT=3000
```

---

# 🛠 Comandos Disponíveis

## Docker

```bash
make build
make up
make down
make restart
make logs
make logs-app
make logs-redis
make rebuild
```

## Desenvolvimento

```bash
make dev
make test
```

## Redis Tools

```bash
make redis-ping
make redis-keys
make redis-memory
make redis-data
make shell-redis
```

## Utilitários

```bash
make ps
make status
make help
```

---

# 🔌 Endpoints

## WebSocket

### `GET /ws` — Chat em tempo real

```javascript
const ws = new WebSocket("ws://localhost:3000/ws");

ws.onopen = () => {
  ws.send(JSON.stringify({
    sender: "João",
    content: "Olá!"
  }));
};

ws.onmessage = (event) => {
  console.log(JSON.parse(event.data));
};
```

### `GET /ws/ai` — IA com streaming

```javascript
const ws = new WebSocket("ws://localhost:3000/ws/ai");

ws.onopen = () => {
  ws.send(JSON.stringify({
    userId: "user123",
    prompt: "Explique arquitetura hexagonal"
  }));
};

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  if (data.type === "token") {
    process.stdout.write(data.content);
  }
};
```

## HTTP

### `GET /history` — Histórico de mensagens

```json
[
  {
    "sender": "João",
    "content": "Olá!",
    "timestamp": "2025-11-16T10:30:00Z"
  }
]
```

---

# 🚀 Como Usar

## 1. Com Docker (Recomendado)

```bash
git clone <repo>
cd websocket
cp .env.example .env
make up
make logs
```

## 2. Desenvolvimento Local

```bash
docker-compose up -d redis
echo "REDIS_HOST=localhost" >> .env
make dev
```

## 3. Testando

```bash
curl http://localhost:3000/history
wscat -c ws://localhost:3000/ws
wscat -c ws://localhost:3000/ws/ai
```

---

# 🔄 Fluxo de Dados

## Chat (`/ws`)

```
Cliente → WebSocket → ChatHandler → ChatService → Redis
                        ↓
                    Hub Broadcast
                        ↓
                Outros clientes
```

## IA (`/ws/ai`)

```
Cliente → WebSocket → AIHandler → AIService → Redis (histórico)
                                   ↓
                                OpenAI
                                   ↓
                       Streaming → Cliente
```

---

# 🐞 Troubleshooting

### Erro: "can't assign requested address"

* Redis pode estar offline → `make redis-ping`
* Confira `REDIS_HOST` no `.env`

### WebSocket não conecta

```bash
lsof -i :3000
make logs-app
```

### IA não responde

```bash
curl https://api.openai.com/v1/models \
  -H "Authorization: Bearer $OPENAI_KEY"
```

---

# 📜 Licença

Este projeto está licenciado sob **MIT License**.

---

# 👤 Autor

Desenvolvido por **Bruno Blazius** com Go e Arquitetura Hexagonal.
