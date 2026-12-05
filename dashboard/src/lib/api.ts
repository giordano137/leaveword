// The only way components reach data. Today it returns made-up values, later it
// calls /api/admin/v1/ and the components stay as they are.
import { forms, query, seed, type Filter, type Form, type Submission } from "./mock.ts";
export type { Box, Filter, Form, Intent, Submission } from "./mock.ts";

export type FormSummary = Form & { open: number; unread: number; latest: Submission | null };

let submissions = seed(Date.now());
const copy = <T>(value: T): T => structuredClone(value);

export async function listForms(): Promise<FormSummary[]> {
  return forms.map((form) => {
    const open = submissions.filter((s) => s.formId === form.id && !s.done && !s.spam).sort((a, b) => b.id - a.id);
    return copy({ ...form, open: open.length, unread: open.filter((s) => s.unread).length, latest: open[0] ?? null });
  });
}

export async function listSubmissions(formId: string, filter: Filter, after: number | null = null) {
  return copy(query(submissions, formId, filter, after, 20));
}

export async function updateSubmission(id: number, change: Partial<Pick<Submission, "unread" | "done" | "spam" | "starred" | "note">>) {
  const found = submissions.find((s) => s.id === id);
  if (found) Object.assign(found, change);
}

export async function deleteSubmission(id: number) {
  submissions = submissions.filter((s) => s.id !== id);
}

export type Design = {
  greeting: string; subline: string; tiles: { label: string; question: string }[];
  roles: string; accent: string; beam: boolean;
  // A data URL here. The server will store the file and return its own address.
  logo: string;
  // The accent that applied before one was taken from a logo, "" if none was.
  beforeLogo: string;
};
export type FormSettings = { origins: string[]; retentionMonths: 0 | 6 | 12 };

const startDesign: Design = {
  greeting: "Schön, dass du da bist",
  subline: "Wir freuen uns, von dir zu hören. Ganz ohne Konto.",
  tiles: [
    { label: "Feedback geben", question: "Was ist dir aufgefallen?" },
    { label: "Idee teilen", question: "Welche Idee hast du?" },
    { label: "Etwas wünschen", question: "Was wünschst du dir?" },
    { label: "Frage stellen", question: "Was möchtest du wissen?" },
  ],
  roles: "Umsetzung\nISB\nGeschäftsleitung\nAndere",
  accent: "#0b6e75",
  beam: false,
  logo: "",
  beforeLogo: "",
};

// Visitors see "published" until the draft is published.
const designs = new Map<string, { published: Design; draft: Design }>();
const design = (id: string) => {
  if (!designs.has(id)) designs.set(id, { published: copy(startDesign), draft: copy(startDesign) });
  return designs.get(id)!;
};
const settingsOf = new Map<string, FormSettings>();

export async function getDesign(id: string) {
  return copy(design(id));
}
export async function saveDraft(id: string, draft: Design) {
  design(id).draft = copy(draft);
}
export async function publishDesign(id: string) {
  design(id).published = copy(design(id).draft);
}
export async function getFormSettings(id: string): Promise<FormSettings> {
  const form = forms.find((f) => f.id === id);
  return copy(settingsOf.get(id) ?? { origins: form ? [form.origin] : [], retentionMonths: 0 });
}
export async function saveFormSettings(id: string, value: FormSettings) {
  settingsOf.set(id, copy(value));
}
export async function deleteForm(id: string) {
  const index = forms.findIndex((f) => f.id === id);
  if (index >= 0) forms.splice(index, 1);
  submissions = submissions.filter((s) => s.formId !== id);
}

export type Role = "admin" | "editor" | "viewer";
export type Account = { name: string; email: string; role: Role; pendingRequests: number };

// Shown once after a key was added. Made up here, the server creates real ones.
export async function newRecoveryCodes(): Promise<string[]> {
  return ["DEMO-0001", "DEMO-0002", "DEMO-0003", "DEMO-0004", "DEMO-0005", "DEMO-0006", "DEMO-0007", "DEMO-0008"];
}

export async function currentAccount(): Promise<Account> {
  return { name: "Demo Person", email: "demo@example.org", role: "admin", pendingRequests: 1 };
}
