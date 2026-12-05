import assert from "node:assert/strict";
import test from "node:test";
import { origin, textOn } from "../src/lib/check.ts";

test("text colour is readable on any accent", () => {
  assert.equal(textOn("#000000").color, "#fff");
  assert.equal(textOn("#ffee00").color, "#000");
  for (let v = 0; v < 256; v++) assert.ok(textOn("#" + v.toString(16).padStart(2, "0").repeat(3)).ratio >= 4.5);
});

test("only an origin is accepted", () => {
  assert.equal(origin(" https://Docs.Example.org:443/ "), "https://docs.example.org");
  for (const bad of ["docs.example.org", "https://a.example/path", "ftp://a.example", "https://u@a.example", "javascript:alert(1)", ""]) {
    assert.equal(origin(bad), null, bad);
  }
});
