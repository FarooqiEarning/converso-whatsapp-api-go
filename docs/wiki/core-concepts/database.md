# Database

Converso WhatsApp API GO data storage system using separate banks for different purposes.

## 📋 Index

- [Overview](#overview)
- [Why Two Banks](#why-two-banks)
- [Bank Auth](#bank-auth)
- [Banco Users](#banco-users)
- [Main Tables](#main-tables)
- [How Data Reports](#how-data-reports)
- [Good Practices](#good-practices)

---

## Overview

Converso Whatsapp Api GO uses **two separate databases**. Think of it as having two different closets:

1. **Banco Auth** (`evogo_auth`): Stores WhatsApp technical data
2. **Banco Users** (`evogo_users`): Stores your application data

### Supported Bank Types

- **PostgreSQL**: Recommended for production (real servers)
- **SQLite**: Used for development and testing (local file)

---

## Why Two Banks

### Closet Analogy

Imagine you have a store:
- **Locker 1** (Auth): Stores keys, secrets and technical equipment
- **Cupboard 2** (Users): Stores products, customers and sales

It's more organized and safer to keep separate!

###Advantages

1. **Organization**: WhatsApp data separated from your API data
2. **Security**: Independent backup for each type of data
3. **Performance**: Each bank can be optimized for your use
4. **Scalability**: You can place each bank on a different server

---

## AuthBank

### What You Keep

All WhatsApp technical data (whatsmeow library):

- **Encryption keys** - To protect your messages
- **Device information** - Identification of your WhatsApp
- **Active sessions** - Open connections
- **Synchronized contacts** - Contact list

### Important Tables

WhatsApp automatically creates several tables:

1. **whatsmeow_device** - Your "virtual phone"
2. **whatsmeow_identity_keys** - Security keys
3. **whatsmeow_sessions** - Chat sessions
4. **whatsmeow_contacts** - Contact list
5. ... and other 6-7 technical tables

⚠️ **IMPORTANT**: Do not touch these tables manually! WhatsApp manages everything automatically.

### Why it's Critical

This bank contains the **encryption keys**. Without a backup of it:
- ✅ Backed up: Automatically reconnects after restart
- ❌ No backup: Need to scan QR Code again

---

## Bank Users

### What You Keep

All data from **your application**:

- **Instances** - Each connected WhatsApp
- **Messages** - History of sent messages
- **Labels** - Labels/markings
- **Settings** - Webhooks, events, etc.

### Main Tables

#### 1. `instances` table

**What it is**: The most important table! Each line is a connected WhatsApp.

**Saved information**:
- **id**: Unique identifier (CPF type)
- **name**: Friendly name (e.g. "sales", "support")
- **token**: Instance access key
- **webhook**: URL to receive events
- **jid**: WhatsApp number (ex: 5511999999999@s.whatsapp.net)
- **connected**: Are you connected? (true/false)
- **qrcode**: QR Code to connect
- **events**: Which events do you want to receive

**Advanced Settings**:
- **always_online**: Always appear online
- **reject_call**: Automatically reject calls
- **read_messages**: Mark messages as read
- **ignore_groups**: Ignore group messages
- **ignore_status**: Ignore status/stories

#### 2. `messages` table

**What it is**: Message history (optional, can be disabled).

**Saved information**:
- **id**: Unique identifier
- **message_id**: ID of the message on WhatsApp
- **timestamp**: When it was sent
- **status**: Status (sent, delivered, read)
- **source**: Which instance it came from

💡 **Tip**: By default, we do not save the full content of messages due to space issues.

#### 3. `labels` table

**What it is**: WhatsApp tags/tags.

**Saved information**:
- **id**: Unique identifier
- **instance_id**: Of which instance
- **label_name**: Name of the label (ex: "VIP Customer")
- **label_color**: Label color (0-19)

---

## Main Tables

### Visual Structure
```
┌──────────────┐
│  instances   │  (Tabela Principal)
│              │
│ - id         │◄─────────┐
│ - name       │          │
│ - token      │          │  Relacionamento
│ - connected  │          │
└──────────────┘          │
                       │
           ┌──────────────┴──────────────┐
           │                             │
    ┌──────▼──────┐             ┌───────▼──────┐
    │  messages   │             │   labels     │
    │             │             │              │
    │ - id        │             │ - id         │
    │ - source ───┼─────┐       │ - instance_id│───┐
    │   (FK)      │     │       │   (FK)       │   │
    └─────────────┘     │       └──────────────┘   │
                        │                           │
                        └────── Aponta para ────────┘
                              instances.id
```
**FK = Foreign Key**
- Means it points to another table
- As a "link" between tables

### When Deleting an Instance

If you delete an instance, it automatically deletes:
- ✅ All messages from this instance
- ✅ All labels for this instance

This is called **cascading deletion** - like a domino effect!

---

## How Data Reports

### Practical Example

Imagine you have:

**1 Instance**:
```
ID: abc-123
Nome: vendas
Token: token-vendas-123
```
**3 Messages from this instance**:
```
Mensagem 1: source = abc-123
Mensagem 2: source = abc-123
Mensagem 3: source = abc-123
```
**2 Labels for this instance**:
```
Label 1: instance_id = abc-123
Label 2: instance_id = abc-123
```
If you delete the `abc-123` instance:
- ❌ Instance deleted
- ❌ 3 messages automatically deleted
- ❌ 2 labels automatically deleted

---

##Configuration

### Environment Variables
```env
# Auth Bank (WhatsApp Data)
POSTGRES_AUTH_DB=postgresql://user:pass@localhost:5432/evogo_auth

# Users Bank (API Data)
POSTGRES_USERS_DB=postgresql://user:pass@localhost:5432/evogo_users
```
### Automatic Table Creation

When you start Converso Whatsapp Api GO for the first time:

1. System checks if the tables exist
2. If it doesn't exist, it automatically creates
3. If it exists, just connect
4. **Never remove or alter existing tables** (safe!)

This is called **Auto-Migration** (automatic migration).

---

## Good Practices

### 1. Make Regular Backups

**Recommended**: Automatic daily backup
```bash
# Auth bank backup (CRITICAL!)
pg_dump -U postgres evogo_auth > backup_auth_$(date +%Y%m%d).sql

# User database backup
pg_dump -U postgres evogo_users > backup_users_$(date +%Y%m%d).sql
```
💡 The **Auth** backup is more critical as it contains the encryption keys!

### 2. Monitor Space

Tables grow over time:

| Table | Growth |
|--------|-------------|
| **messages** | Fast (if saving messages) |
| **instances** | Slow |
| **labels** | Slow |
| **whatsmeow_***| Medium |

**Recommendation**: Clean up old messages regularly.

### 3. Connection Pooling

**What it is**: Reuse bank connections instead of opening/closing them all the time.

**Recommended settings**:

**Development** (local computer):
- Maximum 20 simultaneous connections
- 5 stand-by connections

**Production** (server):
- Maximum 100 simultaneous connections
- 25 stand-by connections

### 4. Performance Indexes

**What are indexes**: Like a book index - helps you find things faster!

**Important indices already created**:
- `instances.name` - Search by name
- `instances.token` - Search by token
- `messages.source` - Fetch messages from an instance
- `labels.instance_id` - Search for labels from an instance

### 5. Data Cleansing

**Recommendations**:
```bash
# Delete messages older than 90 days
DELETE FROM messages WHERE timestamp < NOW() - INTERVAL '90 days';

# Delete instances that have been disconnected for more than 30 days
DELETE FROM instances 
WHERE connected = false 
AND updated_at < NOW() - INTERVAL '30 days';
```
---

## Troubleshooting

### Error: "too many connections"

**Problem**: Too many open connections to the bank.

**Solutions**:
1. Check how many connections PostgreSQL allows
2. Reduce the number of maximum connections in Converso Whatsapp Api GO
3. Increase the limit in PostgreSQL
```bash
# View current limit
psql -c "SHOW max_connections;"

# Increase to 200 (edit postgresql.conf)
max_connections = 200
```
### Error: "table does not exist"

**Problem**: Table was not created.

**Solution**: Restart the application. It creates the tables automatically.

### Bank growing a lot

**Problem**: Database is taking up too much space.

**Diagnosis**:
```sql
-- Ver tamanho de cada tabela
SELECT 
  tablename,
  pg_size_pretty(pg_total_relation_size(tablename::text)) as size
FROM pg_tables
WHERE schemaname = 'public'
ORDER BY pg_total_relation_size(tablename::text) DESC;
```
**Solution**: Clear old messages or disable message saving.

### Slow queries

**Problem**: Operations taking too long.

**Solution**: An index is probably missing. Consult the DBA (database administrator).

---

## Visual Summary

### Separation of Responsibilities
```
┌────────────────────────┐         ┌────────────────────────┐
│   Banco Auth           │         │   Banco Users          │
│   (evogo_auth)         │         │   (evogo_users)        │
├────────────────────────┤         ├────────────────────────┤
│                        │         │                        │
│ WhatsApp               │         │ Sua Aplicação          │
│ Dados Técnicos         │         │ Dados de Negócio       │
│                        │         │                        │
│ • Chaves cripto        │         │ • Instâncias           │
│ • Sessões              │         │ • Mensagens            │
│ • Device info          │         │ • Labels               │
│ • Contatos             │         │ • Webhooks             │
│                        │         │ • Configurações        │
└────────────────────────┘         └────────────────────────┘
         ▲                                   ▲
         │                                   │
         └───────── Gerenciado por ──────────┘
                   Converso Whatsapp Api GO
```
### Data Flow
```
1. Usuário cria instância
   ↓
2. Salvo em: users → instances

3. Usuário conecta WhatsApp
   ↓
4. WhatsApp salva sessão em: auth → whatsmeow_device

5. Mensagem enviada
   ↓
6. Salvo em: users → messages

7. Label criada
   ↓
8. Salvo em: users → labels
```
---

## Quick Summary

| Concept | Explanation |
|----------|--------------------------|
| **2 Banks** | Auth (WhatsApp) + Users (API) |
| **Auto-Migration** | Automatically creates tables |
| **Waterfall** | Delete instance → deletes everything related |
| **Backup** | Critical for Auth (crypto keys) |
| **Indices** | Make searches faster |

**Remember**:
- 🔐 Bank Auth = WhatsApp Data (critical!)
- 📊 Banco Users = Data from your application
- 💾 Take regular backup
- 🧹 Clean old data
- 📈 Monitor growth

---

**Documentation Converso Whatsapp Api GO v1.0**