import assert from "node:assert/strict";
import test from "node:test";
import de from "../src/locales/de.json" with { type: "json" };
import en from "../src/locales/en.json" with { type: "json" };
import { initials, pickLanguage } from "../src/lib/text.ts";

test("every language has the same keys and no empty text", () => {
  assert.deepEqual(Object.keys(de).sort(), Object.keys(en).sort());
  for (const text of [...Object.values(de), ...Object.values(en)]) assert.notEqual(text.trim(), "");
});

test("the language follows the browser and falls back to English", () => {
  assert.equal(pickLanguage(["de-CH", "en"]), "de");
  assert.equal(pickLanguage(["fr-FR"]), "en");
  assert.equal(pickLanguage([]), "en");
});

test("initials", () => {
  assert.equal(initials("Demo Person"), "DP");
  assert.equal(initials("  mara  "), "M");
  assert.equal(initials(""), "?");
});
