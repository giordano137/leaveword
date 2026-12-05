import { t } from "./settings.svelte.ts";
import { locales, type Key } from "./text.ts";

export function errorText(code: string): string {
  const key = "err_" + code;
  return t((key in locales.en ? key : "err_internal") as Key);
}
