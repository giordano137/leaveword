import { locales, pickLanguage, type Key, type Language } from "./text.ts";

export type Theme = "system" | "light" | "dark";

// Kept in the browser until accounts exist on the server.
function read(name: string): string | null {
  try { return localStorage.getItem(name); } catch { return null; }
}
function write(name: string, value: string) {
  try { localStorage.setItem(name, value); } catch { /* private window */ }
}

const savedTheme = read("theme");
const savedLanguage = read("language");
const savedKeys = read("shortcuts");

export const settings = $state({
  // Single keys can get in the way of speech input, so they can be turned off (WCAG 2.1.4).
  shortcuts: savedKeys !== "off",
  theme: (savedTheme === "light" || savedTheme === "dark" ? savedTheme : "system") as Theme,
  language: (savedLanguage && savedLanguage in locales ? savedLanguage : pickLanguage(navigator.languages)) as Language,
});

export function t(key: Key): string {
  return locales[settings.language][key];
}

export function setTheme(theme: Theme) {
  settings.theme = theme;
  write("theme", theme);
  apply();
}

export function setLanguage(language: Language) {
  settings.language = language;
  write("language", language);
  apply();
}

export function setShortcuts(on: boolean) {
  settings.shortcuts = on;
  write("shortcuts", on ? "on" : "off");
}

export function apply() {
  const root = document.documentElement;
  root.lang = settings.language;
  if (settings.theme === "system") delete root.dataset.theme;
  else root.dataset.theme = settings.theme;
}
