// Between the JSON of the server and the binary values of the browser. Written
// out, because the built-in converters are missing in some browsers.

export function toBytes(text: string): Uint8Array<ArrayBuffer> {
  const raw = atob(text.replaceAll("-", "+").replaceAll("_", "/"));
  return Uint8Array.from(raw, (c) => c.charCodeAt(0));
}

export function toText(buffer: ArrayBuffer): string {
  return btoa(String.fromCharCode(...new Uint8Array(buffer))).replaceAll("+", "-").replaceAll("/", "_").replace(/=+$/, "");
}

type Described = { id: string; type: "public-key"; transports?: AuthenticatorTransport[] };
const descriptors = (list: Described[] | undefined) => list?.map((d) => ({ ...d, id: toBytes(d.id) }));

export async function createKey(options: any): Promise<object> {
  const o = options.publicKey;
  const made = (await navigator.credentials.create({
    publicKey: { ...o, challenge: toBytes(o.challenge), user: { ...o.user, id: toBytes(o.user.id) }, excludeCredentials: descriptors(o.excludeCredentials) },
  })) as PublicKeyCredential;
  const response = made.response as AuthenticatorAttestationResponse;
  return wrap(made, {
    clientDataJSON: toText(response.clientDataJSON),
    attestationObject: toText(response.attestationObject),
    transports: response.getTransports?.() ?? [],
  });
}

export async function useKey(options: any): Promise<object> {
  const o = options.publicKey;
  const got = (await navigator.credentials.get({
    publicKey: { ...o, challenge: toBytes(o.challenge), allowCredentials: descriptors(o.allowCredentials) },
  })) as PublicKeyCredential;
  const response = got.response as AuthenticatorAssertionResponse;
  return wrap(got, {
    clientDataJSON: toText(response.clientDataJSON),
    authenticatorData: toText(response.authenticatorData),
    signature: toText(response.signature),
    userHandle: response.userHandle ? toText(response.userHandle) : undefined,
  });
}

function wrap(c: PublicKeyCredential, response: object) {
  return {
    id: c.id, rawId: toText(c.rawId), type: c.type, response,
    authenticatorAttachment: c.authenticatorAttachment ?? undefined,
    clientExtensionResults: c.getClientExtensionResults(),
  };
}
