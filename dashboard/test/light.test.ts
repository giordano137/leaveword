import assert from "node:assert/strict";
import test from "node:test";
import { blocks, spans } from "../src/lib/light.ts";

test("headings, lists and code", () => {
  const out = blocks("# Titel\n\nText\n- a\n- **b**\n3. c\n```\n**roh**\n```");
  assert.deepEqual(out.map((b) => b.kind), ["heading", "text", "list", "list", "code"]);
  assert.deepEqual(out[3], { kind: "list", ordered: true, start: 3, items: [[{ style: "plain", text: "c" }]] });
  assert.deepEqual(out[4], { kind: "code", text: "**roh**" });
});

test("bold, italic and inline code", () => {
  assert.deepEqual(spans("a **b** *c* `*d*`").filter((s) => s.style !== "plain").map((s) => [s.style, s.text]), [
    ["bold", "b"],
    ["italic", "c"],
    ["code", "*d*"],
  ]);
});

test("stars that are not formatting, links, images and HTML stay text", () => {
  for (const source of ["2*3*4", "a * b * c", "****", "#kein Titel", "[x](http://a.example)", "![x](http://a.example/p.png)", "<img src=x onerror=alert(1)>"]) {
    assert.deepEqual(blocks(source), [{ kind: "text", spans: [{ style: "plain", text: source }] }], source);
  }
});

test("an unclosed code fence keeps its text", () => {
  assert.deepEqual(blocks("```\nrest"), [{ kind: "code", text: "rest" }]);
});
