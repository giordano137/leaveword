import assert from "node:assert/strict";
import test from "node:test";
import { accentForLogo, colours, origin, textOn } from "../src/lib/check.ts";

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

test("colours come from the most used strong pixels", () => {
  const px = (n: number, ...rgba: number[]) => Array.from({ length: n }, () => rgba).flat();
  const image = [...px(50, 255, 255, 255, 255), ...px(30, 200, 30, 40, 255), ...px(10, 20, 90, 200, 255), ...px(99, 0, 255, 0, 0), ...px(40, 90, 90, 90, 255)];
  assert.deepEqual(colours(image), ["#c81e28", "#145ac8"]);
  assert.deepEqual(colours(px(5, 0, 0, 0, 255)), []);
});

test("a logo colour leaves with its logo", () => {
  const start = { accent: "#0b6e75", beforeLogo: "" };
  const first = accentForLogo(start, "#aa0000");
  const second = accentForLogo(first, "#00aa00");
  assert.equal(second.accent, "#00aa00");
  assert.deepEqual(accentForLogo(second, undefined), start); // removed, or no colour
  assert.deepEqual(accentForLogo(start, undefined), start);
  // Chosen by hand afterwards: beforeLogo is cleared and the colour stays.
  assert.equal(accentForLogo({ accent: "#123456", beforeLogo: "" }, undefined).accent, "#123456");
});

test("a muted dark brand colour counts, cream on it does not", () => {
  const px = (n: number, ...rgba: number[]) => Array.from({ length: n }, () => rgba).flat();
  assert.deepEqual(colours([...px(80, 36, 59, 48, 255), ...px(20, 232, 228, 206, 255)]), ["#243b30"]);
});
