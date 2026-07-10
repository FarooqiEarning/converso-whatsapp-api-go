# Call API

Endpoint documentation for managing WhatsApp calls.

## 📋 Index

- [Reject Call](#reject-call)

---

## Reject Call

Reject an incoming call on WhatsApp.

**Endpoint**: `POST /call/reject`

**Headers**:
```
Content-Type: application/json
apikey: SUA-CHAVE-API
```
**Body**:
```json
{
  "callCreator": "5511999999999@s.whatsapp.net",
  "callId": "ABC123XYZ"
}
```
**Parameters**:

| Field | Type | Mandatory | Description |
|-------|------|-------------|-----------|
| `callCreator` | string (JID) | ✅ Yes | JID of the caller |
| `callId` | string | ✅ Yes | Caller ID |

**Note**: Call data (`callCreator` and `callId`) are received via webhook when a call arrives. You must capture this data from the `call` event to use this endpoint.

**Successful Response (200)**:
```json
{
  "message": "success"
}
```
**Error Response (400)**:
```json
{
  "error": "invalid request body"
}
```
**Error Response (500)**:
```json
{
  "error": "instance not found"
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/call/reject \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "callCreator": "5511999999999@s.whatsapp.net",
    "callId": "ABC123XYZ"
  }'
```
---

## Complete Auto Reject Flow

### 1. Receive Call Event via Webhook

When someone calls your instance, you receive a webhook:
```json
{
  "event": "call",
  "instance": "minha-instancia",
  "data": {
    "id": "ABC123XYZ",
    "from": "5511999999999@s.whatsapp.net",
    "timestamp": "2025-11-11T10:30:00Z",
    "isVideo": false,
    "isGroup": false
  }
}
```
### 2. Automatically Reject

On your server that receives webhooks, when a call event arrives:
1. Capture the `id` and `from` of the event
2. Make a POST request to `/call/reject`
3. Use captured data as `callId` and `callCreator`

This way, calls are automatically rejected as soon as they arrive.

### 3. Selective Rejection

To reject calls from unauthorized numbers only:
1. Keep a list of allowed numbers
2. When receiving a call event, check whether the number is in the list
3. If not, reject the call using the `/call/reject` endpoint
4. If authorized, do nothing (let it ring)

---

## Use Cases

### 1. Reject All Calls

Useful for customer service accounts that only respond via messages:
1. Configure your webhook to receive call events
2. When you receive a `call` event, reject it immediately
3. Send a text message explaining that you are not answering calls

### 2. Business Hours

Reject calls outside working hours:
1. When receiving call event, check the current time
2. If it is outside business hours (e.g. Monday to Friday, 9am-6pm), reject
3. Send a message informing the opening hours

### 3. Reject Video Calls

Accept audio calls only:
1. Check the `isVideo` field in the call event
2. If `true`, reject the call
3. Send a message asking to call with voice call

---

## Limitations and Observations

### WhatsApp Limitations

1. **Unable to accept calls via API**: The WhatsApp Multi-Device API does not allow you to accept calls programmatically. You can only reject them.

2. **Group calls**: Group calls also trigger the event, but the `isGroup` field will be `true`.

3. **Timing**: Rejection must be done quickly. If it takes too long, the call may drop before rejection.

### Good Practices

1. **Always respond to the webhook quickly**: Reject the call in less than 2 seconds to avoid timeout.

2. **Send an explanatory message**: After rejecting, inform the user of the reason via text message.

3. **Rejected Call Log**: Keep record for analysis, saving date/time, number, caller ID and rejection reason.

4. **Error Handling**: Always handle possible rejection errors to prevent your webhook from crashing when it fails to reject a call.

---

## Common Error Codes

| Code | Error | Solution |
|--------|------|---------|
| 400 | `invalid request body` | Check JSON format |
| 500 | `instance not found` | Instance not connected |
| 500 | `error reject call` | Call does not exist or has already expired |

---

## Call Event Structure

When you receive a calling webhook, the structure is:
```json
{
  "event": "call",
  "instance": "minha-instancia",
  "data": {
    "id": "ABC123XYZ",
    "from": "5511999999999@s.whatsapp.net",
    "timestamp": "2025-11-11T10:30:00Z",
    "isVideo": false,
    "isGroup": false,
    "status": "ringing"
  }
}
```
**Fields**:
- `id`: unique ID of the call (use as `callId`)
- `from`: JID of the caller (use as `callCreator`)
- `timestamp`: When the call started
- `isVideo`: Whether it is a video call (true) or audio (false)
- `isGroup`: Whether it is a group call
- `status`: Call status (ringing, timeout, reject)

---

## Webhooks Configuration

To receive call events, configure the webhook:
```env
WEBHOOK_URL=https://seu-servidor.com/webhook
```
Make sure your server:
1. Accept POST requests
2. Responds quickly (< 5 seconds)
3. Returns status 200 to confirm receipt

---

## Next Steps

- [Events System](../advanced-features/events-system.md) - Configure webhooks
- [Messages API](./api-messages.md) - Send message after reject
- [User API](./api-user.md) - Manage contacts
- [API Overview](./api-overview.md)

---

**Documentation generated for Converso Whatsapp Api GO v1.0**