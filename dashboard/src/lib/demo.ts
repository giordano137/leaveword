// Stands in for the server during development, so that every screen can be
// looked at without one. Not part of a build.
import type { Admin } from "./admin.ts";

const codes = () => Array.from({ length: 10 }, (_, i) => `demo-code-${String(i).padStart(4, "0")}-xxxx`);
const now = new Date().toISOString();

export const demo: Admin = {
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
