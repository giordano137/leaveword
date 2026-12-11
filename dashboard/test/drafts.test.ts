import assert from "node:assert/strict";
import test from "node:test";
import { forget, keep, recall } from "../src/lib/drafts.ts";

test("an unsaved note is there again for its submission and no other", () => {
  keep("a", 5, "Beantworten");
  assert.equal(recall("a", 5), "Beantworten");
  assert.equal(recall("a", 6), undefined);
  assert.equal(recall("b", 5), undefined);
});

test("a saved note is forgotten, an emptied one is kept as empty", () => {
  keep("a", 5, "x");
  keep("a", 5, null);
  assert.equal(recall("a", 5), undefined);
  keep("a", 7, "");
  assert.equal(recall("a", 7), "");
});

test("forgetting drops them all", () => {
  keep("a", 1, "x");
  keep("b", 2, "y");
  forget();
  assert.equal(recall("a", 1), undefined);
  assert.equal(recall("b", 2), undefined);
});
