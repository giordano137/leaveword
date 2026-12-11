// Notes that could not be saved. They stay in memory for the length of the visit, so that the text is in
// the field again when its submission is shown again. Nothing is written to the browser's storage, and
// signing out forgets them.
const kept = new Map<string, string>();
const key = (formId: string, id: number) => `${formId}/${id}`;

/** Keeps the text, or forgets it for an empty one. */
export function keep(formId: string, id: number, text: string | null): void {
  if (text === null) kept.delete(key(formId, id));
  else kept.set(key(formId, id), text);
}

export const recall = (formId: string, id: number): string | undefined => kept.get(key(formId, id));
export const forget = (): void => kept.clear();
