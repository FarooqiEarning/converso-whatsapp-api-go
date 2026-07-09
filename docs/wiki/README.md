<div align="center">

# 📚 Documentation Converso Whatsapp Api GO

**High performance WhatsApp API gateway built in Go**

[![Documentation: 100%](https://img.shields.io/badge/Documenta%C3%A7%C3%A3o-100%25-success?style=flat-square)]()
[![Endpoints: 79](https://img.shields.io/badge/Endpoints-79-blue?style=flat-square)]()
[![Guias: 30](https://img.shields.io/badge/Guias-30-informational?style=flat-square)]()

</div>

---

Welcome to the official documentation of Converso Whatsapp Api GO! Here you will find complete guides, API references and best practices for integrating WhatsApp into your applications in a professional and scalable way.

## 🚀 Quick Start

**First time here?** Follow this path:

1. 📖 [**Introduction**](./fundamentals/introduction.md) - Understand what Converso Whatsapp Api GO is
2. 🔧 [**Installation**](./fundamentals/installation.md) - Set up in 5 minutes
3. ⚡ [**Quickstart**](./fundamentals/quickstart.md) - Send your first message
4. 📡 [**API Overview**](./api-guides/api-overview.md) - Discover the available endpoints

## 📖 What do you want to do?

### Send Messages
- [Send text, images and documents](./api-guides/api-messages.md)
- [Create interactive polls](./api-guides/api-messages.md#send-poll)
- [Send locations and contacts](./api-guides/api-messages.md#send-location)

### Manage Instances
- [Create and connect instances](./api-guides/api-instances.md)
- [Authentication via QR Code](./advanced-features/qrcode-connection.md)
- [Manage multiple accounts](./core-concepts/instances.md)

### Automate Workflows
- [Receive events via Webhook](./advanced-features/events-system.md)
- [Integrate with RabbitMQ/NATS](./advanced-features/events-system.md)
- [Automatically store media](./advanced-features/media-storage.md)

### Deploy in Production
- [Deploy with Docker](./production-deploy/docker-deployment.md)
- [Security and compliance](./production-deploy/security.md)
- [Scalability](./core-concepts/architecture.md)

---

## 📚 Complete Documentation

### 🎯 Fundamentals

Essential documentation to start using Converso Whatsapp Api GO.

| Document | Description |
|-----------|-----------|
| [**Introduction**](./fundamentals/introduction.md) | What is Converso Whatsapp Api GO, features and use cases |
| [**Installation**](./fundamentals/installation.md) | Complete Installation Guide (Docker, Local, Swarm) |
| [**Configuration**](./fundamentals/configuration.md) | Environment variables and settings |
| [**Quickstart**](./fundamentals/quickstart.md) | Practical tutorial: first instance in minutes |

### 🏗️ Core Concepts

Understand how Converso Whatsapp Api GO works inside.

| Document | Description |
|-----------|-----------|
| [**Architecture**](./core-concepts/architecture.md) | Layered architecture, components and flows |
| [**Instances**](./core-concepts/instances.md) | How WhatsApp instances work |
| [**Authentication**](./core-concepts/authentication.md) | API Keys, tokens and security |
| [**Database**](./core-concepts/database.md) | Dual structure: evogo_auth + evogo_users |

### 📡 API Reference

Complete reference of all available endpoints.

| API | Endpoints | Description |
|-----|-----------|-----------|
| [**Overview**](./api-guides/api-overview.md) | - | REST API Overview |
| [**Instances**](./api-guides/api-instances.md) | 16 | Create, connect, manage instances |
| [**Messages**](./api-guides/api-messages.md) | 16 | Send text, media, polls, stickers |
| [**Users**](./api-guides/api-user.md) | 13 | Profile, contacts, privacy, blocking |
| [**Groups**](./api-guides/api-groups.md) | 11 | Create and manage groups |
| [**Chats**](./api-guides/api-chats.md) | 7 | Pin, archive, mute, history |
| [**Labels**](./api-guides/api-labels.md) | 6 | Tag chats and messages |
| [**Calls**](./api-guides/api-call.md) | 1 | Reject incoming calls |
| [**Communities**](./api-guides/api-community.md) | 3 | Create and manage communities |
| [**Newsletters**](./api-guides/api-newsletter.md) | 6 | WhatsApp Channels |
| [**Webhooks**](./api-guides/api-webhooks.md) | - | Configure real-time events |

### 🚀 Advanced Features

Advanced functionality for complex use cases.

| Document | Description |
|-----------|-----------|
| [**Events System**](./advanced-features/events-system.md) | Webhooks, RabbitMQ, NATS, WebSocket |
| [**Media Storage**](./advanced-features/media-storage.md) | MinIO/S3, presigned URLs |
| [**QR Code Connection**](./advanced-features/qrcode-connection.md) | Detailed authentication flow |
| [**Multi-Device**](./advanced-features/multi-device.md) | WhatsApp Multi-Device Protocol |

### 🐳 Deploy and Production

Guides for putting Converso Whatsapp Api GO into production.

| Document | Description |
|-----------|-----------|
| [**Deploy with Docker**](./production-deploy/docker-deployment.md) | Docker Compose, Swarm, Kubernetes |
| [**Security**](./production-deploy/security.md) | SSL/TLS, API Keys, Firewall, Hardening |

### 💻 Development

For developers who want to contribute or customize.

| Document | Description |
|-----------|-----------|
| [**Development Guide**](./development/development-guide.md) | Development environment setup |
| [**How ​​to Contribute**](./development/contributing.md) | PR Code and Process Standards |
| [**Debugging**](./development/debugging.md) | Troubleshooting and profiling |

### 📖 Technical Reference

Quick consultation for developers.

| Document | Description |
|-----------|-----------|
| [**API Reference**](./reference/api-reference.md) | All 79 endpoints on one page |
| [**Environment Variables**](./reference/environment-variables.md) | Complete list of environmental variables |
| [**Error Codes**](./reference/error-codes.md) | HTTP codes and application errors |
| [**FAQ**](./reference/faq.md) | FAQ & Solutions |

---

## 💡 Need Help?

### 📖 Learning Resources
- **New to Converso Whatsapp Api GO?** Start with [Quickstart](./fundamentals/quickstart.md)
- **Frequently asked questions?** Check out the [FAQ](./reference/faq.md)
- **Technical problems?** See the [Debugging] guide (./development/debugging.md)

### 🔗 Important Links
- 🌐 [Official Repository](https://git.evoai.app/Converso Whatsapp Api/converso-whatsapp-api-go)
- 📚 [Whatsmeow Library](https://github.com/tulir/whatsmeow)
- 🔧 [Swagger API](http://localhost:4000/swagger/index.html) (when server is running)
- 🐛 [Report Issues](https://git.evoai.app/Converso Whatsapp Api/converso-whatsapp-api-go/issues)

### 💬 Support
- **Technical issues**: Open an issue in the repository
- **Questions about API**: See [API Reference](./reference/api-reference.md)
- **Errors and codes**: See [Error Codes](./reference/error-codes.md)

## 🎯 Key Features

- ✅ **79 documented REST endpoints**
- ✅ **Multi-instance** - Manage multiple WhatsApp accounts
- ✅ **Multi-device** - Native WhatsApp Multi-Device Support
- ✅ **Real-time events** - Webhooks, RabbitMQ, NATS, WebSocket
- ✅ **Media Storage** - Integrated MinIO/S3
- ✅ **High performance** - Developed in Go
- ✅ **Docker ready** - Easy deployment in production

---

<div align="center">

**Maintained by EvoAI Services** • **Documentation Version: 1.0.0**

[⬆️ Back to top](#-documentação-converso-whatsapp-api-go)

</div>