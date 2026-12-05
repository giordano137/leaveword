import de from "../locales/de.json" with { type: "json" };
import en from "../locales/en.json" with { type: "json" };

// A new language is one file and one line here.
export const locales = { en, de };
export type Language = keyof typeof locales;
export type Key = keyof typeof en;

export function pickLanguage(preferred: readonly string[]): Language {
  for (const tag of preferred) {
    const base = tag.toLowerCase().split("-")[0]!;
    if (base in locales) return base as Language;
  }
  return "en";
}

export function initials(name: string): string {
  const words = name.trim().split(/\s+/).filter(Boolean);
  const first = words[0]?.[0] ?? "?";
  const last = words.length > 1 ? words[words.length - 1]![0]! : "";
  return (first + last).toUpperCase();
}
