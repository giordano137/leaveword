import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { cleanMessage, cleanPage, isAnchor, length } from "../src/clean.ts";

// The same cases as the server, so that both stay in step.
const cases: { in: string; want: string }[] = JSON.parse(
  readFileSync(new URL("../../testdata/page-addresses.json", import.meta.url), "utf8"),
);

test("page addresses match the server", () => {
  assert.ok(cases.length > 0);
  for (const c of cases) assert.equal(cleanPage(c.in), c.want, c.in);
});

test("messages are cleaned like on the server", () => {
  assert.equal(
    cleanMessage("a\r\nb\tc \x1b[2Jd\re‮f \u{1F469}‍\u{1F4BB}  "),
    "a\nb\tc [2Jdef \u{1F469}‍\u{1F4BB}",
  );
  assert.equal(length("ä\u{1F469}"), 2);
});

test("anchors", () => {
  assert.ok(isAnchor("risk-analysis"));
  assert.ok(isAnchor("übersicht"));
  assert.ok(!isAnchor("a=b"));
  assert.ok(!isAnchor("x".repeat(101)));
  assert.ok(!isAnchor(""));
});
