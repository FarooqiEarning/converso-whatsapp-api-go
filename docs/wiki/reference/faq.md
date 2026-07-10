# FAQ - Frequently Asked Questions

Answers to common questions about Converso Whatsapp Api GO.

## Overview

### What is Converso Whatsapp Api GO?

WhatsApp API Gateway built in Go that provides RESTful interface for communicating with the WhatsApp Web protocol. Allows message automation, multi-instance management and integration via standardized APIs.

### Difference between Converso Whatsapp Api GO and Converso Whatsapp API (Node.js)?

- **Converso Whatsapp Api GO**: Implementation in Go, focus on performance and low resource consumption
- **Converso Whatsapp API V2**: Implementation in Node.js/TypeScript, greater maturity and set of features

Both use the whatsmeow library to connect to WhatsApp.

### Multiple instance support?

Yes. It is possible to manage as many instances as necessary, each representing an independent WhatsApp account with an isolated session.

---

## Installation

### SQLite vs PostgreSQL

**PostgreSQL** is strongly recommended for production due to:
- Superior performance in multi-user environments
- Support for concurrent connections
- Enterprise features (replication, incremental backup)

SQLite is only suitable for development/testing.

### API Key Generation
```bash
# UUID v4 (recommended)
uuidgen

# OpenSSL
openssl rand -hex 32

# Python
python3 -c "import uuid; print(uuid.uuid4())"
```
---

## Operations

### Connection Process

1. Create instance: `POST /instance/create`
2. Start connection: `POST /instance/connect`
3. Get QR Code: `GET /instance/qr?instanceName=NAME`
4. Scan QR Code on WhatsApp (Connected Devices)
5. Wait for the connection to be established

### Validity of the QR Code

Approximately 40 seconds. After expiration, new QR Code is automatically generated until reaching `QRCODE_MAX_COUNT` (default: 5 attempts).

### Shipping to Multiple Recipients

Make individual requests for each recipient. For high volume:
- Implement sending queue
- Add delay between requests (2-5 seconds recommended)
- Use worker pool for controlled parallelization

### Shipping Limits

WhatsApp does not disclose official limits, but it is noted:
- Approximately 1000 messages/day to unsaved numbers
- Risk of blocking with patterns identified as spam
- Recommendations:
  - Start with low volume (~100/day)
  - Scale gradually
  - Customize messages
  - Avoid bulk identical content
  - Respect user opt-outs

### Message Reception

Configure webhook when creating instance or via update:
```json
{
  "instanceName": "nome-instancia",
  "webhook": "https://seu-servidor.com/webhook"
}
```
Events will be sent via HTTP POST to the configured endpoint.

---

## Troubleshooting

### QR Code Not Displayed

**Diagnosis**:
```bash
docker-compose logs -f converso-whatsapp-api-go
```
**Solutions**:
- Check connectivity with database
- Delete and recreate instance
- Check logs for specific errors

### Message Sending Failed

**Checks**:
1. Connection status: `GET /instance/status?instanceName=NAME`
2. Number format: DDI + DDD + number (ex: `5511999999999`)
3. Recipient validation: `CHECK_USER_EXISTS=true`

### Spontaneous Disconnection

**Common causes**:
- WhatsApp Web active on another device
- Preventive blocking of WhatsApp
- Network instability
- Outdated protocol version

**Resolution**: Reconnect via `POST /instance/reconnect`

### Webhook Does Not Receive Events

**Checks**:
- Publicly accessible URL (not localhost)
- Endpoint returns status 200
- Firewall/proxy not blocking
- Logs: `docker-compose logs -f converso-whatsapp-api-go | grep webhook`

---

##Performance

### Capacity per Server

Estimates based on typical usage:

| RAM | CPU | Estimated Instances |
|-----|-----|---------------------|
| 1GB | 1 core | 5-10 |
| 2GB | 2 colors | 20-30 |
| 4GB | 4 colors | 50-100 |
| 8GB | 8 colors | 200+ |

**Impact factors**:
- Volume of messages
- Use of webhook vs queues
- `DATABASE_SAVE_MESSAGES` enabled
- Media processing

### Optimization

**Configuration**:
```env
# Disable message saving
DATABASE_SAVE_MESSAGES=false

# Ignore unnecessary events
EVENT_IGNORE_STATUS=true
EVENT_IGNORE_GROUP=false  # conforme necessidade

# Use PostgreSQL
POSTGRES_AUTH_DB=postgresql://...
POSTGRES_USERS_DB=postgresql://...
```
**Infrastructure**:
- Proper connection pooling
- Optimized bank ratios
- Horizontal scalability (multiple servers)
- Load balancer for distribution

---

## Security

### API Key Protection

- Do not version in code control
- Use environment variables
- Periodic rotation (recommended: 90 days)
- Mandatory HTTPS in production
- Rate limiting per key

### Message Storage

Set `DATABASE_SAVE_MESSAGES=false` if history is not needed:
- Reduces storage usage
- Improves privacy
- Increases performance

### Secure Backup
```bash
# Backup with encryption
docker exec postgres pg_dumpall -U postgres | \
  gzip | \
  gpg --encrypt --recipient seu@email.com \
  > backup-$(date +%Y%m%d).sql.gz.gpg

# Restoration
gpg --decrypt backup-20250111.sql.gz.gpg | \
  gunzip | \
  docker exec -i postgres psql -U postgres
```
---

## Limitations of WhatsApp

### Sending to Unsaved Numbers

WhatsApp limits sending to numbers not saved in the phonebook. Good practices:
- Prioritize saved numbers
- Wait for a response before sending more messages
- Avoid high volume for unknown numbers

### Ban Prevention

**Best practices**:
- Do not send spam
- Respect user opt-outs
- Use verified WhatsApp Business accounts
- Add delay between messages
- Personalize content

**In case of blocking**:
- Use different number
- Consider official WhatsApp Business API
- Review shipping practices

---

## Development

### Contribution

See [Contributing Guide](../development/contributing.md) for project contribution process.

### Bug Report

Use [Issues on GitLab](https://github.com/FarooqiEarning/converso-whatsapp-api-go/converso-whatsapp-api-go/issues) including:
- Converso WhatsApp API GO version
- Environment (Docker/local, OS)
- Steps to reproduce
- Relevant logs
- Expected vs observed behavior

---

## Features

### Documentation
- [Installation Guide](../fundamentals/installation.md)
- [Configuration](../fundamentals/configuration.md)
- [API Reference](./api-reference.md)
- [Swagger UI](http://localhost:4000/swagger/index.html)

### Support
- [Issues GitLab](https://github.com/FarooqiEarning/converso-whatsapp-api-go/converso-whatsapp-api-go/issues)
- [Full Documentation](https://github.com/FarooqiEarning/converso-whatsapp-api-go/converso-whatsapp-api-go/-/wikis)

---

**Didn't find an answer?** Open an [issue](https://github.com/FarooqiEarning/converso-whatsapp-api-go/converso-whatsapp-api-go/issues) with your question.

**Documentation Converso Whatsapp Api GO v1.0**