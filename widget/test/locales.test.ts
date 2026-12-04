import assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import { test } from "node:test";

const dir = new URL("../src/locales/", import.meta.url);
const read = (name: string): Record<string, string> => JSON.parse(readFileSync(new URL(name, dir), "utf8"));
const english = read("en.json");

test("every language has the same texts as English", () => {
  const files = readdirSync(dir).filter((f) => f.endsWith(".json"));
  assert.ok(files.length >= 3);
  for (const file of files) {
    const table = read(file);
    assert.deepEqual(Object.keys(table).sort(), Object.keys(english).sort(), file);
    for (const [key, value] of Object.entries(table)) {
      assert.ok(value.trim(), `${file}: ${key} is empty`);
      assert.equal(value.includes("{n}"), english[key]!.includes("{n}"), `${file}: ${key} placeholder`);
    }
  }
});

test("every language file is registered", () => {
  const source = readFileSync(new URL("../src/i18n.ts", import.meta.url), "utf8");
  for (const file of readdirSync(dir)) assert.ok(source.includes(`./locales/${file}`), file);
});
