# Converso Whatsapp Api Passkey Helper

Browser extension that completes the **passkey** pairing process from WhatsApp Web for Converso Whatsapp Api GO.

Since WhatsApp started requiring a passkey when linking a new device, the QR Code alone is not enough for some accounts: a WebAuthn ceremony (`navigator.credentials.get`) must be executed, and the browser only allows this when the code runs on the origin of the relying party — `whatsapp.com`. This extension runs **only** on `web.whatsapp.com` and serves as a frame with the correct origin for the biometrics/PIN prompt. It **does not** interact with the WhatsApp Web login session and **does not** collect or send data to third parties.

## How it works

1. Scan the QR code as usual in the Converso Whatsapp Api manager. If the account requires a passkey, the connection panel will show an **"Open WhatsApp Web"** button.
2. This button opens `https://web.whatsapp.com/#wapk=<payload>`, where `payload` is a base64url-encoded JSON string: `{ "t": "<instance_token>", "b": "<api_base_url>" }`.
3. The content script reads this payload, polls the ceremony status from the API, runs the WebAuthn ceremony on the `whatsapp.com` origin, and sends the signature back to the Converso Whatsapp Api.
4. If pairing requires manual code confirmation, the panel will display the code and a **"Confirm Code"** button. In most cases (where the QR was scanned beforehand), Converso Whatsapp Api confirms automatically, and you only need to return to the manager.

No `host_permission` is required: the HTTP calls originate from the `web.whatsapp.com` origin and the Converso Whatsapp Api backend enables CORS for this origin.

## Endpoints used (Converso Whatsapp Api GO)

- `GET  {base}/passkey-ceremony/{token}` — ceremony status/challenge
- `POST {base}/passkey-ceremony/{token}/response` — sends the WebAuthn assertion
- `POST {base}/passkey-ceremony/{token}/confirm` — confirms the code (when applicable)

Where `base` is your Converso Whatsapp Api URL and `token` is the instance token.

## Install on Google Chrome

1. Download/extract this folder (the one containing `manifest.json`).
2. Open `chrome://extensions`.
3. Enable **Developer mode** (top-right corner).
4. Click **Load unpacked**.
5. Select this folder.
6. Return to Converso Whatsapp Api and click **"Open WhatsApp Web"**.

## Install on Microsoft Edge

1. Download/extract this folder (the one containing `manifest.json`).
2. Open `edge://extensions`.
3. Enable **Developer mode** (bottom-left corner).
4. Click **Load unpacked**.
5. Select this folder.
6. Return to Converso Whatsapp Api and click **"Open WhatsApp Web"**.

## Tips

- Use the browser signed in to the same account (Google/iCloud) where the WhatsApp passkey is saved, or have your phone nearby for the biometric flow.
- The ceremony has a short validity window. If it expires, generate a new QR code in Converso Whatsapp Api.

## Whitelabel

The extension is generic: no URLs or tokens are embedded in the code — everything comes from the URL `payload`. To customize the name/icon, edit the `manifest.json` and the panel title/description in `content.js`.
