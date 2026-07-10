# EventSystem

Complete real-time notification system from Converso Whatsapp Api GO. Receive WhatsApp events through multiple channels: Webhooks, RabbitMQ, NATS and WebSocket.

## 📋 Index

- [Overview](#overview)
- [Available Channels](#available-channels)
- [Webhook](#webhook)
- [RabbitMQ](#rabbitmq)
- [NATS](#nats)
- [WebSocket](#websocket)
- [Configuration](#configuration)
- [Types of Events](#types-of-events)
- [Payload Format](#payload-format)
- [Multiple Simultaneous Channels](#multiple-simultaneous-channels)
- [Practical Examples](#practical-examples)

---

## Overview

Converso Whatsapp Api GO sends WhatsApp event notifications in real time through different communication channels:

- **Webhook (HTTP POST)**: Ideal for simple integration with external APIs
- **RabbitMQ (AMQP)**: Message broker for enterprise architectures and reliable queues
- **NATS**: Lightweight message broker for high-performance communication
- **WebSocket**: Persistent connection for dashboards and web applications

You can activate multiple channels simultaneously - events will be sent to all configured channels.

### Architecture
```
┌─────────────────────────────────────────────────────────┐
│                    WhatsApp Event                        │
│                  (mensagem recebida)                     │
└────────────────────┬────────────────────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────────────────────┐
│               Whatsmeow Event Handler                    │
│         (detecta evento do WhatsApp)                     │
└────────────────────┬────────────────────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────────────────────┐
│                Event Router/Dispatcher                   │
│           (filtra eventos subscritos)                    │
└─────┬──────┬──────┬──────┬────────────────────────────┘
      │      │      │      │
      │      │      │      │
      ▼      ▼      ▼      ▼
   ┌────┐ ┌────┐ ┌────┐ ┌─────┐
   │Web │ │AMQP│ │NATS│ │Web  │
   │hook│ │MQ  │ │    │ │Socket│
   └─┬──┘ └─┬──┘ └─┬──┘ └──┬──┘
     │      │      │       │
     │      │      │       │
     ▼      ▼      ▼       ▼
  ┌────┐ ┌────┐ ┌────┐ ┌─────┐
  │HTTP│ │Queue│ │Topic│ │WS   │
  │POST│ │     │ │     │ │Conn │
  └────┘ └────┘ └────┘ └─────┘
```
---

##Available Channels

### Channel Comparison

| Producer | Latency | Throughput | Persistence | Complexity | Use Case |
|----------|----------|------------|--------------|--------------|-------------|
| **Webhook** | Low | Average | No | Low | Simple integration with APIs |
| **RabbitMQ** | Average | High | Yes | High | Distributed architectures, queues |
| **NATS** | Very Low | Very High | Optional | Average | Real-time, pub/sub, microservices |
| **WebSocket** | Very Low | High | No | Average | Web applications, dashboards |

---

##Webhook

### Overview

Sends events via HTTP POST to a URL you configure. It is the simplest method to integrate Converso Whatsapp Api GO with your applications.

###Features

- **Automatic retry**: 5 attempts with a 30 second interval between each attempt
- **Timeout**: Configurable
- **Content-Type**: `application/json`
- **Method**: HTTP POST

### Configuration

**Environment Variables**:
```env
# Global webhook (receives events from all instances)
WEBHOOK_URL=https://meu-servidor.com/webhook
```
**Per instance** (via Connect):
```bash
curl -X POST http://localhost:4000/instance/connect \
  -H "apikey: token-da-instancia" \
  -H "Content-Type: application/json" \
  -d '{
    "webhookUrl": "https://meu-servidor.com/webhook-vendas",
    "subscribe": ["MESSAGE", "READ_RECEIPT", "GROUP", "CALL"],
    "rabbitmqEnabled": "disabled",
    "websocketEnable": "disabled",
    "natsEnabled": "disabled"
  }'
```
> **Note**: The instance is identified by the token in the `apikey` header, not by `instanceName` in the body.

### Operation

When an event occurs on WhatsApp:

1. **Global Webhook**: If configured via `WEBHOOK_URL`, all events are sent to this URL
2. **Webhook per Instance**: If configured in `POST /instance/connect`, events from that instance go to the specific URL
3. **Automatic Retry**: If the request fails, Converso Whatsapp Api GO tries again up to 5 times
4. **Interval**: 30 seconds between each attempt

### HTTP Request

**Headers**:
```
POST /webhook HTTP/1.1
Host: meu-servidor.com
Content-Type: application/json
```
**Body**:
```json
{
  "event": "MESSAGE",
  "instance": "vendas",
  "data": {
    "key": {
      "remoteJid": "5511999999999@s.whatsapp.net",
      "fromMe": false,
      "id": "3EB0C5A277F7F9B6C599"
    },
    "message": {
      "conversation": "Olá!"
    },
    "messageTimestamp": "1699999999"
  }
}
```
### Implementation on the Receiving Server

**Node.js (Express)**:
```javascript
const express = require('express');
const app = express();

app.use(express.json());

app.post('/webhook', (req, res) => {
    const { event, instance, data } = req.body;
    
    console.log(`Evento recebido: ${event} da instância ${instance}`);
    console.log('Dados:', JSON.stringify(data, null, 2));
    
    // Process event
    if (event === 'MESSAGE') {
        const message = data.message.conversation;
        const from = data.key.remoteJid;
        console.log(`Mensagem de ${from}: ${message}`);
    }
    
    // IMPORTANT: Return 200 OK quickly
    res.status(200).json({ received: true });
});

app.listen(3000, () => console.log('Webhook server rodando na porta 3000'));
```
**Python (Flask)**:
```python
from flask import Flask, request, jsonify

app = Flask(__name__)

@app.route('/webhook', methods=['POST'])
def webhook():
    data = request.json
    event = data.get('event')
    instance = data.get('instance')
    payload = data.get('data')
    
    print(f"Evento recebido: {event} da instância {instance}")
    
    if event == 'MESSAGE':
        message = payload.get('message', {}).get('conversation')
        from_jid = payload.get('key', {}).get('remoteJid')
        print(f"Mensagem de {from_jid}: {message}")
    
    return jsonify({'received': True}), 200

if __name__ == '__main__':
    app.run(port=3000)
```
---

## RabbitMQ

### Overview

Publishes events to RabbitMQ (AMQP) queues. Ideal for distributed architectures that need reliable and persistent queues.

###Features

- **Durable queues**: Messages are not lost even after server restart
- **High availability**: Automatic replication between nodes
- **Automatic retry**: 3 attempts with increasing interval
- **Delivery confirmations**: Guarantee that the message was received
- **Heartbeat**: Connection monitoring every 30 seconds
- **Automatic reconnection**: Automatically reconnects in case of failure

### Configuration

**Environment Variables**:
```env
# RabbitMQ connection URL
AMQP_URL=amqp://user:password@localhost:5672/

# Enable RabbitMQ Global
AMQP_GLOBAL_ENABLED=true

# Global events (fallback mode)
AMQP_GLOBAL_EVENTS=MESSAGE,SEND_MESSAGE,GROUP,CALL

# Specific events (priority over global)
AMQP_SPECIFIC_EVENTS=message,sendmessage,groupinfo,calloffer
```
### Types of Queues

#### Mode 1: AMQP_SPECIFIC_EVENTS (Recommended)

Creates specific queues for exact events:
```env
AMQP_SPECIFIC_EVENTS=message,sendmessage,receipt,presence
```
**Queues created**:
- `message` - Messages received
- `sendmessage` - Messages sent
- `receipt` - Read receipts
- `presence` - Online/offline status

#### Mode 2: AMQP_GLOBAL_EVENTS (Fallback)

Maps global events to multiple queues:
```env
AMQP_GLOBAL_EVENTS=MESSAGE,CALL,CONNECTION
```
**Event Mapping**:
- `MESSAGE` → `message` queue
- `SEND_MESSAGE` → `sendmessage` queue
- `READ_RECEIPT` → `receipt` queue
- `PRESENCE` → `presence` queue
- `CALL` → queues `calloffer`, `callaccept`, `callterminate`
- `CONNECTION` → queues `connected`, `disconnected`, `loggedout`
- `GROUP` → queues `groupinfo`, `joinedgroup`
- `QRCODE` → queues `qrcode`, `qrtimeout`, `qrsuccess`

### Queue Properties

RabbitMQ queues created by Converso Whatsapp Api GO are configured with:

- **Quorum queues**: Automatic replication for high availability
- **Durability**: Messages persist after server restart
- **Persistence**: All messages are marked as persistent

### Consuming Messages

**Go (amqp091-go)**:
```go
package main

import (
    "fmt"
    "log"
    amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
    conn, err := amqp.Dial("amqp://user:password@localhost:5672/")
    if err != nil {
        log.Fatal(err)
    }
    defer conn.Close()

    ch, err := conn.Channel()
    if err != nil {
        log.Fatal(err)
    }
    defer ch.Close()

    msgs, err := ch.Consume(
        "message",  // queue
        "",         // consumer
        true,       // auto-ack
        false,      // exclusive
        false,      // no-local
        false,      // no-wait
        nil,        // args
    )
    if err != nil {
        log.Fatal(err)
    }

    forever := make(chan bool)

    go func() {
        for d := range msgs {
            fmt.Printf("Recebido: %s
", d.Body)
        }
    }()

    fmt.Println("Aguardando mensagens...")
    <-forever
}
```
**Python (pika)**:
```python
import pika
import json

connection = pika.BlockingConnection(
    pika.ConnectionParameters('localhost'))
channel = connection.channel()

def callback(ch, method, properties, body):
    data = json.loads(body)
    print(f"Evento recebido: {data}")
    
    if data.get('event') == 'MESSAGE':
        message = data.get('data', {}).get('message', {}).get('conversation')
        print(f"Mensagem: {message}")

channel.basic_consume(queue='message', on_message_callback=callback, auto_ack=True)

print('Aguardando mensagens...')
channel.start_consuming()
```
---

## NATS

### Overview

Posts events to NATS topics. Ideal for real-time communication with minimal latency.

###Features

- **Ultra-low latency**: Extremely fast communication
- **Native Pub/Sub**: Multiple consumers can receive the same event
- **Light and fast**: Lower overhead than RabbitMQ
- **Clustering**: Native support for distributed clusters

### Configuration
```env
# NATS connection URL
NATS_URL=nats://localhost:4222

# Enable NATS
NATS_ENABLED=true
```
### Topics

Events are published in topics in the format:
```
converso-whatsapp-api.{instance}.{event_type}
```
**Examples**:
- `converso-whatsapp-api.vendas.message` - Messages from the "sales" instance
- `converso-whatsapp-api.suporte.calloffer` - Calls from the "support" instance
- `converso-whatsapp-api.*.message` - Messages from all instances (wildcard)

### Consuming Events

**Go (nats.go)**:
```go
package main

import (
    "fmt"
    "log"
    "github.com/nats-io/nats.go"
)

func main() {
    nc, err := nats.Connect("nats://localhost:4222")
    if err != nil {
        log.Fatal(err)
    }
    defer nc.Close()

    // Subscribe to messaging events for all instances
    sub, err := nc.Subscribe("converso-whatsapp-api.*.message", func(m *nats.Msg) {
        fmt.Printf("Recebido no tópico %s: %s
", m.Subject, string(m.Data))
    })
    if err != nil {
        log.Fatal(err)
    }
    defer sub.Unsubscribe()

    // Keep running
    select {}
}
```
---

##WebSocket

### Overview

Sends events over a persistent WebSocket connection. Ideal for dashboards and web applications that require real-time updates.

###Features

- **Bidirectional connection**: Two-way communication
- **Low latency**: Perfect for real-time interfaces
- **Secure management**: Multiple simultaneous connections
- **Two modes**: Broadcast (all events) or specific per instance

### Connection Types

#### 1. Specific Connection (Per Instance)

Receives only events from one instance:
```
ws://localhost:4000/ws?token=TOKEN_DA_INSTANCIA&instanceId=vendas
```
#### 2. Broadcast Connection

Receives events from **all instances**:
```
ws://localhost:4000/ws?token=GLOBAL_API_KEY
```
### Connection Management

Converso Whatsapp Api GO automatically manages WebSocket connections:

- **Specific connections**: Each instance can have its own connection
- **Broadcast connections**: Receive events from all instances
- **Auto disconnect**: Detects and removes inactive connections
- **Thread-safe**: Multiple connections can be managed simultaneously

### JavaScript Client
```javascript
// Connect to specific instance
const token = 'token-da-instancia-vendas';
const instanceId = 'vendas';
const ws = new WebSocket(`ws://localhost:4000/ws?token=${token}&instanceId=${instanceId}`);

ws.onopen = () => {
    console.log('WebSocket conectado!');
};

ws.onmessage = (event) => {
    const data = JSON.parse(event.data);
    console.log('Evento recebido:', data.queue);
    console.log('Payload:', JSON.parse(data.payload));
    
    if (data.queue === 'message') {
        const message = JSON.parse(data.payload);
        console.log('Nova mensagem:', message.data.message.conversation);
    }
};

ws.onerror = (error) => {
    console.error('Erro no WebSocket:', error);
};

ws.onclose = () => {
    console.log('WebSocket desconectado');
    // Reconnect after 5 seconds
    setTimeout(() => {
        console.log('Reconectando...');
        // Create new connection
    }, 5000);
};
```
### Python Client
```python
import asyncio
import websockets
import json

async def listen_events():
    uri = "ws://localhost:4000/ws?token=TOKEN&instanceId=vendas"
    
    async with websockets.connect(uri) as websocket:
        print("WebSocket conectado!")
        
        async for message in websocket:
            data = json.loads(message)
            queue = data.get('queue')
            payload = json.loads(data.get('payload'))
            
            print(f"Evento: {queue}")
            
            if queue == 'message':
                msg_text = payload.get('data', {}).get('message', {}).get('conversation')
                print(f"Mensagem recebida: {msg_text}")

asyncio.run(listen_events())
```
---

##Configuration

### Complete Example (.env)
```env
# ===== WEBHOOK =====
WEBHOOK_URL=https://meu-servidor.com/webhook-global

# ===== RABBITMQ =====
AMQP_URL=amqp://admin:password@rabbitmq:5672/
AMQP_GLOBAL_ENABLED=true
AMQP_SPECIFIC_EVENTS=message,sendmessage,receipt,presence,calloffer

# ===== NATS =====
NATS_URL=nats://nats:4222
NATS_ENABLED=true

# ===== WEBSOCKET =====
# WebSocket is automatically enabled
# Visit: ws://localhost:4000/ws
```
### Configuration by Instance
```bash
curl -X POST http://localhost:4000/instance/connect \
  -H "apikey: token-da-instancia-vendas" \
  -H "Content-Type: application/json" \
  -d '{
    "webhookUrl": "https://meu-servidor.com/webhook-vendas",
    "subscribe": ["MESSAGE", "GROUP", "CALL"],
    "rabbitmqEnabled": "enabled",
    "websocketEnable": "disabled",
    "natsEnabled": "enabled"
  }'
```
**Behavior**:
- `rabbitmqEnabled: "enabled"` or `"disabled"` - Enables/disables RabbitMQ for this instance
- `websocketEnable: "disabled"` or other value - Enables/disables WebSocket
- `natsEnabled: "enabled"` or `"disabled"` - Enables/disables NATS
- `webhookUrl` - specific URL for this instance
- `subscribe` - Array with event categories: `MESSAGE`, `READ_RECEIPT`, `PRESENCE`, `HISTORY_SYNC`, `CHAT_PRESENCE`, `CALL`, `CONNECTION`, `QRCODE`, `LABEL`, `CONTACT`, `GROUP`, `NEWSLETTER`, or `ALL`

---

## Types of Events

### Categories vs Individual Events

Converso Whatsapp Api GO uses two levels of event classification:

**Event Categories** (used in `subscribe`):
- They are written in **UPPERCASE**: `MESSAGE`, `GROUP`, `CALL`, etc.
- Group multiple related events
- Used to filter which categories you want to receive in `subscribe`

**Individual Events** (names of events issued):
- They are written in **lowercase**: `message`, `groupinfo`, `calloffer`, etc.
- These are the specific events that you will receive in the webhook/queue
- Each category can generate multiple individual events

**Mapping example**:

| Category (`subscribe`) | Individual Events Issued |
|-----------------------|---------------------------------|
| `MESSAGE` | `Message` (event received in the webhook) |
| `SEND_MESSAGE` | `SendMessage` |
| `READ_RECEIPT` | `Receipt` |
| `GROUP` | `GroupInfo`, `JoinedGroup` |
| `CALL` | `CallOffer`, `CallAccept`, `CallTerminate` |
| `CONNECTION` | `Connected`, `Disconnected`, `LoggedOut` |
| `QRCODE` | `PairSuccess`, `Disconnected` (with QR) |
| `ALL` | All events |

**Practical example**:
```json
// In connect, you filter by category:
{
  "subscribe": ["MESSAGE", "GROUP", "CALL"]
}

// In the webhook, you receive the individual event:
{
  "event": "Message",  // ou "GroupInfo", "CallOffer", etc
  "data": { ... }
}
```
### Message Events

**Category**: `MESSAGE` and `SEND_MESSAGE`

- `Message` - Message received
- `SendMessage` - Message sent
- `Receipt` - Read confirmation (`READ_RECEIPT`)
- Reactions, edits, deletions of messages

### Group Events

**Category**: `GROUP`

- `GroupInfo` - Updated group information (name, description, participants)
- `JoinedGroup` - Bot added to a group

### Call Events

**Category**: `CALL`

- `CallOffer` - Incoming call
- `CallAccept` - Call accepted
- `CallTerminate` - Call terminated

### Connection Events

**Category**: `CONNECTION`

- `Connected` - Instance connected successfully
- `Disconnected` - Disconnected instance
- `LoggedOut` - Logout performed (by another session or WhatsApp)
- `TemporaryBan` - Account temporarily banned

### QR Code Events

**Category**: `QRCODE`

- `PairSuccess` - QR Code scanned successfully
- `Disconnected` - Disconnected (may include QR information)

### Attendance Events

**Category**: `PRESENCE` and `CHAT_PRESENCE`

- `Presence` - Online/offline contact status
- `ChatPresence` - Typing/recording audio

### Contact Events

**Category**: `CONTACT`

- `Contact` - Updated contact information
- `PushName` - Contact name changed

### Label Events

**Category**: `LABEL`

- `LabelEdit` - Label created/edited/deleted
- `LabelAssociationChat` - Label associated with chat
- `LabelAssociationMessage` - Label associated with the message

### Newsletter Events

**Category**: `NEWSLETTER`

- `NewsletterJoin` - Subscribed to newsletter
- `NewsletterLeave` - Newsletter left

### History Sync

**Category**: `HISTORY_SYNC`

- `HistorySync` - Phone history sync
- `OfflineSyncCompleted` - Offline sync completed

---

## Payload Format

> **📚 Detailed Webhooks Examples**
>
> For complete JSON examples of all webhook events, see our detailed documentation:
>
> 🔗 **[Webhook - Complete Examples (Notion)](https://atendai.notion.site/Webhook-11b50bf742da80d99acafe4d92ccd054?pvs=74)**
>
> This guide contains real-world payload examples for all types of events, including text messages, media, groups, calls, and more.

### Standard Structure
```json
{
  "event": "MESSAGE",
  "instance": "nome-da-instancia",
  "data": {
    // ...event-specific data
  }
}
```
### Example: Message Received
```json
{
  "event": "MESSAGE",
  "instance": "vendas",
  "data": {
    "key": {
      "remoteJid": "5511999999999@s.whatsapp.net",
      "fromMe": false,
      "id": "3EB0C5A277F7F9B6C599"
    },
    "message": {
      "conversation": "Olá! Gostaria de informações sobre produtos."
    },
    "messageTimestamp": "1699999999",
    "pushName": "João Silva"
  }
}
```
### Example: Created Group
```json
{
  "event": "GROUP_UPDATE",
  "instance": "suporte",
  "data": {
    "jid": "120363XXXXXXXXXX@g.us",
    "subject": "Suporte Técnico",
    "announce": false,
    "participants": [
      "5511999999999@s.whatsapp.net",
      "5511888888888@s.whatsapp.net"
    ]
  }
}
```
### Example: Incoming Call
```json
{
  "event": "CALL",
  "instance": "vendas",
  "data": {
    "id": "ABC123",
    "from": "5511999999999@s.whatsapp.net",
    "timestamp": "1699999999",
    "isVideo": false,
    "isGroup": false
  }
}
```
---

## Multiple Simultaneous Channels

### Scenario: All Channels Active
```env
# Enable all
WEBHOOK_URL=https://api.exemplo.com/webhook
AMQP_URL=amqp://localhost:5672/
AMQP_GLOBAL_ENABLED=true
NATS_URL=nats://localhost:4222
NATS_ENABLED=true
```

```bash
curl -X POST http://localhost:4000/instance/connect \
  -H "apikey: token-vendas" \
  -H "Content-Type: application/json" \
  -d '{
    "webhookUrl": "https://api.exemplo.com/webhook-vendas",
    "rabbitmqEnabled": "enabled",
    "websocketEnable": "disabled",
    "natsEnabled": "enabled",
    "subscribe": ["MESSAGE"]
  }'
```
**Result**: Upon receiving 1 message, the event will be sent to:
1. ✅ Global webhook (`WEBHOOK_URL`)
2. ✅ Instance webhook (`webhookUrl`)
3. ✅ RabbitMQ `message` queue
4. ✅ NATS Topic `converso-whatsapp-api.vendas.message`
5. ✅ Connected WebSocket clients

**Total**: **5 destinations** for the same event!

---

## Practical Examples

### 1. Basic Setup with Webhook
```bash
# .env
WEBHOOK_URL=https://meu-dominio.com/webhook

# Connect instance
curl -X POST http://localhost:4000/instance/connect \
  -H "Content-Type: application/json" \
  -H "apikey: token-bot-123" \
  -d '{
    "subscribe": ["MESSAGE"]
  }'

# Receiver server
node webhook-server.js
```
### 2. Distributed Architecture with RabbitMQ
```bash
# Docker Compose
docker run -d --name rabbitmq   -p 5672:5672   -p 15672:15672   rabbitmq:3-management

# .env
AMQP_URL=amqp://guest:guest@localhost:5672/
AMQP_GLOBAL_ENABLED=true
AMQP_SPECIFIC_EVENTS=message,sendmessage

# Consumer in Python
python rabbitmq-consumer.py
```
### 3. Real-Time Dashboard with WebSocket
```html
<!DOCTYPE html>
<html>
<head>
    <title>Converso Whatsapp Api GO Dashboard</title>
</head>
<body>
    <h1>Mensagens em Tempo Real</h1>
    <div id="messages"></div>

    <script>
        const ws = new WebSocket('ws://localhost:4000/ws?token=GLOBAL_API_KEY');
        
        ws.onmessage = (event) => {
            const data = JSON.parse(event.data);
            const payload = JSON.parse(data.payload);
            
            if (data.queue === 'message') {
                const message = payload.data.message.conversation;
                const from = payload.data.pushName;
                
                const div = document.getElementById('messages');
                div.innerHTML += `<p><strong>${from}:</strong> ${message}</p>`;
            }
        };
    </script>
</body>
</html>
```
### 4. Microservices with NATS
```bash
# Service 1: Process messages
nats-consumer-messages.py

# Service 2: Process calls
nats-consumer-calls.py

# Service 3: Analytics
nats-consumer-analytics.py

# Everyone consumes independently
```
---

## Good Practices

### 1. Choose the Appropriate Channel

**Webhook** is ideal for:
- Simple integration with existing APIs
- Applications that do not need complex delivery guarantees
- When you have control over the receiving server

**RabbitMQ** is ideal for:
- Distributed architectures with multiple consumers
- When you need to ensure that no messages are lost
- Systems that require high availability

**NATS** is ideal for:
- Real-time communication with minimal latency
- Microservices architectures
- When you need high volume of messages

**WebSocket** is ideal for:
- Dashboards and control panels
- Web applications that show real-time data
- When you need instant update on the interface

### 2. Subscribe Only to Necessary Events

Configure only the events that your application will actually process:
```javascript
// ❌ Avoid: subscribing to all events
{"subscribe": ["ALL"]}

// ✅ Better: specify only what you need
{"subscribe": ["MESSAGE", "GROUP_UPDATE"]}
```
### 3. Implement Idempotence

In cases of retry, the same event may be received more than once. Implement logic to avoid duplicate processing:
```python
processed_messages = set()

def process_event(message_id, content):
    # Check if it has already been processed
    if message_id in processed_messages:
        print(f"Evento {message_id} já processado, ignorando duplicata")
        return
    
    # Process the event
    print(f"Processando evento: {content}")
    
    # Mark as processed
    processed_messages.add(message_id)
```
### 4. Monitor Queues

**RabbitMQ**:
```bash
# Check queues
rabbitmqctl list_queues name messages consumers

# web interface
http://localhost:15672
```
**NATS**:
```bash
nats server list
nats sub "converso-whatsapp-api.>"
```
### 5. Configure Dead Letter Queue

For RabbitMQ, configure a Dead Letter Queue to capture events that could not be processed after multiple attempts. See the RabbitMQ documentation for configuration details.

---

## Troubleshooting

### Webhook is not being called

**Diagnosis**:
```bash
# Check instance logs
GET /instance/logs/:instanceId?level=ERROR
```
**Common causes**:
1. Invalid or inaccessible URL
2. Firewall blocking requests
3. Server not returning 2xx

**Solution**:
```bash
# Test URL manually
curl -X POST https://seu-webhook.com/endpoint   -H "Content-Type: application/json"   -d '{"test": true}'
```
### RabbitMQ does not connect

**Error**: `failed to connect to RabbitMQ`

**Solutions**:
1. Check if RabbitMQ is running: `docker ps | grep rabbitmq`
2. Test connection: `telnet localhost 5672`
3. Check credentials in `AMQP_URL`

### WebSocket constantly disconnects

**Causes**:
- Proxy/load balancer does not support WebSocket
- Idle connection timeout

**Solution (Nginx)**:
```nginx
location /ws {
    proxy_pass http://localhost:4000;
    proxy_http_version 1.1;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "upgrade";
    proxy_read_timeout 86400;  # 24 horas
}
```
---

## Next Steps

- [Media Storage](./media-storage.md) - MinIO/S3 for files
- [QR Code Connection](./qrcode-connection.md) - Authentication process
- [Multi-Device](./multi-device.md) - Multi-Device Support
- [Webhooks API](../api-guides/api-webhooks.md) - Configure webhooks via API

---

**Documentation generated for Converso Whatsapp Api GO v1.0**