# Pairing by Access Key (Passkey / WebAuthn)

Complete guide on how to connect a WhatsApp instance to Converso Whatsapp Api GO when
account requires a **passkey** — the new security step that
Meta now requires it on some accounts when linking a new device.

---

## 1. Why does passkey exist

The classic multi-device flow was: shows rotating QR → cell phone scans
→ paired. Meta is launching **passkey-locked linking** (the protocol
which official clients call **Shortcake** on the web side / **CRSC** on the web side
phone): for **some accounts**, the server requires a **passkey assertion
WebAuthn** before linking a new device.

**Who is affected:** it is a **100% server-side decision, by account** (an A/B bucket
server + the account has a passkey + risk sign). The user does not choose, and
the client cannot shoot or dodge. You don't control if your account goes down
in this flow.

**Important — there is not always a QR.** In a locked account, the server responds to the
pairing with `retry-with-method: shortcake-with-passkeys` and often
**omits the `qr-code`** — that is, **there may not be a QR to scan**. The prologue
The passkey code can also come right after a **pairing code**. That's why
Converso Whatsapp Api GO handles the passkey request independently of the QR.

The sticky point: the `navigator.credentials.get()` call (which triggers the
biometrics/PIN) **only works on a page whose domain matches the `rpId` of the
credential** (`whatsapp.com`) — that is, it needs to run within a real tab
`web.whatsapp.com`. **There is no headless bypass** (confirmed empirically by
independent reverse engineering research — see §10): the server validates the
signature against the **registered** public key of the account, with fresh challenge;
a forged assertion is rejected. The ceremony requires the owner's royal authenticator
account (Touch ID / Windows Hello / synchronized passkey).

> **It is web-only.** An android companion (`platform_type = 10`) is rejected by
> server with `463 account_reachout_restricted`. The Shortcake ceremony only rotates
> in a web companion.

**Converso Whatsapp Api GO solution:** a small browser extension
(`tools/passkey-helper`) runs **only** on `web.whatsapp.com`, runs the
WebAuthn ceremony there (where the `rpId` is accepted), and returns the signature to the
Converso WhatsApp API GO API, which passes it to WhatsApp via whatsmeow.

> The extension is the only component that runs on the `web.whatsapp.com` domain. She
> does not interact with the WhatsApp Web login and does not collect data — it only serves as a
> "stage" with the correct origin for biometrics.

---

## 2. Architecture
```
┌──────────────────────────── Converso Whatsapp Api GO (backend) ────────────────────────────┐
│                                                                                 │
│  whatsmeow client ──emite──> events.PairPasskeyRequest / Confirmation / Error   │
│         │                            │                                          │
│         │                            ▼                                          │
│         │                    ceremony.Store (token efêmero + estágio, mutex)    │
│         │                            ▲                                          │
│         ▼                            │                                          │
│  SendPasskeyResponse   ◄──── API pública /passkey-ceremony/{token}              │
│  SendPasskeyConfirmation      (CORS libera https://web.whatsapp.com)            │
└─────────────────────────────────────────────────────────────────────────────────┘
              ▲                                          │
              │ POST assertion / confirm                 │ GET desafio
              │                                          ▼
   ┌──────────────────────── Extensão (content script) ─────────────────────────┐
   │  roda SÓ em https://web.whatsapp.com/*                                       │
   │  lê o token+baseUrl do hash da URL → GET desafio → navigator.credentials.get │
   │  → POST da assinatura de volta                                               │
   └──────────────────────────────────────────────────────────────────────────────┘
              ▲
              │ abre https://web.whatsapp.com/#wapk=<payload>
   ┌──────────────────────────────── Manager ───────────────────────────────────┐
   │  QRCodeModal detecta passkeyStage no poll do QR → botão "Abrir WhatsApp Web" │
   └──────────────────────────────────────────────────────────────────────────────┘
```
**Roles:**

1. **whatsmeow** — emits passkey events and exposes `SendPasskeyResponse` /
   `SendPasskeyConfirmation`.
2. **Backend Converso Whatsapp Api GO** — stores the status of the ceremony (via ephemeral token) and
   exposes the public API with CORS that `web.whatsapp.com` calls.
3. **Extension** — the only piece in the origin `web.whatsapp.com`; performs the ceremony
   WebAuthn.
4. **Manager** — opens the ceremony URL and polls until connected.

---

## 3. End-to-end sequence

