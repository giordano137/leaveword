import assert from "node:assert/strict";
import test from "node:test";
import { toDoc, toFields } from "../src/lib/design.ts";

test("an untouched design stays empty", () => {
  assert.deepEqual(toDoc(toFields({ roles: [] })), { roles: [] });
});

test("what was set survives the round trip", () => {
  const doc = { title: "Hi", accent: "#b97600", beam: true, logoPosition: "side" as const, widgetLogo: true, pageLayout: "centered" as const, pageLead: "a\nb", hideTrust: true, intents: { idea: { question: "Which?" } }, roles: ["Ops", "ISB"], logo: "data:image/png;base64,AA==" };
  assert.deepEqual(toDoc(toFields(doc)), doc);
});

test("roles are trimmed, without repetitions and empty lines", () => {
  assert.deepEqual(toDoc({ ...toFields({ roles: [] }), roles: " a \n\na\nb" }).roles, ["a", "b"]);
});
