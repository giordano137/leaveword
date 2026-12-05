// Stands in for the server during development, so that every screen can be
// looked at without one. Not part of a build.
import type { Admin, FormInfo } from "./admin.ts";
import { listForms } from "./api.ts";

const codes = () => Array.from({ length: 10 }, (_, i) => `demo-code-${String(i).padStart(4, "0")}-xxxx`);
const now = new Date().toISOString();

// Made-up forms, so that the pages with sample submissions have something to show.
let made: FormInfo[] | undefined;
async function sampleForms() {
  made ??= (await listForms()).map((f) => ({
    id: f.id, name: f.name, origins: [f.origin], retentionMonths: 0, version: 0,
    open: f.open, latest: f.latest?.message, latestAt: f.latest ? new Date(f.latest.createdAt).toISOString() : undefined,
  }));
  return made;
}

export const demo: Admin = {
  forms: async () => structuredClone(await sampleForms()),
  createForm: async (name, origins) => {
    const form = { id: "new" + Date.now(), name, origins, retentionMonths: 0, version: 0, open: 0 };
    (await sampleForms()).push(form);
    return { ...form };
  },
  updateForm: async (id, change) => {
    const form = (await sampleForms()).find((f) => f.id === id)!;
    Object.assign(form, change, { version: change.version + 1 });
    return { ...form };
  },
  deleteForm: async (id) => { made = (await sampleForms()).filter((f) => f.id !== id); },
  expiring: async () => 37,
  state: async () => ({ account: { name: "Demo Person", email: "demo@example.org", role: "admin" }, minPassword: 12 }),
  setup: async () => ({}),
  signIn: async () => ({}),
  signOut: async () => {},
  addKey: async () => codes(),
  useKey: async () => {},
  recover: async () => {},
  keys: async () => ({ keys: [{ id: "a", name: "MacBook", created: now, used: now }], recoveryCodesLeft: 8 }),
  deleteKey: async () => {},
  newCodes: async () => codes(),
  sessions: async () => [{ id: "a", device: "Safari, macOS", created: now, lastSeen: now, current: true }, { id: "b", device: "Chrome, Android", created: now, lastSeen: now }],
  endSession: async () => {},
  endOtherSessions: async () => {},
};