1. You create the instance and click connect.
   - **Normal account:** the QR appears, you scan it, connect — and the passkey **never
     is activated**. This guide does not apply.
   - **Account locked by passkey:** a QR may appear first (and the passkey will come
     after scanning) **or there is no QR at all** — the server decides. From
     Anyway, the next step is the password.
2. When the server requests the passkey, whatsmeow issues `PairPasskeyRequest`
   (regardless of whether there was a QR). The backend:
   - generates an ephemeral **ceremony token** (32 bytes, TTL 5 min);
   - stores the WebAuthn challenge (`publicKey`) associated with this token;
   - logs the ready-made `#wapk` URL and exposes it in the QR poll.
3. The manager detects `passkeyStage` and shows the passkey panel, with the button
   **"Open WhatsApp Web"** (points to
   `https://web.whatsapp.com/#wapk=<payload>`).
4. The extension (in the `web.whatsapp.com` tab) reads the payload, looks for the challenge in the API,
   executes `navigator.credentials.get()` (biometrics/PIN) and **POSTS to
   signature** to `/passkey-ceremony/{token}/response`.
5. The backend calls `SendPasskeyResponse`. The server validates the assertion against the
   registered public key and responds with a **confirmation code** →
   `PairPasskeyConfirmation` → the backend stores the code in the ceremony state.
6. The extension shows the code; the user checks and clicks confirm → the
   extension calls `/passkey-ceremony/{token}/confirm` → backend calls
   `SendPasskeyConfirmation`.
7. Pairing is complete: `PairSuccess` / `Connected`. The backend clears the
   ceremony. The manager, still polling, detects `connected: true`.

