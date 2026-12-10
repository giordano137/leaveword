import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { cleanMessage, cleanPage, isAnchor, isSection, length } from "../src/clean.ts";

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

test("a heading of the navigation is no section", () => {
  // Stands for an element inside the given ancestors.
  const heading = (id: string, ...inside: string[]) => ({
    id,
    closest: (selectors: string) => inside.find((tag) => selectors.split(", ").includes(tag)) ?? null,
  });
  assert.ok(isSection(heading("installation", "main", "article")));
  assert.ok(isSection(heading("installation", "header", "main")));
  // The table of contents of Starlight.
  assert.ok(!isSection(heading("starlight__on-this-page", "nav", "aside")));
  assert.ok(!isSection(heading("links", "footer")));
  assert.ok(!isSection(heading("a=b", "main")));
});
