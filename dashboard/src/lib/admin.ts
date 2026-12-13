// The admin API of the server (docs/admin-api.md). The session is a cookie the
// scripts cannot read.
import { createKey, useKey } from "./webauthn.ts";

/** Roles of an account (ADR 0022): one owner, admins, members. */
export type Role = "owner" | "admin" | "member";
/** What a member was given on one form. */
export type FormRole = "editor" | "viewer";
export type FormAccess = { formId: string; role: FormRole };
/** What the signed-in account may do with a form: manage it, edit its submissions, or only read. */
export type Access = "manage" | "edit" | "read";
export type State = {
  setup?: boolean;
  minPassword?: number;
  account?: { email: string; name: string; role: Role; hasKey?: boolean; passkeyLogin?: boolean };
  next?: "add_key" | "use_key";
  secondFactorOff?: boolean;
  /** A key can sign in on its own, for those who are not signed in. */
  passkey?: boolean;
  /** Of the program, only for someone who is signed in. */
  version?: string;
};
export type KeyInfo = { id: string; name: string; created: string; used?: string };
export type FormInfo = {
  id: string; name: string; origins: string[]; retentionMonths: number; version: number;
  page: boolean; pageUrl?: string; slug: string; imprintUrl: string; privacyUrl: string; access: Access;
  open: number; unread: number; latest?: string; latestAt?: string;
};
export type FormChange = Pick<FormInfo, "name" | "origins" | "page" | "slug" | "imprintUrl" | "privacyUrl" | "retentionMonths" | "version">;
export type Box = "open" | "done" | "starred" | "spam";
export type Filter = { box: Box; intent: string; page: string; search: string };
/** Everything a sender wrote is text from a stranger: show it as text only. */
export type Item = {
  id: number; intent: string; message: string; role: string; email: string; page: string; createdAt: string;
  unread: boolean; done: boolean; spam: boolean; starred: boolean; note: string; noteVersion: number;
};
export type ItemChange = { done?: boolean; starred?: boolean; spam?: boolean; note?: string; noteVersion?: number };
/** The design as the server stores it. Empty means what the widget does by itself. */
export type DesignDoc = {
  title?: string; lead?: string; accent?: string; beam?: boolean; logoPosition?: "top" | "side"; widgetLogo?: boolean;
  pageLayout?: "centered"; pageLead?: string; hideTrust?: boolean;
  intents?: Record<string, { label?: string; question?: string }>;
  roles: string[]; logo?: string;
};
export type DesignState = { published: DesignDoc; draft?: DesignDoc; version: number };
export type Person = {
  id: string; email: string; name: string; role: Role; access: FormAccess[]; keys: number;
  lastSeen?: string; disabled?: boolean; self?: boolean;
};
export type Invitation = { id: string; email: string; name: string; role: Role; access: FormAccess[]; expires: string };
export type LinkInfo = { purpose: "invite" | "reset"; email: string; name: string; minPassword: number };
export type MadeLink = { token: string; expires: string };
export type SessionInfo = { id: string; device: string; created: string; lastSeen: string; current?: boolean };

/** code is what the server answered, or "offline", "key_cancelled". */
export class Failed extends Error {
  code: string;
  constructor(code: string) {
    super(code);
    this.code = code;
  }
}

/** Asks the person to confirm that it is them, true once they did. The page sets it. */
let confirmer: (() => Promise<boolean>) | undefined;
export function onConfirm(ask: (() => Promise<boolean>) | undefined) {
  confirmer = ask;
}

/**
 * A change that asks for a recent sign-in has changed nothing when the server refuses it. So the person
 * is asked in place and the same request is sent once more, and what they had typed is still there.
 */
async function call<T = unknown>(method: string, path: string, body?: object): Promise<T> {
  try {
    return await send<T>(method, path, body);
  } catch (error) {
    if (error instanceof Failed && error.code === "sign_in_again" && confirmer && (await confirmer())) {
      return send<T>(method, path, body);
    }
    throw error;
  }
}

