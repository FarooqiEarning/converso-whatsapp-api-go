# Introduction to Converso WhatsApp API GO

## Overview

Converso Whatsapp Api GO is a WhatsApp API gateway built in Go that provides a RESTful interface for integration with the WhatsApp Web protocol. It works as an abstraction layer between applications and WhatsApp, allowing message automation, management of multiple instances and integration through standardized APIs.

The project uses the [whatsmeow](https://github.com/tulir/whatsmeow) library, a Go implementation of the WhatsApp Web Multi-Device protocol, and adds business features such as REST APIs, event system, data persistence and multi-instance management.

## What Converso Whatsapp Api GO offers

### Communication via REST API

Send and receive WhatsApp messages via standard HTTP requests:
- Formatted text messages
- Media (images, videos, audios, documents)
- Location, contacts and stickers
- Interactive messages (buttons, lists, polls)
- Groups and communities

### Multi-Instance Management

- Connect multiple WhatsApp accounts simultaneously
- Each instance operates independently
- Full lifecycle management
- Proxy configuration per instance
- Isolated logs per instance

### Event System

Receive real-time notifications through:
- **Webhooks** - HTTP callbacks to external services
- **RabbitMQ** - Message queues for asynchronous processing
- **NATS** - Lightweight messaging for distributed events
- **WebSocket** - Real-time connections

### Enterprise Storage

- **Dual Database** - Separation between authentication and user data
- **PostgreSQL** - Main database for production
- **SQLite** - Alternative for development
- **MinIO/S3** - Scalable media storage
- Optimized connection pool

## Architecture

Converso Whatsapp Api GO follows a layered architecture:
```
┌─────────────────────────────────────────┐
│         Camada Handler (HTTP)           │
│    Validação e Roteamento de Requests  │
├─────────────────────────────────────────┤
│         Camada Service                  │
│       Lógica de Negócio e Regras       │
├─────────────────────────────────────────┤
│       Camada Repository                 │
│    Persistência e Acesso a Dados       │
└─────────────────────────────────────────┘
```
### Main Components

- **Instance Manager** - Manages WhatsApp session lifecycle
- **Whatsmeow Service** - Wrapper over the whatsmeow library
- **Message Service** - Message processing and delivery
- **Event System** - Multi-channel propagation of events
- **Storage Service** - Media management
- **User Service** - Profiles, contacts and settings
- **Group Service** - Group administration
- **Community Service** - Community management

### Whatsmeow Library

[whatsmeow](https://github.com/tulir/whatsmeow) implements the WhatsApp Web Multi-Device protocol:
- Direct communication with WhatsApp servers
- End-to-end encryption
- Multi-device support
- Message synchronization
- Session management

Converso Whatsapp Api GO uses whatsmeow as a base and adds an enterprise layer with REST APIs, multiple instance management, event system and persistence.

## Use Cases

**Service Automation**
- Chatbots with automatic responses
- Integration with ticket systems
- Intelligent conversation routing

**Transactional Notifications**
- Order confirmations
- Payment alerts
- Status updates
- Automatic reminders

**Marketing and Campaigns**
- Sending bulk messages
- Audience segmentation
- Engagement tracking

**Integration with CRM**
- WhatsApp channel in CRM
- Unified history
- Flow automation

**Corporate Communication**
- Internal notifications
- System alerts
- Integration with ERPs

## Technology Stack

- **Language**: Go 1.24+
- **Web Framework**: Gin
- **WhatsApp Protocol**: whatsmeow
- **ORM**: GORM
- **Database**: PostgreSQL / SQLite
- **Queues**: RabbitMQ (AMQP), NATS
- **Storage**: MinIO (S3-compatible)
- **Documentation**: Swagger/OpenAPI
- **Containers**: Docker multi-stage builds

## Available Endpoints

### Instances
- Create, connect and manage instances
- QR Code for authentication
- Connection status and information
- Proxy configuration

### Messages
- Sending text, media, location
- Buttons, lists and polls
- Reactions and responses
- Conversation history

### Users
- Profile management
- Contacts and privacy
- Locks and settings

### Groups
- Creation and administration
- Participant management
- Settings and permissions

###Chats
- Pin, mute, archive
- Reading marking
- Search and filters

### Others
- Labels
- Calls
- Communities
- Newsletters/Channels

## Security and Privacy

- Maintained end-to-end encryption (WhatsApp protocol)
- Authentication via API Key
- HTTPS support
- Audit logs
- Secrets management
- Instance isolation

## First Steps

### Requirements

- Go 1.24+ (local installation) or Docker 20.10+
- PostgreSQL 12+ or SQLite
- API key for authentication

### Quick Installation
```bash
# Clone repository
git clone https://github.com/FarooqiEarning/converso-whatsapp-api-go/converso-whatsapp-api-go.git
cd converso-whatsapp-api-go

# Configure environment
cp .env.example .env

# Run with Docker
docker-compose up -d

# Or run locally
make dev
```
The server will be available at `http://localhost:4000` with Swagger documentation at `/swagger/index.html`.

## Differential

| Appearance | Converso WhatsApp API GO | WhatsApp Business API |
|---------|--------------|----------------------|
| License | Apache 2.0 | Owner |
| Cost | Free | Paid per message |
| Approval | Does not require | Requires approval Goal |
| Setup | Minutes | Weeks/months |
| Multi-instance | Unlimited | Limited by contract |
| Flexibility | Total | Limited by policies |
| Resources | Complete | Approved subset |

## Documentation

- **[Installation](./installation.md)** - Complete installation guide
- **[Configuration](./configuration.md)** - Environment variables
- **[Quick Start](./quickstart.md)** - First practical use
- **[API Overview](../api-guides/api-overview.md)** - API Structure
- **[Architecture](../core-concepts/architecture.md)** - System design

## Support

- **WhatsApp Group**: [converso-whatsapp-api-api.com/whatsapp](https://converso-whatsapp-api-api.com/whatsapp)
- **Discord**: [converso-whatsapp-api-api.com/discord](https://converso-whatsapp-api-api.com/discord)
- **GitHub Issues**: [github.com/FarooqiEarning/converso-whatsapp-api-go](https://github.com/FarooqiEarning/converso-whatsapp-api-go/issues)
- **Documentation**: [doc.converso-whatsapp-api-api.com](https://doc.converso-whatsapp-api-api.com)

## License

Apache License 2.0 with additional conditions:

1. Logo and copyright information cannot be removed from interfaces
2. Use of Converso Whatsapp Api GO must be notified/credited in the system that uses it

Full details: [apache.org/licenses/LICENSE-2.0](http://www.apache.org/licenses/LICENSE-2.0)

---

**Version**: 1.0.0
**Maintained by**: Converso Whatsapp API Team