# Webhooks

leaveword can tell another system that there are new messages: n8n, ntfy, a chat bridge, your own
script. It sends one signed `POST` to an address you set. The decisions behind it are in
[ADR 0021](adr/0021-webhook.md).

A webhook says that there is news and where to read it. **It never contains what a visitor wrote.**
Open the dashboard through the link to read it.

## Turn it on

In `.env` (see `deploy/.env.example`):

```sh
WEBHOOK_URL=https://n8n.example.org/webhook/leaveword
WEBHOOK_SECRET=whsec_...   # echo whsec_$(openssl rand -base64 32)
```

`PUBLIC_URL` is needed too, because the message links to the dashboard. Restart the server and the log
says `webhook on`. Without `WEBHOOK_URL` nothing is sent.

- `http://` is allowed, for a receiver in your own network. Use `https://` for anything else.
- The address must not contain a user name or password. The receiver checks the signature instead.
- Only the operator can set it. There is no setting in the dashboard, so no account can make the
  server call addresses of its choice.

## What is sent

One message per form, at most every 30 seconds. Messages that arrive in between are counted in one.
Suspected spam sends nothing.

```
POST /webhook/leaveword
Content-Type: application/json
webhook-id: msg_tr6xzedecfxgxcxpob4rbsuh2j_42
webhook-timestamp: 1765031544
webhook-signature: v1,K5oZfzN95Z9UVu1EsfQmfVNQhnkZ2pj9o9NDN/H/pI4=
```

```json
{
  "type": "submission.created",
  "timestamp": "2026-12-06T14:32:24Z",
  "data": {
    "form": { "id": "tr6xzedecfxgxcxpob4rbsuh2j", "name": "Docs" },
    "count": 3,
    "link": "https://feedback.example.org/#form/tr6xzedecfxgxcxpob4rbsuh2j"
  }
}
```

New event types may come. Ignore the ones you do not know, and fields you do not know.

## Check the signature

The format is [Standard Webhooks](https://github.com/standard-webhooks/standard-webhooks) 1.0 with a
shared secret, so many libraries verify it already. By hand:

1. Take the part of the secret after `whsec_` and decode it from base64. These bytes are the key.
2. Build the string `webhook-id` + `.` + `webhook-timestamp` + `.` + the body, exactly as received.
3. Compute HMAC-SHA256 of it with the key and encode it as base64.
4. It must equal one of the space separated values in `webhook-signature`, after `v1,`. Compare in
   constant time.
5. Refuse a `webhook-timestamp` that is more than a few minutes off.

Do not parse and re-serialise the body before step 2, one changed space breaks the signature.

## If the receiver is down

A message that fails is tried again after 1, 2, 4, ... minutes (at most an hour apart) and given up
after 8 tries, about three hours. The log then says `webhook given up`. The messages are still in the
dashboard. Events that nobody sent are removed after three days.

A repeated try has the same `webhook-id`. Use it to ignore what you already handled. Delivery is
at least once, so a message can come twice, for example when your receiver answered but the answer got
lost.

Answer with a status 200 to 299. Anything else, and a redirect, counts as a failure. The address is
never written to the log.

## ntfy

[ntfy](https://ntfy.sh) shows a notification on your phone or in the browser. It cannot verify a signature
and expects a plain text message, so leaveword has a second format for it:

```sh
WEBHOOK_URL=https://ntfy.example.org/leaveword   # the topic
WEBHOOK_FORMAT=ntfy
WEBHOOK_TOKEN=tk_...    # only if your ntfy server asks for a login
```

`WEBHOOK_SECRET` must not be set then, there is nothing to sign. The notification has the name of the
form as its title, "3 new messages" as its text, and opens the form in the dashboard when you tap it.
The text is in English. Everything else on this page (batching, tries, answers) applies as well.

In the ntfy app, subscribe to the topic on **your** server. The app suggests ntfy.sh first, and a
subscription there never sees what your server receives.

Anyone who knows the topic can read what is sent to it and write to it, on a server without access
control. The notification holds no message text, but it does say that there is news and links to your
dashboard, which asks for a sign-in. Use a topic that nobody guesses, or protect it with a token.

## Others

Anything that takes JSON can take the first format. For a service with a format of its own, put a small
step in between, for example a script or a workflow tool such as n8n.
