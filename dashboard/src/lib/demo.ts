// Stands in for the server during development, so that every screen can be
// looked at without one. Not part of a build.
import type { Admin, DesignState, FormInfo, Item } from "./admin.ts";
import { clearEmail, deleteSubmission, listForms, listSubmissions, updateSubmission, type Submission } from "./api.ts";

const asItem = (s: Submission): Item => ({ ...s, createdAt: new Date(s.createdAt).toISOString(), noteVersion: 0 });

const codes = () => Array.from({ length: 10 }, (_, i) => `demo-code-${String(i).padStart(4, "0")}-xxxx`);
const now = new Date().toISOString();

// Made-up forms, so that the pages with sample submissions have something to show.
let made: FormInfo[] | undefined;
async function sampleForms() {
  made ??= (await listForms()).map((f) => ({
    id: f.id, name: f.name, origins: [f.origin], retentionMonths: 0, version: 0, page: false, slug: "", imprintUrl: "", privacyUrl: "", access: "manage",
    open: f.open, unread: f.unread, latest: f.latest?.message, latestAt: f.latest ? new Date(f.latest.createdAt).toISOString() : undefined,
  }));
  return made;
}

let designState: DesignState = { published: { roles: ["Umsetzung", "ISB"] }, version: 0 };

export const demo: Admin = {
  accounts: async () => ({
    accounts: [
      { id: "1", email: "demo@example.org", name: "Demo Person", role: "owner", access: [], keys: 1, self: true },
      { id: "3", email: "ben@example.org", name: "Ben", role: "admin", access: [], keys: 1, lastSeen: now },
      { id: "2", email: "mara@example.org", name: "Mara", role: "member", access: [{ formId: "doku", role: "editor" }], keys: 0, lastSeen: now },
    ],
    invitations: [{ id: "ab", email: "jo@example.org", name: "Jo", role: "member", access: [{ formId: "doku", role: "viewer" }], expires: now }],
  }),
  invite: async () => ({ token: "demotoken", expires: now }),
  withdraw: async () => {},
  setAccess: async () => {},
  handOver: async () => {},
  confirmKey: async () => {},
  confirmPassword: async () => {},
  passkeySignIn: async () => ({}),
  deleteAccount: async () => {},
  disableAccount: async () => {},
  enableAccount: async () => {},
  signOutAccount: async () => {},
  resetLink: async () => ({ token: "demotoken", expires: now }),
  changePassword: async () => {},
  link: async () => ({ purpose: "invite", email: "jo@example.org", name: "Jo", minPassword: 15 }),
  acceptLink: async () => ({}),
  design: async () => structuredClone(designState),
  saveDraft: async (_, version, design) => {
    designState = { ...designState, draft: structuredClone(design), version: version + 1 };
    return designState.version;
  },
  discardDraft: async () => { designState = { published: designState.published, version: designState.version + 1 }; },
  publishDesign: async () => { designState = { published: designState.draft ?? designState.published, version: designState.version + 1 }; },
  // The counts follow what was moved, as the server would.
  forms: async () => {
    const counts = new Map((await listForms()).map((f) => [f.id, { open: f.open, unread: f.unread }]));
    return structuredClone((await sampleForms()).map((f) => ({ ...f, ...counts.get(f.id) })));
  },
  createForm: async (name, origins) => {
    const form: FormInfo = { id: "new" + Date.now(), name, origins, retentionMonths: 0, version: 0, page: false, slug: "", imprintUrl: "", privacyUrl: "", access: "manage", open: 0, unread: 0 };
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
  inbox: async (formId, filter, after) => {
    const found = await listSubmissions(formId, filter as never, after || null);
    return { items: found.items.map(asItem), more: found.more };
  },
  pages: async (formId) => (await listForms()).find((f) => f.id === formId)?.pages ?? [],
  markRead: async (_, id) => { await updateSubmission(id, { unread: false }); },
  change: async (_, id, change) => {
    const found = await updateSubmission(id, change);
    return { ...asItem(found!), noteVersion: (change.noteVersion ?? 0) + (change.note === undefined ? 0 : 1) };
  },
  clearEmail: async (_, id) => { await clearEmail(id); },
  deleteItem: async (_, id) => { await deleteSubmission(id); },
  state: async () => ({ account: { name: "Demo Person", email: "demo@example.org", role: "owner" }, minPassword: 12, version: "dev" }),
  setup: async () => ({}),
  signIn: async () => ({}),
  signOut: async () => {},
  addKey: async () => codes(),
  useKey: async () => {},
  recover: async () => {},
  keys: async () => ({ keys: [{ id: "a", name: "MacBook", created: now, used: now }], recoveryCodesLeft: 8 }),
  setPasskeyLogin: async () => {},
  deleteKey: async () => {},
  newCodes: async () => codes(),
  sessions: async () => [{ id: "a", device: "Safari, macOS", created: now, lastSeen: now, current: true }, { id: "b", device: "Chrome, Android", created: now, lastSeen: now }],
  endSession: async () => {},
  endOtherSessions: async () => {},
};
