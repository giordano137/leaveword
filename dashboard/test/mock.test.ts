import assert from "node:assert/strict";
import test from "node:test";
import { query, seed, type Filter } from "../src/lib/mock.ts";

const all = seed(0);
const filter: Filter = { box: "open", intent: "", page: "", search: "" };

test("pages do not overlap and spam stays apart", () => {
  const first = query(all, "doku", filter, null, 10);
  const second = query(all, "doku", filter, first.items.at(-1)!.id, 10);
  assert.equal(first.more, true);
  assert.ok(second.items[0]!.id < first.items.at(-1)!.id);
  assert.ok([...first.items, ...second.items].every((s) => !s.spam && !s.done && s.formId === "doku"));
  assert.ok(query(all, "doku", { ...filter, box: "spam" }, null, 100).items.every((s) => s.spam));
});

test("search and filters narrow the result", () => {
  const found = query(all, "doku", { ...filter, search: "VORLAGE", intent: "question" }, null, 100).items;
  assert.ok(found.every((s) => s.intent === "question" && s.message.includes("Vorlage")));
});

test("highlighted ones are found whether open or done, never in spam", () => {
  const marked = seed(0).map((s) => ({ ...s, starred: true }));
  const found = query(marked, "doku", { ...filter, box: "starred" }, null, 200).items;
  assert.ok(found.some((s) => s.done) && found.some((s) => !s.done));
  assert.ok(found.every((s) => !s.spam));
});
