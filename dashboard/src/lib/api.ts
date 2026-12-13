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
  return found && copy(found);
}

export async function clearEmail(id: number) {
  const found = submissions.find((s) => s.id === id);
  if (found) found.email = "";
}

export async function deleteSubmission(id: number) {
  submissions = submissions.filter((s) => s.id !== id);
}
