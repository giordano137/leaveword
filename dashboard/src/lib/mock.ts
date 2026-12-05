// Made-up forms and submissions, and the rules a server would apply to them.
export type Intent = "feedback" | "idea" | "wish" | "question";
export type Box = "open" | "done" | "starred" | "spam";
export type Submission = {
  id: number; formId: string; intent: Intent; message: string; role: string; email: string;
  page: string; createdAt: number; unread: boolean; done: boolean; spam: boolean; starred: boolean; note: string;
};
export type Form = { id: string; name: string; origin: string; pages: string[] };
export type Filter = { box: Box; intent: Intent | ""; page: string; search: string };

export const forms: Form[] = [
  { id: "doku", name: "Grundschutz++ Doku", origin: "https://doku.example.org", pages: ["/anforderungen", "/einstieg", "/methodik", "/glossar"] },
  { id: "projekt", name: "Projektdoku", origin: "https://projekt.example.org", pages: ["/install", "/api", "/changelog"] },
];

const intents: Intent[] = ["feedback", "idea", "wish", "question"];
const messages = [
  "Wo finde ich die Vorlage zu diesem Abschnitt?",
  "Eine Checkliste zum Abhaken wäre stark.",
  "Auf dem Handy läuft die Tabelle aus dem Bild.",
  "Bitte ein Beispiel für kleine Unternehmen. Die jetzigen setzen eine eigene IT-Abteilung voraus, die haben wir nicht.",
  "Sehr hilfreich, danke!",
  "Gilt das auch für externe Dienstleister?",
  "The example does not match the heading above it.",
];

const essay = [
  "Ich arbeite seit drei Wochen mit der Anleitung und möchte etwas ausführlicher werden.",
  "Der Einstieg ist gut verständlich. Schwierig wird es ab dem dritten Schritt: Dort werden Begriffe benutzt, die erst im Glossar erklärt sind, ohne dass darauf verwiesen wird.",
  "## Mein Vorschlag\n- Begriffe beim **ersten** Auftreten verlinken\n- ein durchgehendes Beispiel für einen Betrieb mit zehn Leuten\n- am Ende jedes Abschnitts sagen, was man jetzt in der Hand haben sollte",
  "Davon abgesehen: danke für die Arbeit. Ohne die Seite wäre ich nicht so weit gekommen.",
].join("\n\n");

export function seed(now: number): Submission[] {
  return forms.flatMap((form, f) =>
    Array.from({ length: f === 0 ? 90 : 14 }, (_, i) => ({
      id: (f + 1) * 1000 - i,
      formId: form.id,
      intent: intents[(i * 7 + f) % intents.length]!,
      message: i === 1 ? essay : messages[(i * 3 + f * 2) % messages.length]!,
      role: ["", "Umsetzung", "ISB", ""][i % 4]!,
      email: i % 4 === 1 ? `reader${i}@example.org` : "",
      page: form.pages[(i * 5) % form.pages.length]!,
      createdAt: now - (i * 5 + f) * 3_600_000,
      unread: i < 3,
      done: i > 40 || (f === 1 && i > 8),
      spam: i % 29 === 7,
      starred: false,
      note: "",
    })),
  );
}

// Newest first. "after" is the ID of the last submission already shown, so
// pages stay correct when new ones arrive.
export function query(all: Submission[], formId: string, filter: Filter, after: number | null, limit: number) {
  const search = filter.search.trim().toLowerCase();
  const matches = all
    .filter((s) => s.formId === formId)
    // "starred" spans open and done, so good ones do not disappear once handled.
    .filter((s) => (filter.box === "spam" ? s.spam : !s.spam && (filter.box === "starred" ? s.starred : s.done === (filter.box === "done"))))
    .filter((s) => !filter.intent || s.intent === filter.intent)
    .filter((s) => !filter.page || s.page === filter.page)
    .filter((s) => !search || `${s.message}\n${s.email}`.toLowerCase().includes(search))
    .sort((a, b) => b.id - a.id);
  const rest = after === null ? matches : matches.filter((s) => s.id < after);
  return { items: rest.slice(0, limit), more: rest.length > limit };
}