async function send<T = unknown>(method: string, path: string, body?: object): Promise<T> {
  let response: Response;
  try {
    // Relative, so that the server may sit below a prefix.
    response = await fetch("api/admin/v1/" + path, {
      method,
      credentials: "same-origin",
      // Waiting without an end looks like a broken page.
      signal: AbortSignal.timeout(30_000),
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
  // Confirming never asks to confirm again, so it goes around the repeat in call().
  async confirmKey() {
    const options = await send("POST", "confirm/begin");
    const credential = await ask(() => useKey(options));
    await send("POST", "confirm", { credential });
  },
  confirmPassword: (password: string) => send("POST", "confirm", { password }),
  /** A passkey alone signs in. The browser offers the keys it holds for this site, the person chooses one. */
  async passkeySignIn(): Promise<State> {
    const begun = await call<{ options: unknown; ceremony: string }>("POST", "session/passkey/begin");
    const credential = await ask(() => useKey(begun.options));
    return call<State>("POST", "session/passkey", { ceremony: begun.ceremony, credential });
  },
  async useKey() {
    const options = await call("POST", "second/begin");
    const credential = await ask(() => useKey(options));
    await call("POST", "second", { credential });
  },
  recover: (code: string) => call("POST", "second/recovery", { code }),
  keys: () => call<{ keys: KeyInfo[]; recoveryCodesLeft: number }>("GET", "keys"),
  /** Whether a key of this account signs in without the password. Turning it on asks for a recent sign-in. */
  setPasskeyLogin: (enabled: boolean) => call("PUT", "passkey-login", { enabled }),
  deleteKey: (id: string) => call("DELETE", "keys/" + encodeURIComponent(id)),
  newCodes: async () => (await call<{ recoveryCodes: string[] }>("POST", "recovery-codes")).recoveryCodes,
  sessions: async () => (await call<{ sessions: SessionInfo[] }>("GET", "sessions")).sessions,
  endSession: (id: string) => call("DELETE", "sessions/" + encodeURIComponent(id)),
  endOtherSessions: () => call("DELETE", "sessions"),
  forms: async () => (await call<{ forms: FormInfo[] }>("GET", "forms")).forms,
  createForm: (name: string, origins: string[]) => call<FormInfo>("POST", "forms", { name, origins }),
  updateForm: (id: string, change: FormChange) => call<FormInfo>("PUT", "forms/" + encodeURIComponent(id), change),
  deleteForm: (id: string) => call("DELETE", "forms/" + encodeURIComponent(id)),
  inbox(formId: string, filter: Filter, after: number) {
    const query = new URLSearchParams({ ...filter, after: String(after) });
    return call<{ items: Item[]; more: boolean }>("GET", `forms/${encodeURIComponent(formId)}/submissions?${query}`);
  },
  pages: async (formId: string) => (await call<{ pages: string[] }>("GET", `forms/${encodeURIComponent(formId)}/pages`)).pages,
  markRead: (formId: string, id: number) => call("POST", `forms/${encodeURIComponent(formId)}/submissions/${id}/read`),
  change: (formId: string, id: number, change: ItemChange) => call<Item>("PATCH", `forms/${encodeURIComponent(formId)}/submissions/${id}`, change),
  clearEmail: (formId: string, id: number) => call("DELETE", `forms/${encodeURIComponent(formId)}/submissions/${id}/email`),
  deleteItem: (formId: string, id: number) => call("DELETE", `forms/${encodeURIComponent(formId)}/submissions/${id}`),
  design: (formId: string) => call<DesignState>("GET", `forms/${encodeURIComponent(formId)}/design`),
  saveDraft: async (formId: string, version: number, design: DesignDoc) =>
    (await call<{ version: number }>("PUT", `forms/${encodeURIComponent(formId)}/design/draft`, { version, design })).version,
  discardDraft: (formId: string) => call("DELETE", `forms/${encodeURIComponent(formId)}/design/draft`),
  publishDesign: (formId: string, version: number) => call("POST", `forms/${encodeURIComponent(formId)}/design/publish`, { version }),
  accounts: () => call<{ accounts: Person[]; invitations: Invitation[] }>("GET", "accounts"),
  invite: (who: { email: string; name: string; role: Role; access: FormAccess[] }) => call<MadeLink>("POST", "invitations", who),
  withdraw: (id: string) => call("DELETE", "invitations/" + encodeURIComponent(id)),
  setAccess: (id: string, role: Role, access: FormAccess[]) => call("PUT", "accounts/" + encodeURIComponent(id), { role, access }),
  handOver: (id: string) => call("POST", `accounts/${encodeURIComponent(id)}/owner`),
  deleteAccount: (id: string) => call("DELETE", "accounts/" + encodeURIComponent(id)),
  disableAccount: (id: string) => call("POST", `accounts/${encodeURIComponent(id)}/disable`),
  enableAccount: (id: string) => call("POST", `accounts/${encodeURIComponent(id)}/enable`),
  signOutAccount: (id: string) => call("DELETE", `accounts/${encodeURIComponent(id)}/sessions`),
  resetLink: (id: string) => call<MadeLink>("POST", `accounts/${encodeURIComponent(id)}/reset`),
  changePassword: (current: string, password: string) => call("POST", "password", { current, password }),
  link: (token: string) => call<LinkInfo>("POST", "link", { token }),
  acceptLink: (token: string, password: string) => call<State>("POST", "link/accept", { token, password }),
  expiring: async (id: string, months: number) => (await call<{ count: number }>("GET", `forms/${encodeURIComponent(id)}/expiring?months=${months}`)).count,
};

export type Admin = typeof admin;
