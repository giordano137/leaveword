// The admin API of the server (docs/admin-api.md). The session is a cookie the
// scripts cannot read.
import { createKey, useKey } from "./webauthn.ts";

export type Role = "admin" | "editor" | "viewer";
export type State = {
  setup?: boolean;
  minPassword?: number;
  account?: { email: string; name: string; role: Role };
  next?: "add_key" | "use_key";
  secondFactorOff?: boolean;
};
export type KeyInfo = { id: string; name: string; created: string; used?: string };
export type FormInfo = {
  id: string; name: string; origins: string[]; retentionMonths: number; version: number;
  open: number; latest?: string; latestAt?: string;
};
export type FormChange = Pick<FormInfo, "name" | "origins" | "retentionMonths" | "version">;
export type SessionInfo = { id: string; device: string; created: string; lastSeen: string; current?: boolean };

/** code is what the server answered, or "offline", "key_cancelled". */
export class Failed extends Error {
  code: string;
  constructor(code: string) {
    super(code);
    this.code = code;
  }
}

async function call<T = unknown>(method: string, path: string, body?: object): Promise<T> {
  let response: Response;
  try {
    // Relative, so that the server may sit below a prefix.
    response = await fetch("api/admin/v1/" + path, {
      method,
      credentials: "same-origin",
      headers: body ? { "Content-Type": "application/json" } : undefined,
      body: body && JSON.stringify(body),
    });
  } catch {
    throw new Failed("offline");
  }
  const data = response.status === 204 ? undefined : await response.json().catch(() => undefined);
  if (!response.ok) throw new Failed(data?.result ?? "internal");
  return data as T;
}

/** The browser reports a closed or refused key dialog as an exception. */
async function ask<T>(dialog: () => Promise<T>): Promise<T> {
  if (!window.PublicKeyCredential) throw new Failed("no_webauthn");
  try {
    return await dialog();
  } catch (error) {
    throw new Failed((error as Error).name === "InvalidStateError" ? "key_exists" : "key_cancelled");
  }
}

export const admin = {
  state: () => call<State>("GET", "state"),
  setup: (token: string, name: string, email: string, password: string) => call<State>("POST", "setup", { token, name, email, password }),
  signIn: (email: string, password: string) => call<State>("POST", "session", { email, password }),
  signOut: () => call("DELETE", "session"),
  async addKey(name: string): Promise<string[] | undefined> {
    const options = await call("POST", "keys/begin");
    const credential = await ask(() => createKey(options));
    return (await call<{ recoveryCodes?: string[] }>("POST", "keys", { name, credential })).recoveryCodes;
  },
  async useKey() {
    const options = await call("POST", "second/begin");
    const credential = await ask(() => useKey(options));
    await call("POST", "second", { credential });
  },
  recover: (code: string) => call("POST", "second/recovery", { code }),
  keys: () => call<{ keys: KeyInfo[]; recoveryCodesLeft: number }>("GET", "keys"),
  deleteKey: (id: string) => call("DELETE", "keys/" + encodeURIComponent(id)),
  newCodes: async () => (await call<{ recoveryCodes: string[] }>("POST", "recovery-codes")).recoveryCodes,
  sessions: async () => (await call<{ sessions: SessionInfo[] }>("GET", "sessions")).sessions,
  endSession: (id: string) => call("DELETE", "sessions/" + encodeURIComponent(id)),
  endOtherSessions: () => call("DELETE", "sessions"),
  forms: async () => (await call<{ forms: FormInfo[] }>("GET", "forms")).forms,
  createForm: (name: string, origins: string[]) => call<FormInfo>("POST", "forms", { name, origins }),
  updateForm: (id: string, change: FormChange) => call<FormInfo>("PUT", "forms/" + encodeURIComponent(id), change),
  deleteForm: (id: string) => call("DELETE", "forms/" + encodeURIComponent(id)),
  expiring: async (id: string, months: number) => (await call<{ count: number }>("GET", `forms/${encodeURIComponent(id)}/expiring?months=${months}`)).count,
};

export type Admin = typeof admin;
