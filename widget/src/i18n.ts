// One language is one file in locales/. Add it here and nowhere else.
import de from "./locales/de.json" with { type: "json" };
import deFormal from "./locales/de-formal.json" with { type: "json" };
import en from "./locales/en.json" with { type: "json" };

export const locales: Record<string, Record<string, string>> = { en, de, "de-formal": deFormal };

/** Texts for a language tag such as "de-AT". Unknown languages get English. */
export function texts(lang: string, formal: boolean): (key: string) => string {
  const base = lang.toLowerCase().split("-")[0] ?? "";
  const table = (formal ? locales[base + "-formal"] : undefined) ?? locales[base] ?? locales["en"]!;
  return (key) => table[key] ?? locales["en"]![key] ?? key;
}
