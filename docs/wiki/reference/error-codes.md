# Error Codes

Reference of HTTP error codes and application messages.

## HTTP Codes

| Code | Status | Description |
|--------|--------|-----------|
| `200` | OK | Request processed successfully |
| `201` | Created | Resource created successfully |
| `400` | Bad Request | Invalid or malformed request |
| `401` | Unauthorized | Missing or invalid authentication |
| `403` | Forbidden | Resource access denied |
| `404` | Not Found | Resource not found |
| `409` | Conflict | Conflict with current resource state |
| `500` | Internal Server Error | Unhandled internal error |

---

## Authentication Errors

### 401 Unauthorized
```json
{
  "error": "Unauthorized"
}
```
**Cause**: Missing `apikey` header or invalid value.

**Resolution**:
```bash
curl -H "apikey: SUA-CHAVE-API" http://localhost:4000/endpoint
```
---

## Instance Errors

### 404 Instance Not Found
```json
{
  "error": "Instance not found"
}
```
**Cause**: Instance with specified name does not exist.

**Resolution**: Check the instance name or create a new one via `POST /instance/create`.

### 409 Instance Already Exists
```json
{
  "error": "Instance already exists"
}
```
**Cause**: Attempt to create instance with duplicate name.

**Resolution**: Use unique name or delete existing instance.

### Instance Not Connected
```json
{
  "error": "Instance is not connected"
}
```
**Cause**: Operation requires instance connected to WhatsApp.

**Resolution**: Connect instance via QR Code (`POST /instance/connect`) or pairing code.

---

## Validation Errors

### 400 Invalid Phone Number
```json
{
  "error": "Invalid phone number format"
}
```
**Cause**: Incorrect number format.

**Resolution**: Use international format without symbols.
- Correct: `5511999999999` (DDI + DDD + number)
- Incorrect: `+55 (11) 99999-9999`, `11999999999`

### 400 Required Field Missing
```json
{
  "error": "Field 'instanceName' is required"
}
```
**Cause**: Mandatory field missing in the request body.

**Resolution**: Include mandatory field in the JSON payload.

### 400 Invalid JSON
```json
{
  "error": "Invalid JSON"
}
```
**Cause**: Invalid JSON syntax or incorrect Content-Type header.

**Resolution**:
- Validate JSON syntax
- Include header: `Content-Type: application/json`

---

## Infrastructure Errors

### 500 Database Connection Error
```json
{
  "error": "Database connection failed"
}
```
**Cause**: Failed to connect to PostgreSQL.

**Diagnosis**:
```bash
# Check PostgreSQL status
docker-compose ps postgres

# Check logs
docker-compose logs postgres

# Test connectivity
docker-compose exec converso-whatsapp-api-go nc -zv postgres 5432
```
**Resolution**:
- Check variables `POSTGRES_AUTH_DB` and `POSTGRES_USERS_DB`
- Confirm that PostgreSQL is running
- Validate access credentials

### 500 Queue Connection Error
```json
{
  "error": "Failed to connect to message queue"
}
```
**Cause**: Failed to connect with RabbitMQ/NATS.

**Resolution**:
- Check variable `AMQP_URL` or `NATS_URL`
- Confirm that queue service is running
- Validate credentials and permissions

---

## Business Errors

### User Not Found on WhatsApp
```json
{
  "error": "User not found on WhatsApp"
}
```
**Cause**: Recipient number is not registered with WhatsApp.

**Resolution**: Check number or disable validation (`CHECK_USER_EXISTS=false`).

### Message Send Failed
```json
{
  "error": "Failed to send message",
  "details": "..."
}
```
**Common causes**:
- Number blocked your instance
- Message violated WhatsApp policies
- Instance was blocked/banned
- Connectivity issue

**Diagnosis**:
```bash
# Check detailed logs
docker-compose logs -f converso-whatsapp-api-go

# Check instance status
curl -H "apikey: SUA-CHAVE" \
  "http://localhost:4000/instance/status?instanceName=NOME"
```
---

## Debugging

### Enable Detailed Logs
```env
WADEBUG=DEBUG
```
### Check Logs
```bash
# Docker Compose
docker-compose logs -f converso-whatsapp-api-go

# Docker (specific container)
docker logs -f converso-whatsapp-api-go --tail=100

# File (if LOGTYPE=file)
tail -f logs/converso-whatsapp-api-go.log
```
### Structured Logs

Logs include:
- **Timestamp**: Date/time of the event
- **Level**: DEBUG, INFO, WARN, ERROR
- **Module**: Component that generated the log
- **Message**: Description of the event
- **Context**: Additional data (instanceName, userId, etc.)

---

## Error Codes by Category

### Authentication (401, 403)
- Invalid API key
- Expired token
- Insufficient permissions

### Validation (400)
- Malformed JSON
- Missing required fields
- Invalid format

### Feature (404, 409)
- Instance not found
- Duplicate resource
- Inconsistent status

### Server (500, 503)
- Database error
- Operation timeout
- Service unavailable

---

## Additional Resources

- **[Debugging](../development/debugging.md)** - Complete debugging guide
- **[FAQ](./faq.md)** - Common problems and solutions
- **[Logs](../fundamentals/configuration.md#logs-e-debug)** - Logs configuration

---

**Documentation Converso Whatsapp Api GO v1.0**