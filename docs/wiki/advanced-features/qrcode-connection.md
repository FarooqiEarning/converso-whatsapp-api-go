# QR Code Connection

How the authentication process via QR Code works in Converso Whatsapp Api GO.

## 📋 Index

- [Overview](#overview)
- [Connection Flow](#connection-flow)
- [QR Code Generation](#qr-code-generation)
- [QR Code Reading](#qr-code-reading)
- [Pairing by Code](#pairing-by-code)
- [Connection States](#connection-states)
- [Automatic Reconnection](#automatic-reconnection)
- [Troubleshooting](#troubleshooting)
- [Good Practices](#good-practices)

---

## Overview

Converso Whatsapp Api GO uses the WhatsApp Multi-Device protocol to authenticate instances. The process is based on QR Code, similar to WhatsApp Web.

### How It Works

1. **Generate QR Code**: Converso Whatsapp Api GO creates a unique code
2. **Scan**: You scan the code with WhatsApp on your cell phone
3. **Pairing**: WhatsApp and Converso Whatsapp Api GO exchange encryption keys
4. **Active Session**: Connection established and saved in the database

### Why QR Code?

**Advantages**:
- ✅ Secure: cryptographic keys exchanged securely
- ✅ No password or phone number required
- ✅ Supports multiple devices connected simultaneously
- ✅ Simple and fast process

**Important**: WhatsApp does not offer login with username and password for APIs. Authentication is exclusively via QR Code or pairing code.

---

## Connection Flow

### Complete Diagram
```
┌──────────────┐                                        ┌──────────────┐
│ Converso Whatsapp Api GO │                                        │  WhatsApp    │
│   Client     │                                        │   Servers    │
└──────┬───────┘                                        └──────┬───────┘
       │                                                       │
       │ 1. POST /instance/connect                            │
       │────────────────────────┐                             │
       │                        │                             │
       │ 2. StartClient()       │                             │
       │<───────────────────────┘                             │
       │                                                       │
       │ 3. Connect WebSocket                                 │
       │──────────────────────────────────────────────────────>│
       │                                                       │
       │ 4. Request QR Code                                   │
       │──────────────────────────────────────────────────────>│
       │                                                       │
       │ 5. QR Code Data (ref + public key)                   │
       │<──────────────────────────────────────────────────────│
       │                                                       │
       │ 6. Generate PNG QR Code                              │
       │────────────┐                                          │
       │            │                                          │
       │<───────────┘                                          │
       │                                                       │
       │ 7. Save QR to Database (base64|text)                 │
       │────────────┐                                          │
       │            │                                          │
       │<───────────┘                                          │
       │                                                       │
       │ 8. Emit QR_CODE Event                                │
       │────────────┐                                          │
       │            │ (Webhook/WebSocket)                      │
       │<───────────┘                                          │
       │                                                       │
┌──────▼───────┐                                              │
│    User      │                                              │
│ (Smartphone) │                                              │
└──────┬───────┘                                              │
       │                                                       │
       │ 9. Open WhatsApp App                                 │
       │    → Linked Devices                                  │
       │    → Scan QR Code                                    │
       │                                                       │
       │ 10. Send Pairing Data (encrypted)                    │
       │──────────────────────────────────────────────────────>│
       │                                                       │
       │ 11. Pairing Success                                  │
       │<──────────────────────────────────────────────────────│
       │                                                       │
┌──────▼───────┐                                              │
│ Converso Whatsapp Api GO │                                              │
└──────┬───────┘                                              │
       │                                                       │
       │ 12. Receive Pairing Success Event                    │
       │<──────────────────────────────────────────────────────│
       │                                                       │
       │ 13. Generate Identity & Pre-Keys                     │
       │────────────┐                                          │
       │            │                                          │
       │<───────────┘                                          │
       │                                                       │
       │ 14. Save Session to Database                         │
       │────────────┐                                          │
       │            │ (JID, Keys, Device Info)                │
       │<───────────┘                                          │
       │                                                       │
       │ 15. Update Instance (connected=true, jid=...)        │
       │────────────┐                                          │
       │            │                                          │
       │<───────────┘                                          │
       │                                                       │
       │ 16. Emit CONNECTED Event                             │
       │────────────┐                                          │
       │            │                                          │
       │<───────────┘                                          │
       │                                                       │
       │ 17. Start Message Sync                               │
       │<─────────────────────────────────────────────────────>│
       │                    (bidirectional)                    │
       │                                                       │
```
### Detailed Steps

#### 1. Connect Instance

**API Call**:
```bash
POST /instance/connect
{
  "instanceName": "vendas"
}
```
**Actions**:
- Checks if instance exists in the database
- Start goroutine with whatsmeow client
- Establishes WebSocket with WhatsApp servers

#### 2. QR Code Request

Converso Whatsapp Api GO asks WhatsApp for a unique QR code, which contains:
- **Ref**: Unique reference that identifies this connection attempt
- **Public Key**: Public key to initiate encrypted pairing

#### 3. QR Image Generation

**Text format in QR Code**:
```
versão@ref,chave_pública,segredo,dados_adicionais
```
**Example**:
```
2@ABC123DEF456,GHI789JKL012MNO345,PQR678STU901VWX234,YZA567
```
**Storage**:
The QR Code is converted into a PNG image, encoded in base64 and saved in the database along with the original text.

#### 4. QR Code Display

**Via browser**:
```
GET /instance/qr?instanceName=vendas
```
**HTML response**:
```html
<img src="data:image/png;base64,iVBORw0KGgoAAAANSUhEUg..." />
```
**Via JSON API**:
```bash
GET /instance/qr?instanceName=vendas
```

```json
{
  "qrcode": "iVBORw0KGgoAAAANSUhEUgAA...",
  "code": "2@ABC123,DEF456,GHI789,JKL012"
}
```
#### 5. User Scans

**On smartphone**:
1. Open WhatsApp
2. Menu → Connected devices
3. Connect a device
4. Scan QR Code

**WhatsApp sends**:
- Device public keys
- JID (WhatsApp ID) of the number
- Device info (model, OS)

#### 6. Pairing Complete

After the user scans the QR Code:

1. **Converso Whatsapp Api GO receives confirmation** from WhatsApp
2. **Session is saved** in the database with:
   - Identity keys
   - Pre-generated keys
   - JID (WhatsApp identifier)
   - Device information
3. **Instance marked as connected**
4. **CONNECTED Event** is published

---

##QR Code generation

### QR Code Event

When a QR Code is generated:

1. **QR Code Text** is received from WhatsApp
2. **PNG Image** is created from the text
3. **Saved in the database** in base64 format
4. **QR_CODE Event** is published to configured webhooks/websockets

### QR Format

**Structure**:
```
version@ref,pub_key,secret,adv
```
**Components**:
- `version`: Protocol version (usually `2`)
- `ref`: Unique reference (identifies this pairing attempt)
- `pub_key`: Server public key
- `secret`: Shared secret
- `adv`: Advertising data (device info)

**Actual example**:
```
2@12345abcdef,67890ghijk,lmnop12345,qrstu67890
```
### Expiration

**Lifetime**: ~40 seconds

**After expiration**:
- Whatsmeow issues new event QR
- New QR Code is generated
- Repeats until `max_attempts` (default: 5 attempts)

**Timeout event**:
```go
case *events.QRTimeout:
    logger.Warn("QR Code expired, generating new one...")
```
---

## QR Code reading

### HTTP Endpoint

**Get QR Code via API**:
```bash
GET /instance/qr?instanceName=vendas
```
**Response (JSON)**:
```json
{
  "qrcode": "iVBORw0KGgoAAAANSUhEUgAABAA...",
  "code": "2@12345abcdef,67890ghijk,lmnop12345,qrstu67890"
}
```
**Response (HTML)** - If you accept `text/html`:
```html
<!DOCTYPE html>
<html>
<head><title>QR Code - vendas</title></head>
<body>
    <h1>QR Code - Instância: vendas</h1>
    <img src="data:image/png;base64,iVBORw0KG..." />
    <p>Escaneie com WhatsApp</p>
</body>
</html>
```
### Via WebSocket

**Connect**:
```javascript
const ws = new WebSocket('ws://localhost:4000/ws?token=TOKEN&instanceId=vendas');

ws.onmessage = (event) => {
    const data = JSON.parse(event.data);
    
    if (data.queue === 'qrcode') {
        const payload = JSON.parse(data.payload);
        const qrBase64 = payload.qrcode;
        
        // Display QR Code
        document.getElementById('qr-img').src = 
            `data:image/png;base64,${qrBase64}`;
    }
};
```
### Via Webhook

**Configure webhook**:
```bash
POST /instance/connect
{
  "instanceName": "vendas",
  "webhookUrl": "https://meu-servidor.com/webhook",
  "subscribe": ["QRCODE"]
}
```
**Event received**:
```json
{
  "event": "QRCODE",
  "instance": "vendas",
  "data": {
    "qrcode": "iVBORw0KGgoAAAANSUhEUgA...",
    "code": "2@12345abcdef,67890ghijk,lmnop12345,qrstu67890"
  }
}
```
---

## Pairing by Code

### Alternative to QR Code

In addition to QR Code, it is possible to pair via **8-digit code**.

**Endpoint**:
```bash
POST /instance/pair
{
  "instanceName": "vendas",
  "phone": "5511999999999"
}
```
**Response**:
```json
{
  "pairingCode": "ABCD-1234"
}
```
### How to Use

**On smartphone**:
1. Open WhatsApp
2. Menu → Connected devices
3. Connect a device
4. Link with device code
5. Type `ABCD-1234`

**Advantages**:
- ✅ No need for camera/QR scanner
- ✅ Easy to share remotely

**Disadvantages**:
- ❌ Requires manual input
- ❌ Less visual than QR Code

### How It Works

Converso Whatsapp Api GO generates a unique 8-digit code and returns it in the API. This code is valid for a limited time and can be used once.

---

## Connection States

### State Machine
```
┌─────────────┐
│ CREATED     │ Instância criada, nunca conectada
└──────┬──────┘
       │ POST /instance/connect
       ▼
┌─────────────┐
│ CONNECTING  │ WebSocket iniciando
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ WAITING_QR  │ Aguardando usuário escanear
└──────┬──────┘
       │ Usuário escaneia QR
       ▼
┌─────────────┐
│ PAIRING     │ Trocando chaves criptográficas
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ OPEN        │ Conectado e autenticado
└──────┬──────┘
       │
       │ Erro de conexão ou logout
       ▼
┌─────────────┐
│ DISCONNECTED│
└─────────────┘
```
### Associated Events

#### QRCODE
```json
{
  "event": "QRCODE",
  "data": {
    "qrcode": "base64...",
    "code": "2@..."
  }
}
```
#### QR_TIMEOUT
```json
{
  "event": "QR_TIMEOUT",
  "data": {
    "attempts": 1,
    "maxAttempts": 5
  }
}
```
#### QR_SUCCESS
```json
{
  "event": "QR_SUCCESS",
  "data": {
    "jid": "5511999999999@s.whatsapp.net"
  }
}
```
#### CONNECTED
```json
{
  "event": "CONNECTED",
  "data": {
    "jid": "5511999999999@s.whatsapp.net",
    "name": "João Silva",
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```
---

## Automatic Reconnection

### After First Pairing

After the first successful pairing via QR Code:

1. **Session is saved** in PostgreSQL database
2. **Next Startup**: Session is loaded automatically
3. **Connects directly** without the need for a new QR Code

Converso Whatsapp Api GO maintains several tables to store session information and cryptographic keys required for reconnection.

### Reconnection Attempts

If a connection drops, Converso Whatsapp Api GO tries to automatically reconnect using an increasing interval strategy:

- Attempt 1: 2 seconds
- Attempt 2: 4 seconds
- Attempt 3: 8 seconds
- Attempt 4: 16 seconds
- Attempt 5: 32 seconds

### When a New QR Code is Needed

In some scenarios, it is necessary to generate a new QR Code:

- ❌ After explicit logout via API
- ❌ Manually removed device in WhatsApp app
- ❌ Session expired (more than 14 days offline)
- ❌ Account temporarily or permanently blocked

---

## Troubleshooting

### QR Code does not appear

**Diagnosis**:
```bash
GET /instance/logs/:instanceId?level=ERROR
```
**Common causes**:
1. Client not connected to WebSocket
2. Firewall blocking connection to WhatsApp servers
3. Instance already connected (does not need QR)

**Solution**:
```bash
# Force reconnection
POST /instance/reconnect
{
  "instanceName": "vendas"
}
```
### QR Code expires very quickly

**Cause**: Delay between generation and display.

**Solution**: Use WebSocket to receive QR in real time.
```javascript
const ws = new WebSocket('ws://localhost:4000/ws?token=TOKEN&instanceId=vendas');

ws.onmessage = (event) => {
    const data = JSON.parse(event.data);
    if (data.queue === 'qrcode') {
        // Show immediately
        showQRCode(data.payload.qrcode);
    }
};
```
### Scanned QR but did not connect

**Diagnosis**:
```bash
GET /instance/status?instanceName=vendas
```
**Expected response after scan**:
```json
{
  "connected": true,
  "loggedIn": true,
  "jid": "5511999999999@s.whatsapp.net"
}
```
**If it continues `connected: false`**:
1. Check error logs
2. Try logout and new QR
3. Check if WhatsApp is updated

### Error: "too many attempts"

**Cause**: QR Code has expired 5 times.

**Solution**:
```bash
# Disconnect
POST /instance/disconnect

# Wait 30 seconds

# Reconnect
POST /instance/connect
```
---

## Good Practices

### 1. Display QR in Real Time

Use WebSocket instead of polling:

**❌ Bad** (polling):
```javascript
setInterval(() => {
    fetch('/instance/qr?instanceName=vendas')
        .then(res => res.json())
        .then(data => showQR(data.qrcode));
}, 5000);  // A cada 5 segundos
```
**✅ Good** (WebSocket):
```javascript
const ws = new WebSocket('ws://localhost:4000/ws?token=TOKEN&instanceId=vendas');
ws.onmessage = (event) => {
    const data = JSON.parse(event.data);
    if (data.queue === 'qrcode') showQR(data.payload.qrcode);
};
```
### 2. Visual Feedback

Show connection status to the user:
```javascript
ws.onmessage = (event) => {
    const { queue } = JSON.parse(event.data);
    
    switch(queue) {
        case 'qrcode':
            showStatus('Escaneie o QR Code');
            break;
        case 'qr_success':
            showStatus('QR Code escaneado! Conectando...');
            break;
        case 'connected':
            showStatus('Conectado com sucesso!');
            break;
    }
};
```
### 3. Inactivity Timeout

Disconnect if QR is not scanned within a reasonable time:
```javascript
let qrTimeout;

ws.onmessage = (event) => {
    const data = JSON.parse(event.data);
    
    if (data.queue === 'qrcode') {
        // Cancels previous timeout
        clearTimeout(qrTimeout);
        
        // 2 minute timeout
        qrTimeout = setTimeout(() => {
            alert('QR Code expirou. Por favor, tente novamente.');
            ws.close();
        }, 120000);
    }
    
    if (data.queue === 'connected') {
        clearTimeout(qrTimeout);
    }
};
```
### 4. Validate Session Before Requesting QR
```bash
# Check status first
GET /instance/status?instanceName=vendas

# If already connected, no QR code is needed
# If disconnected but logged in, try to reconnect
# Only generate QR if you don't have a session
```
---

## Next Steps

- [Multi-Device](./multi-device.md) - Understand Multi-Device protocol
- [WhatsApp Instances](../core-concepts/instances.md) - Complete lifecycle
- [Events System](./events-system.md) - Receive connection events
- [Instances API](../api-guides/api-instances.md) - All endpoints

---

**Documentation generated for Converso Whatsapp Api GO v1.0**