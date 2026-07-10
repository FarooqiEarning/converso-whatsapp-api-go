# WhatsApp Multi-Device

Understand how WhatsApp's Multi-Device protocol works and how Converso Whatsapp Api GO uses it.

## 📋 Index

- [Overview](#overview)
- [Architecture](#architecture)
- [Signal Protocol](#signal-protocol)
- [Data Synchronization](#data-synchronization)
- [Encryption](#cryptography)
- [Limitations](#limitations)
- [Advantages](#advantages)
- [Comparison with Old Version](#comparison-with-old-version)

---

## Overview

WhatsApp **Multi-Device** is the protocol that allows you to connect up to 4 devices simultaneously, without the need for the cell phone to be online after the initial pairing.

### Before vs After

**Legacy (Old - Web WhatsApp)**:
```
┌─────────────┐
│  Celular    │ ◄── SEMPRE precisa estar online
│  (Primary)  │
└──────┬──────┘
       │
       │ Relay
       │
       ▼
┌──────────────┐
│ WhatsApp Web │ ◄── Depende 100% do celular
└──────────────┘
```
**Multi-Device (Current)**:
```
┌─────────────┐
│  Celular    │ ◄── Dispositivo principal
│  (Primary)  │
└──────┬──────┘
       │
       │ Peer-to-Peer Sync
       │
       ├────────────┬────────────┬────────────┐
       ▼            ▼            ▼            ▼
┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐
│WhatsApp  │ │CWA       │ │WhatsApp  │ │WhatsApp  │
│Desktop   │ │   GO     │ │Web       │ │Business  │
└──────────┘ └──────────┘ └──────────┘ └──────────┘

Todos funcionam INDEPENDENTEMENTE!
```
---

##Architecture

###Components

1. **Primary Device**
   - Cell phone with WhatsApp installed
   - Single source of truth for contacts and settings
   - Can work offline after initial sync

2. **Companion Devices**
   - WhatsApp Web, Desktop, Business API, Converso WhatsApp API GO
   - Up to 4 simultaneous devices
   - Work independently after pairing

3. **WhatsApp Servers**
   - Facilitate communication between devices
   - Store temporarily encrypted messages
   - Synchronize status between devices

### Communication Diagram
```
┌──────────────────────────────────────────────────────────┐
│                   WhatsApp Servers                       │
│  - Message Routing                                       │
│  - State Synchronization                                 │
│  - End-to-End Encryption Relay                           │
└───────────────────┬──────────────────────────────────────┘
                    │
         ┌──────────┼──────────┬──────────┬──────────┐
         │          │          │          │          │
         ▼          ▼          ▼          ▼          ▼
    ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐
    │Primary │ │Device 1│ │Device 2│ │Device 3│ │Device 4│
    │(Phone) │ │Desktop │ │Whatsapp│ │   Web  │ │Business│
    └────────┘ └────────┘ └────────┘ └────────┘ └────────┘
         │          │          │          │          │
         └──────────┴──────────┴──────────┴──────────┘
                    │
            Direct Peer Sync
         (quando ambos online)
```
### Operation

**Send Message**:
1. Device 1 (Converso Whatsapp Api GO) sends encrypted message to WhatsApp servers
2. Servers forward to recipient
3. Servers **also** synchronize with the sender's other devices
4. Primary device and other companion devices receive copy

**Receive Message**:
1. WhatsApp servers receive messages intended for your number
2. Servers replicate to **all connected devices** simultaneously
3. Each device decrypts independently

---

## Signal Protocol

### What is Signal Protocol?

**Signal Protocol** is the end-to-end encryption protocol (E2EE) used by WhatsApp Multi-Device.

**Created by**: Open Whisper Systems (now Signal Foundation)

**Used in**:
- WhatsApp
- Signal Messenger
- Facebook Messenger (Secret Conversations)
- Google Messages (RCS)

### Signal Protocol Components

#### 1. Identity Keys

Each device has a unique key pair:
- **Public Key**: Shared with other devices
- **Private Key**: Never leaves the device, used for decryption

#### 2. Pre-Keys (Pre-generated Keys)

A set of 100 keys automatically generated when you connect a device for the first time. These keys allow other devices to initiate encrypted conversations with you, even when you are offline.

**Renewal**: New pre-keys are automatically generated as needed.

#### 3. Signed Pre-Keys

A special pre-key signed by your identity key, proving authenticity.

**Renewal**: Every 7 days.

#### 4. Session Keys

Unique keys for each conversation that change automatically with each message sent (a concept called "ratcheting").

**Security**: If a key is compromised, only that specific message is affected - previous and future messages remain secure (Forward Secrecy).

---

## Data Synchronization

### Synchronization Types

#### 1. Messages

**Initial History**:
- Last **3 months** of conversations
- Media: Thumbnails only (full media downloaded on-demand)

**New Messages**:
- Synchronized in real time
- All devices receive simultaneously

#### 2. Contacts

**Synchronization**:
- Complete list of cell phone contacts
- Automatically updated when a contact changes name or number

#### 3. Groups

**Synchronized information**:
- List of all groups you participate in
- Metadata (name, description, photo, list of participants)
- Settings (Muted, Pinned)

#### 4. Chats

**Synchronized states**:
- Pinned chats
- Archived chats
- Muted chats
- Read/unread messages

#### 5. Settings

**Synchronized**:
- Profile photo
- Display name
- Message (status text)
- Privacy Settings

**NOT synced**:
- Notifications (device specific)
- Theme/appearance (device specific)

### History Sync Request

**History request** (implemented via API):
```bash
POST /chat/history-sync-request
{
  "messageInfo": {
    "Chat": "5511999999999@s.whatsapp.net",
    "IsFromMe": false,
    "IsGroup": false,
    "ID": "3EB0C5A277F7F9B6C599",
    "Timestamp": "2025-11-11T10:00:00Z"
  },
  "count": 50
}
```
**Parameters**:
- `messageInfo`: Reference message (starting point)
- `count`: Number of messages to search (max 100)

**Use**: Load old messages from a conversation.

---

## Encryption

### End-to-End Encryption

All messages are encrypted on the sender's device and can only be decrypted on the recipient's device.

**Important**: WhatsApp servers cannot read the content of messages - they only facilitate the delivery of encrypted data.

### CryptoFlow
```
┌────────────┐                                  ┌────────────┐
│  Remetente │                                  │Destinatário│
│  (Device)  │                                  │  (Device)  │
└─────┬──────┘                                  └──────┬─────┘
      │                                                │
      │ 1. Mensagem: "Olá!"                            │
      │──────────┐                                     │
      │          │                                     │
      │ 2. Criptografa com Session Key                │
      │<─────────┘                                     │
      │                                                │
      │ 3. Envia encrypted blob                       │
      │───────────────────────────────────────────────>│
      │        (via WhatsApp Servers)                  │
      │                                                │
      │                                                │ 4. Descriptografa
      │                                                │────────────┐
      │                                                │            │
      │                                                │ 5. "Olá!"  │
      │                                                │<───────────┘
      │                                                │
```
### Security Check

**Safety Number**:
- It is a 60-digit code unique to each conversation
- Compare participants' identity keys
- Changes if one of the participants changes devices

**How to verify on WhatsApp**:
1. Open the conversation
2. Tap the contact name
3. Select "Encryption"
4. Compare the code with the contact in person or through another secure channel

---

## Limitations

### Device Limit

**Maximum**: 4 companion devices + 1 primary device (cell phone).

**Example**:
- ✅ Cell phone (Primary)
- ✅ WhatsApp Web (Device 1)
- ✅ WhatsApp Desktop (Device 2)
- ✅ Converso WhatsApp API GO (Device 3)
- ✅ WhatsApp Business API (Device 4)
- ❌ Other device → Error: "Maximum devices reached"

**Solution**: Disconnect a device before connecting a new one.

### Limited History

**Initial sync**: Last **3 months** only.

**Older messages**:
- They are not automatically synchronized
- Can be searched via History Sync Request (if available)
- Full media is not transferred (thumbnails only)

### Calls

**Current limitation**: Converso Whatsapp Api GO **does not support answering** voice/video calls.

**Supported**:
- ✅ Receive call notification (`CALL` event)
- ✅ Automatically reject call

**NOT supported**:
- ❌ Answer call
- ❌ Real-time audio/video

### Session Expires

**Inactivity**: If device is offline for **>14 days**, session expires.

**Solution**: New pairing via QR Code required.

---

##Advantages

### 1. Cell Phone Independence

**Converso Whatsapp Api GO works even with offline cell phones** (after initial synchronization).

**Use cases**:
- Cell phone without battery
- Cell phone without internet
- International travel (cell phone turned off)

### 2. Real-Time Synchronization

**All messages** appear on all devices simultaneously.

**Example**:
- Send a message on Converso Whatsapp Api GO
- Appears instantly on WhatsApp Web
- Appearances on cell phone
- Appearances on Desktop

### 3. Multiple Simultaneous Accounts

**With Docker containers**, you can have **N instances** of Converso Whatsapp Api GO, each connected to a different WhatsApp number:
```bash
docker run -d --name evo-vendas converso-whatsapp-api-go
docker run -d --name evo-suporte converso-whatsapp-api-go
docker run -d --name evo-marketing converso-whatsapp-api-go
```
Each container = 1 separate WhatsApp number.

### 4. High Availability

**Redundancy**: If one device fails, others continue to work.

**Load Balancing**: Distribute load between multiple Converso Whatsapp Api GO instances.

---

## Comparison with Old Version

| Appearance | Legacy (Web WhatsApp) | Multi-Device (Current) |
|---------|----------------------|----------------------|
| **Does cell phone need to be online?** | ✅ Yes, always | ❌ No (after pairing) |
| **Encryption** | E2EE | E2EE (enhanced) |
| **Synchronization** | Relay via cell phone | Peer-to-peer + servers |
| **History** | Depends on the cell phone | 3 months synchronized |
| **Latency** | High (2 hops) | Low (direct) |
| **Simultaneous devices** | 1 (Web) | 4 companions |
| **Calls** | Not supported | Not supported* |
| **Media** | Relay via cell phone | Direct download |

*Calls not supported on companion devices (WhatsApp limitation).

---

## Next Steps

- [QR Code Connection](./qrcode-connection.md) - Pairing process
- [Events System](./events-system.md) - Receive Multi-Device events
- [WhatsApp instances](../core-concepts/instances.md) - Device management
- [Database](../core-concepts/database.md) - Session storage

---

**Documentation generated for Converso Whatsapp Api GO v1.0**