# Authentication

Converso Whatsapp Api GO authentication system using access keys (API Keys).

## 📋 Index

- [Overview](#overview)
- [Two Types of Key](#two-types-of-key)
- [API Key Global](#api-key-global)
- [Instance Token](#instance-token)
- [How to Use](#how-to-use)
- [Authentication Flows](#authentication-flows)
- [Security](#security)

---

## Overview

Converso Whatsapp Api GO uses **access keys** (API Keys) to protect its API. Think of it as special passwords that you need to send with each request.

### How It Works

Imagine a building with two types of keys:
- **Master Key (Admin)**: Opens all doors, allows you to create/delete rooms
- **Individual Key (Instance)**: Opens only a specific room

This is how authentication works in Converso Whatsapp Api GO!

**Important**: We do not use traditional login/password, JWT or cookies. Just simple keys!

---

## Two Types of Key

### 1. API Key Global (Admin)

**What it is**: The system master key. Whoever has this key controls everything.

**What is it for**:
- Create new WhatsApp instances
- Delete existing instances
- View all system instances
- Manage global settings

**How to use**:
```
Envie no header da requisição:
apikey: sua-chave-global-aqui
```
**Practical example**:
```bash
# Create a new instance
POST /instance/create
Header: apikey: minha-chave-master-123
```
### 2. Instance Token

**What it is**: The individual key for each connected WhatsApp.

**What is it for**:
- Send messages
- Create groups
- Manage contacts
- All WhatsApp operations from that instance

**How to use**:
```
Envie no header da requisição:
apikey: token-da-sua-instancia
```
**Practical example**:
```bash
# Send a message
POST /send/text
Header: apikey: token-vendas-123
```
---

## API Key Global

### Configuring

The Global API Key is defined as an environment variable:
```env
GLOBAL_API_KEY=minha-chave-super-secreta
```
### Generating a Secure Key

**Recommended** (Linux/Mac):
```bash
# Generates a strong random key
openssl rand -base64 32
```
Example result:
```
dGhpc2lzYXNlY3VyZWtleXRoYXRpc3Zlcnlsb25nYW5kc2VjdXJl
```
**Don't use obvious keys**:
- ❌ `123456`
- ❌ `admin`
- ❌ `my-password`

### Where is it used

**Endpoints that require the Global Key API**:
- Create instance: `POST /instance/create`
- Delete instance: `DELETE /instance/delete/:id`
- List all: `GET /instance/all`
- View information: `GET /instance/info/:id`
- Configure proxy: `POST /instance/proxy/:id`
- View logs: `GET /instance/logs/:id`

---

## Instance Token

### What is it

Each WhatsApp instance has its own unique token. It's like the instance's CPF - it identifies it in the system.

### How to Get

**Option 1: System generates automatically**
```json
POST /instance/create
{
  "name": "vendas"
}

Resposta:
{
  "id": "abc-123",
    "name": "vendas",
  "token": "token-gerado-automaticamente-xyz789"
}
```
**Option 2: You define the token**
```json
POST /instance/create
{
  "name": "vendas",
  "token": "meu-token-customizado-vendas"
}
```
⚠️ **Attention**: The token must be unique in the system!

### Where is it used

**Endpoints that require the Instance Token**:

**Messages**:
- Send text: `POST /send/text`
- Send media: `POST /send/media`
- Send audio: `POST /send/audio`
- React: `POST /message/react`
- Mark as read: `POST /message/markread`

**Groups**:
- List groups: `GET /group/list`
- Create group: `POST /group/create`
- Add participant: `POST /group/participant`
- Leave the group: `POST /group/leave`

**Users**:
- View information: `POST /user/info`
- Block: `POST /user/block`
- Unblock: `POST /user/unblock`
- View contacts: `GET /user/contacts`

---

## How to Use

### HTTP Header Format

All requests must include the `apikey` header:
```
apikey: sua-chave-aqui
```
**DO NOT use**:
```
❌ Authorization: Bearer sua-chave
❌ apikey: Bearer sua-chave
```
### Practical Examples

**1. Creating an instance (uses API Key Global)**:
```bash
curl -X POST http://localhost:4000/instance/create \
  -H "Content-Type: application/json" \
  -H "apikey: minha-chave-global" \
  -d '{"name": "vendas", "token": "token-vendas"}'
```
**2. Sending message (uses Instance Token)**:
```bash
curl -X POST http://localhost:4000/send/text \
  -H "Content-Type: application/json" \
  -H "apikey: token-vendas" \
  -d '{
    "number": "5511999999999",
    "text": "Olá!"
  }'
```
**3. With JavaScript**:
```javascript
fetch('http://localhost:4000/send/text', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
    'apikey': 'token-vendas'
  },
  body: JSON.stringify({
    number: '5511999999999',
    text: 'Olá!'
  })
});
```
---

## Authentication Flows

### Flow 1: Create Instance
```
1. Você ─────> API
   POST /instance/create
   apikey: CHAVE-GLOBAL

2. API verifica ─────> ✓ Chave Global OK

3. API cria instância ─────> Banco de Dados

4. API retorna ─────> Você
   {
     "name": "vendas",
     "token": "token-vendas-123"
   }
```
### Flow 2: Send Message
```
1. Você ─────> API
   POST /send/text
   apikey: token-vendas-123

2. API busca ─────> Banco de Dados
   "Qual instância tem esse token?"

3. Banco responde ─────> API
   "É a instância 'vendas'"

4. API envia mensagem ─────> WhatsApp

5. API retorna ─────> Você
   {"status": "success"}
```
### Flow 3: Invalid Key
```
1. Você ─────> API
   POST /send/text
   apikey: token-errado

2. API busca ─────> Banco de Dados
   "Qual instância tem esse token?"

3. Banco responde ─────> API
   "Token não encontrado!"

4. API retorna ERRO ─────> Você
   401 Unauthorized
   {"error": "not authorized"}
```
---

## Security

### 1. Securing the Global API Key

**❌ NEVER do this**:
- Share on Slack, email or WhatsApp
- Save to public files on GitHub
- Use obvious values like "admin" or "123456"
- Put in source code

**✅ ALWAYS do this**:
- Save to `.env` file (and add to `.gitignore`)
- Use secret managers (Vault, AWS Secrets)
- Generate strong keys (32+ random characters)
- Rotate periodically (change the key)

### 2. Securing Instance Tokens

**❌ NEVER do this**:
- Put tokens in the URL (`?token=...`)
- Save tokens to logs
- Expose tokens on public pages

**✅ ALWAYS do this**:
- Send only via HTTP header
- Use HTTPS in production
- Store in a safe place (environment variables)

### 3. Use HTTPS in Production

⚠️ **CRITICAL**: In production, always use HTTPS!
```
✅ https://api.suaempresa.com/send/text
❌ http://api.suaempresa.com/send/text
```
Without HTTPS, your keys travel in **clear text** over the internet and can be intercepted.

### 4. Key Rotation

If a key has been compromised:

**For API Key Global**:
1. Generate a new strong key
2. Update the `GLOBAL_API_KEY` variable on the server
3. Restart the application
4. Update all clients using the API

**For Instance Token**:
1. Create new instance with new token
2. Migrate your data
3. Delete the old instance

💡 There is no way to "swap" an existing token - you need to create a new instance.

### 5. Monitoring Access

**Signs of trouble**:
- Many attempts with invalid keys
- Access from unknown IPs
- Strange access times

**Recommendation**: Configure logs and alerts for unauthorized access attempts.

---

## Everyday Examples

### Scenario 1: First Use
```bash
# 1. Configure the global key on the server
echo "GLOBAL_API_KEY=$(openssl rand -base64 32)" >> .env

# 2. Start the server
docker-compose up -d

# 3. Create your first instance
curl -X POST http://localhost:4000/instance/create \
  -H "apikey: $(grep GLOBAL_API_KEY .env | cut -d '=' -f2)" \
  -H "Content-Type: application/json" \
  -d '{"name": "vendas"}'

# Keep the token that was returned!
```
### Scenario 2: Multiple Instances
```bash
# Sales
curl -X POST http://localhost:4000/send/text \
  -H "apikey: token-vendas" \
  -d '{"number": "5511111111", "text": "Equipe vendas"}'

# Support
curl -X POST http://localhost:4000/send/text \
  -H "apikey: token-suporte" \
  -d '{"number": "5522222222", "text": "Equipe suporte"}'
```
Each instance is independent and uses its own token!

---

## Troubleshooting

### Error: "not authorized"

**Possible causes**:
1. `apikey` header is missing
2. Key value is wrong
3. Using global key where you need instance token (or vice versa)

**How to solve**:
```bash
# Check if the header is being sent
curl -v http://localhost:4000/send/text

# Confirm the value in the .env
cat .env | grep GLOBAL_API_KEY

# List your instances to see tokens
curl -H "apikey: sua-chave-global" http://localhost:4000/instance/all
```
### Token does not work after restart

**Cause**: Tokens are saved in the bank and do not change.

**Solution**: Use the same token that was provided when creating the instance.

### I forgot my Global API Key

**Solution**: 
1. Access the server
2. View the `.env` file
3. Search for `GLOBAL_API_KEY`

---

## Quick Summary

| Type | When to Use | Example |
|------|-------------|---------|
| **API Key Global** | Create/delete instances | `apikey: my-master-key` |
| **Instance Token** | Send messages, create groups | `apikey: token-sales-123` |

**Remember**:
- 🔑 API Key Global = Master Key (admin)
- 🎫 Instance Token = Key to a specific room
- 🔒 Always use HTTPS in production
- 📝 Store your keys in a safe place
- 🚫 Never share keys publicly

---

**Documentation Converso Whatsapp Api GO v1.0**