> **Note about the confirmation code (handoff).** In some cases the phone
> skips the code checking screen (when a valid "handoff proof" is
> sent). Converso Whatsapp Api GO **always** requires manual confirmation
> (`skipHandoffUX=false`) — automatically confirming may desynchronize the
> pairing and triggering WhatsApp anti-abuse ("Unable to connect the
> device").

---

## 4. Mandatory configuration

### `PASSKEY_PUBLIC_URL`

The extension runs in the browser and needs to call the **Converso Whatsapp Api GO API**. The URL
base of this API needs to be **accessible through the browser** where WhatsApp Web
opens. Define in `.env`:
```env
# Public URL of the API that the browser (web.whatsapp.com tab) can reach.
# In production: the API public domain.
# In development: a tunnel (ngrok/cloudflared) OR the machine's LAN IP.
# DO NOT use localhost if the browser is on another machine.
PASSKEY_PUBLIC_URL=https://sua-api.exemplo.com
```
> If `PASSKEY_PUBLIC_URL` is not set, the `#wapk` URL exits with the
> placeholder `<SET_PASSKEY_PUBLIC_URL>` and the manager displays a warning, with the button
> "Open WhatsApp Web" disabled.

### Install the extension (once per browser)

The extension is located in the **`passkey-helper/`** folder of the public repository (Manifest
V3, Chromium — Chrome/Edge). In the development repository it is in
`tools/passkey-helper/`.

**Chrome:** `chrome://extensions` → enable **Developer mode** → **Load
without compression** → select the `passkey-helper` folder.

**Edge:** `edge://extensions` → **Developer mode** → **Load without
package** → select the `passkey-helper` folder.

> Use the browser logged into the same account (Google/iCloud) where the password
> WhatsApp is saved, or have your cell phone nearby for biometrics.

### CORS

The backend already releases the source `https://web.whatsapp.com` (current CORS uses `*`,
covering unaccredited extension calls). The `/passkey-ceremony/*` routes
are also exempt from the license gate.

---

## 5. Quick guide to testing (community)

Feature **new (0.7.2)** and not yet **end-to-end validated** — few accounts
have been locked by passkey until now. If your account requires a passkey, follow the
step-by-step guide below and report the result (did it work / at which stage it stopped +
logs) in a repository issue. This helps a lot.

**How do I know if I need this:** you try to connect the instance and (a) the QR doesn't
completes the pairing even when scanned, or (b) the QR does not appear, or (c) the
WhatsApp complains about "access key" / "unable to connect
device." In these cases, the account is probably locked by passkey.

**Prerequisites:**

1. Converso WhatsApp API GO **0.7.2+** running.
2. `PASSKEY_PUBLIC_URL` in `.env` pointing to a **public** API URL,
   reachable by the browser (see §4). In local testing use a tunnel (ngrok/
   cloudflared) — **not** `localhost` if the browser is on another machine.
3. The **extension** `tools/passkey-helper` installed on Chrome/Edge (see §4).
4. The browser logged into the same account (Google/iCloud) where the WhatsApp passkey
   is saved, **or** the cell phone nearby for biometrics.

**Step by step:**

1. In the manager, create the instance and click connect.
2. If QR appears, scan it. If the account is locked, the panel changes to
   **"Passkey"** (or there will be no QR, going straight to this
   panel).
3. Click **"Open WhatsApp Web"**. Open a `web.whatsapp.com` tab with the
   extension panel in the corner.
4. In the tab, click on **"Authenticate with access key"** and confirm with
   biometrics/PIN.
5. If a **confirmation code** appears, check that it matches the one in the
   cell phone and confirm.
6. Return to the manager and wait for the instance to be **connected**.

**Without the manager (manual testing via API):** the backend logs the `#wapk` URL ready
when the passkey is requested (search for `Passkey required. Open this URL...` in
logs). Copy this URL, open it in the browser with the extension, and complete the ceremony.
The endpoints are in §6.

---

## 6. Reference of requests

All ceremony routes are **public** (no `apikey`): security is at the
ceremony token — opaque, unpredictable, single-use and expiring. Without a
valid token there is nothing to do, and completing the ceremony still requires the
real user authenticator.

`{base}` = `PASSKEY_PUBLIC_URL`. `{token}` = ceremony token.

### 5.1 Check the status of the ceremony
```
GET {base}/passkey-ceremony/{token}
```
Answer (200):
```json
{
  "stage": "challenge",
  "publicKey": {
    "challenge": "<base64url>",
    "timeout": 60000,
    "rpId": "whatsapp.com",
    "allowCredentials": [
      { "type": "public-key", "id": "<base64url>", "transports": ["internal"] }
    ],
    "userVerification": "required"
  },
  "skipHandoffUX": false,
  "code": "",
  "error": ""
}
```
- `404` if the token is unknown or expired.

**Stages (`stage`):**

| stage | meaning |
| ----------------------- | ------------------------------------------------------------------ |
| `challenge` | challenges available; extension runs `navigator.credentials.get` |
| `awaiting_confirmation` | signature sentence; waiting for server code |
| `confirmation` | available code (`code`); user must check and confirm |
| `confirmed` | confirmation sent; pairing completing |
| `error` | failed (see `error`) |

### 5.2 Send WebAuthn signature
```
POST {base}/passkey-ceremony/{token}/response
Content-Type: application/json
```
Body (produced by `navigator.credentials.get()`, all in base64url **no
padding**):
```json
{
  "id": "<credential id>",
  "rawId": "<base64url>",
  "type": "public-key",
  "response": {
    "clientDataJSON": "<base64url>",
    "authenticatorData": "<base64url>",
    "signature": "<base64url>",
    "userHandle": "<base64url|opcional>"
  }
}
```
Response: `200 {"ok": true}`. In error: `4xx/5xx {"error": "..."}`.

Internally it calls `client.SendPasskeyResponse(ctx, *types.WebAuthnResponse)`. O
server then asynchronously issues `PairPasskeyConfirmation` (code) or
`PairPasskeyError`.

### 5.3 Confirm the code
```
POST {base}/passkey-ceremony/{token}/confirm
```
Response: `200 {"ok": true}`. Calls `client.SendPasskeyConfirmation(ctx)`; the
Pairing then completes with `PairSuccess` / `Connected`.

---

## 7. How the manager exposes this

The manager **doesn't** have a dedicated endpoint — it reuses the QR poll that already
exists. The QR authenticated endpoint (`GET /instance/qr`, header `apikey`)
returns, when there is an active ceremony:
```json
{
  "message": "success",
  "data": {
    "qrcode": "",
    "code": "",
    "passkeyStage": "challenge",
    "passkeyOpenUrl": "https://web.whatsapp.com/#wapk=...",
    "passkeyCode": ""
  }
}
```
`QRCodeModal` detects `passkeyStage` and shows the passkey panel (button
"Open WhatsApp Web" → `passkeyOpenUrl`, and `passkeyCode` when available).

> **Important:** the **extension** conducts the entire ceremony (challenge +
> confirmation). The manager just opens the URL and polls it. The confirmation code is
> displayed both in the extension and (optionally) in the conference manager.

---

## 8. Implementation notes (for anyone working on the backend)

Rules that **cannot** be broken (taken from whatsmeow behavior):

- **Do not use `GetQRChannel` during passkey.** In whatsmeow installed, the handler
  of `qrChannel` (a) auto-confirms `PairPasskeyConfirmation` when
  `SkipHandoffUX` is set — running with manual flow — and (b) disconnects the
  socket when QR codes run out. That's why Converso Whatsapp Api GO connects with
  Direct `client.Connect()` and consumes `events.QR` in the event handler
  (`handleQRCodes`), which `pair.go` dispatches to all handlers of any
  shape.
- **Never auto-commit based on `SkipHandoffUX`.** The backend forces
  `skipHandoffUX=false`, so confirmation is always manual (the user checks the
  code). Auto-confirm desynchronizes the pairing and triggers the device's anti-abuse
  WhatsApp.
- **`EnableAutoReconnect = false`** is already set; reconnection is centralized
  by the application.
- **QR rotation pauses during a passkey ceremony.** The `handleQRCodes`
  query `ceremony.Store.HasActiveByInstance()` before any teardown, to
  not drop the socket while the user completes the ceremony (which is conducted
  by a human in the browser and may take longer than the QR rotation window).
- **`PairPasskeyRequest` DOES NOT call `SendPasskeyResponse`.** At the time of the request
  there is only the challenge; the signature only exists after the extension runs
  `navigator.credentials.get()`. `SendPasskeyResponse` is only called in
  HTTP handler `/response`.

Main files:

| Archive | Responsibility |
| ---------------------------------------------- | -------------------------------------------------- |
| `pkg/passkey/ceremony/store.go` | ceremony state (token → stage), mutex, TTL |
| `pkg/passkey/handler/passkey_handler.go` | the 3 public endpoints |
| `pkg/whatsmeow/service/whatsmeow.go` | events `PairPasskey*`, `handleQRCodes`, bridges |
| `pkg/instance/service/instance_service.go` | `GetQr` exposes the status of the ceremony to the manager |
| `tools/passkey-helper/` | browser extension (content script + manifest) |

---

## 9. Troubleshooting

| Symptom | Probable Cause/Fix |
| --------------------------------------------------- | ------------------------------------------------------------------------------------------ |
| "Open WhatsApp Web" button disabled | `PASSKEY_PUBLIC_URL` not configured. Set in `.env` and restart.                          |
| The `web.whatsapp.com` tab does not show the panel | Extension not installed / not the `web.whatsapp.com` tab. Install and reload the tab.    |
| `ceremony not found or expired` (404) | Token has expired (TTL 5 min). Generate a new QR in the manager to restart the ceremony.          |
| Extension fails to fetch challenge (CORS/network) | `PASSKEY_PUBLIC_URL` is not reachable by the browser. Use a tunnel or the correct LAN IP. |
| "Unable to connect device" | Improper automatic confirmation. Backend forces `skipHandoffUX=false` — confirm manual.  |
| Subscription is rejected by WhatsApp | Base64url format with padding. The extension outputs base64url **without** padding (correct).       |

---

## 10. Security

- The ceremony token is opaque, single-use, and expires in ~5 minutes.
- Ceremony routes are public by design: without a valid token there is nothing
  to do, and completing the ceremony requires the user's real authenticator.
- The extension does not collect or send data to third parties; just perform the ceremony
  WebAuthn in the correct origin.
- Whatsmeow is licensed under MIT; passkey events and methods are part of
  from the official library (`go.mau.fi/whatsmeow`).

---

## 11. Known references and limits

- **There is no headless bypass.** In a locked account, linking requires an assertion
  from **owner's own authenticator** — obtained from their browser/device and
  passed on to the flow. This is *using* the real passkey, not circumventing it. The server
  validates the signature against the account's registered public key (challenge
  fresh, no replay); Forged assertions are silently rejected.
- **Web-only.** The Shortcake ceremony only runs on a web companion. Android Companion
  is rejected (`463 account_reachout_restricted`).
- **The decision is up to the server.** No client, flag or capability version
  passkey bypasses — it's an A/B bucket per account, server-side.
- **Protocol reverse engineering:** the Shortcake/CRSC flow (the stanzas,
  ECDH commit-reveal encryption, correlated wire capture) was
  independently documented by the **zapo** project in
  <https://zapo.to/pt-br/reverse-engineering/passkey-linking> — reading
  Recommended for anyone who wants to understand the protocol underneath. The `zapo` is a
  independent project, not affiliated with WhatsApp/Meta; Whatsapp Convert Api GO only
  consumes the passkey support already implemented in the official whatsmeow.