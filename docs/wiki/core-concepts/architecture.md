# Architecture

How Converso Whatsapp Api GO is organized inside - explained simply.

## 📋 Index

- [Overview](#overview)
- [3-Layer Architecture](#3-layer-architecture)
- [Main Components](#main-components)
- [How a Request Works](#how-a-requisition-works)
- [Folder Organization](#folder-organization)
- [Technologies Used](#technologies-used)

---

## Overview

Converso Whatsapp Api GO is organized into **3 separate layers**. Think of it like a diner:

1. **Handler** - Receives your order
2. **Kitchen** (Service) - Prepares the order
3. **Stock** (Repository) - Search for ingredients

Each part has a specific function and does not do the work of the others.

### Why Separate?

**Advantages**:
- **Organization**: Everything in its place
- **Maintenance**: Easy to find and fix problems
- **Tests**: You can test each part separately
- **Scalability**: Easy to grow and add features

---

## 3-Tier Architecture

### Layer 1: Handler

**What it does**: Receives HTTP requests and responds to the client.

**Responsibilities**:
- Receive customer data (JSON, forms)
- Validate that the data is correct
- Call the Service to do the work
- Return the response (success or error)

**Analogy**: Like a restaurant attendant
- Receive your order
- Write everything down carefully
- Go to the kitchen
- Bring your food when it's ready

**Real world example**:
```
Cliente: "Quero enviar uma mensagem para o número 11999999999"
Handler: "Ok, deixa eu passar isso para o Service..."
Service: "Mensagem enviada!"
Handler: "Pronto, sua mensagem foi enviada!"
```
### Layer 2: Service (Kitchen)

**What it does**: Implements business logic - where the "magic" happens.

**Responsibilities**:
- Apply business rules
- Coordinate between different parts of the system
- Validate complex data
- Manage transactions
- Decide what to do

**Analogy**: Like the restaurant kitchen
- Receive the order from the attendant
- Prepare food following the recipe
- Coordinates between stove, oven, refrigerator
- Deliver the finished dish

**Real world example**:
```
Service recebe: "Enviar mensagem para 11999999999"

Service faz:
1. Busca a instância do WhatsApp
2. Verifica se está conectada
3. Formata o número corretamente
4. Monta a mensagem
5. Envia via WhatsApp
6. Salva no banco de dados
7. Avisa o webhook (se tiver)
8. Retorna "Sucesso!"
```
### Layer 3: Repository (Stock)

**What it does**: Manages database data.

**Responsibilities**:
- Save data to the bank
- Search bank data
- Update existing data
- Delete date

**Analogy**: Like restaurant inventory
- Save the ingredients
- Delivery when the kitchen orders
- Receive new ingredients
- Organize everything

**Real world example**:
```
Service: "Preciso das informações da instância 'vendas'"
Repository: "Deixa eu buscar no banco... Aqui está!"

Service: "Salva essa mensagem no banco"
Repository: "Ok, salvei!"
```
---

## Main Components

### 1. Whatsmeow Service

**What it is**: The component that connects to WhatsApp.

**Analogy**: It's the system's "telephone". Each instance has its own "phone" to talk to WhatsApp.

**Functions**:
- Connect to WhatsApp
- Keep the connection active
- Send messages
- Receive messages
- Manage sessions

### 2. Event Producer

**What it is**: Component that notifies other systems when something happens.

**Analogy**: Like a postman who delivers notifications.

**Notification types**:
- **Webhook**: Sends to your own URL
- **RabbitMQ**: Sends to message queue
- **WebSocket**: Sends in real time
- **NATS**: Sends to event system

**Examples of events**:
- "New message received!"
- "QR Code generated!"
- "Client disconnected!"

### 3. Storage Service

**What it is**: Component that stores files (photos, videos, audios).

**Options**:
- **MinIO/S3**: For production (cloud server)
- **Location**: For development (folder on computer)

**Analogy**: Like an external HD where files are saved.

### 4. Config Service

**What it is**: Component that loads system settings.

**What configures**:
- Server port
- Connection to database
- API Keys
- Webhooks URLs
- WhatsApp Settings

**Analogy**: Like the "house rules" - everything that needs to be configured is here.

---

## How a Request Works

### Example: Send a Text Message
```
1. VOCÊ
   │
   │ POST /send/text
   │ {"number": "11999999999", "text": "Olá!"}
   │
   ▼
2. HANDLER (Atendente)
   │
   │ "Recebeu um pedido, vou validar..."
   │ ✓ JSON está correto
   │ ✓ Campos obrigatórios presentes
   │
   ▼
3. SERVICE (Cozinha)
   │
   │ "Vou preparar o envio da mensagem..."
   │ 1. Buscar cliente WhatsApp
   │ 2. Verificar se está conectado
   │ 3. Formatar número (11999999999 → 5511999999999@s.whatsapp.net)
   │ 4. Montar mensagem
   │
   ▼
4. WHATSAPP
   │
   │ "Enviando mensagem..."
   │ ✓ Mensagem enviada
   │ Retorna ID: msg_123456
   │
   ▼
5. SERVICE (continuação)
   │
   │ "Mensagem enviada! Agora vou registrar..."
   │ → Salvar no banco via REPOSITORY
   │ → Avisar webhook via EVENT PRODUCER
   │
   ▼
6. HANDLER (continuação)
   │
   │ "Tudo certo! Vou responder o cliente..."
   │
   ▼
7. VOCÊ
   │
   │ Recebe resposta:
   │ {"status": "success", "messageId": "msg_123456"}
```
### Total Time

All of this happens in less than 1 second! ⚡

---

## Folder Organization

### Simplified Structure
```
converso-whatsapp-api-go/
│
├── cmd/
│   └── converso-whatsapp-api-go/
│       └── main.go          ← Arquivo principal (inicia tudo)
│
├── pkg/                     ← Código principal
│   │
│   ├── instance/            ← Gerenciar instâncias
│   │   ├── handler/         ← Recebe requisições HTTP
│   │   ├── service/         ← Lógica de negócio
│   │   ├── repository/      ← Acesso ao banco
│   │   └── model/           ← Estrutura de dados
│   │
│   ├── message/             ← Gerenciar mensagens
│   │   ├── handler/
│   │   ├── service/
│   │   ├── repository/
│   │   └── model/
│   │
│   ├── group/               ← Gerenciar grupos
│   ├── user/                ← Gerenciar usuários
│   ├── chat/                ← Gerenciar chats
│   │
│   ├── whatsmeow/           ← Conexão WhatsApp
│   ├── events/              ← Sistema de eventos
│   ├── storage/             ← Armazenar arquivos
│   └── config/              ← Configurações
│
├── docs/                    ← Documentação
├── logs/                    ← Arquivos de log
└── .env                     ← Configurações (senhas, chaves)
```
### Organization Pattern

Each feature has the same structure:
```
funcionalidade/
├── handler/      ← Recebe requisições
├── service/      ← Processa lógica
├── repository/   ← Acessa banco
└── model/        ← Define estruturas
```
**Example**: To send messages, you have:
- `message/handler/` - Receives the request
- `message/service/` - Prepare and send
- `message/repository/` - Saves to the bank
- `message/model/` - Defines what a message looks like

---

## Technologies Used

### Web Framework

**Gin** - HTTP Framework for Go
- Fast and light
- Easy to use
- Manage routes and middleware

**What it does**: Receives HTTP requests and forwards them to handlers.

###WhatsApp Client

**Whatsmeow** - Official Library
- Implements WhatsApp Web protocol
- Multi-device
- End-to-end encryption

**What it does**: Chat with WhatsApp servers.

###Database

**GORM** - ORM (Object-Relational Mapper)
- Makes working with database easier
- Supports PostgreSQL and SQLite
- Automatic migrations

**What it does**: Converts data between the code and the database.

### Message Queues

**RabbitMQ** - Queuing system
**NATS** - Event system
- Deliver notifications reliably
- Asynchronous processing

**What they do**: Notify other systems when something happens.

### File Storage

**MinIO** - Storage compatible with S3
- Stores photos, videos, audios
- Scalable

**What it does**: Stores sent/received media files.

### Utilities

**QRCode** - Generates QR Codes
**UUID** - Generates unique IDs
**WebSocket** - Real-time communication
**Zap Logger** - Structured logs

---

## Lifecycle of an Instance

###States
```
1. CRIADA
   ↓
   (usuário cria via API)
   ↓
2. DESCONECTADA
   ↓
   (usuário conecta)
   ↓
3. CONECTANDO
   ↓
   (gera QR Code)
   ↓
4. AGUARDANDO SCAN
   ↓
   (usuário escaneia QR no celular)
   ↓
5. ABERTA/CONECTADA
   ↓
   (pode enviar/receber mensagens)
   ↓
   (se desconectar)
   ↓
6. DESCONECTADA
   ↓
   (pode reconectar sem QR)
   ↓
5. ABERTA/CONECTADA
```
### Possible Actions

| Status | What You Can Do |
|--------|------------------|
| **Created** | Connect, Delete |
| **Disconnected** | Connect, Reconnect, Delete |
| **Connecting** | Wait, Cancel |
| **Waiting for QR** | Scan QR, Timeout |
| **Open** | Send messages, Disconnect, Logout |

---

##Security

### 1. Authentication

All requests require an API Key:
- Administrator: API Key Global
- Instance: Specific token

### 2. Isolation

Each instance is completely isolated:
- Cannot access data from other instances
- It has its own WhatsApp client
- Separate session at the bank

### 3. Validation

All data is validated before processing:
- Phone number format
- Size of messages
- Allowed file types

### 4. Encryption

WhatsApp uses end-to-end encryption:
- Automatically encrypted messages
- Keys stored securely
- No one can intercept

---

## Scalability

### Horizontal (More Servers)

You can have multiple copies of Converso Whatsapp Api GO:
```
           ┌─────────────────┐
           │ Load Balancer   │
           └────────┬─────────┘
                    │
        ┌───────────┼───────────┐
        │           │           │
   ┌────▼───┐  ┌───▼────┐  ┌───▼────┐
   │Server 1│  │Server 2│  │Server 3│
   └────┬───┘  └───┬────┘  └───┬────┘
        │          │           │
        └──────────┼───────────┘
                   │
            ┌──────▼──────┐
            │  PostgreSQL │
            └─────────────┘
```
**Advantages**:
- Supports more users
- If one server goes down, others continue
- Load distribution

### Vertical (Most Powerful Server)

Improve existing server:
-More CPU
- More RAM
- More disk space

**When to use**:
- Up to ~100 instances: Vertical
- More than 100: Horizontal

---

## Visual Summary

### Full Flow
```
    REQUISIÇÃO
        ↓
    ┌────────┐
    │Handler │ ← Valida dados
    └───┬────┘
        ↓
    ┌────────┐
    │Service │ ← Aplica lógica
    └───┬────┘
        ↓
    ┌────────────┐
    │Repository  │ ← Salva/busca dados
    └───┬────────┘
        ↓
    ┌────────┐
    │Database│
    └────────┘
```
### Interconnected Components
```
┌──────────────────────────────────┐
│      Converso Whatsapp Api GO Server         │
├──────────────────────────────────┤
│                                  │
│  ┌────────┐      ┌───────────┐  │
│  │Handler │─────>│ Service   │  │
│  └────────┘      └─────┬─────┘  │
│                        │         │
│         ┌──────────────┼────────┐│
│         │              │        ││
│    ┌────▼───┐    ┌────▼────┐   ││
│    │Whatsapp│    │Repository   ││
│    │Service │    └────┬────┘   ││
│    └────┬───┘         │        ││
└─────────┼─────────────┼────────┘│
          │             │          
      ┌───▼────┐    ┌───▼───┐     
      │WhatsApp│    │  DB   │     
      │Servers │    │       │     
      └────────┘    └───────┘     
```
---

## Quick Summary

| Concept | Simple Explanation |
|----------|-------------------|
| **Handler** | Clerk - takes orders |
| **Service** | Kitchen - prepare everything |
| **Repository** | Stock - data storage |
| **Whatsmeow** | Phone - talk to WhatsApp |
| **Events** | Postman - notifies other systems |
| **Storage** | HD - save files |

**Remember**:
- 📱 Each layer has a specific function
- 🔄 Request passes through all layers
- 🏗️ Organization facilitates maintenance
- 🚀 Can scale horizontally or vertically
- 🔒 Security at every layer

---

**Documentation Converso Whatsapp Api GO v1.0**