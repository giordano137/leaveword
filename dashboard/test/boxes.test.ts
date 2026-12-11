import assert from "node:assert/strict";
import test from "node:test";
import { belongs, moveTo, reverse, shortcut } from "../src/lib/boxes.ts";

const open = { done: false, spam: false, starred: false };

test("a moved submission belongs to the box it was moved to", () => {
  for (const box of ["open", "done", "starred", "spam"] as const) {
    for (const from of [open, { ...open, done: true }, { ...open, spam: true }]) {
      assert.ok(belongs({ ...from, ...moveTo[box] }, box), `${JSON.stringify(from)} to ${box}`);
    }
  }
});

test("highlighted spans open and done, spam is apart", () => {
  assert.ok(belongs({ done: true, spam: false, starred: true }, "starred"));
  assert.ok(!belongs({ done: false, spam: true, starred: true }, "starred"));
  assert.ok(!belongs({ ...open, spam: true }, "open"));
});

test("undo puts back only what was changed", () => {
  assert.deepEqual(reverse({ done: false, spam: true, starred: true }, moveTo.done), { done: false, spam: true });
  assert.deepEqual(reverse(open, { starred: true }), { starred: false });
});

test("only the listed keys are shortcuts", () => {
  assert.equal(shortcut("J"), "next");
  assert.equal(shortcut("/"), "search");
  assert.equal(shortcut("x"), null);
  assert.equal(shortcut("Enter"), null);
});
