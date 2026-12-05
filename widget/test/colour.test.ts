import assert from "node:assert/strict";
import { test } from "node:test";
import { contrast, onDark, softBlack, tint } from "../src/colour.ts";

const rgb = (hex: string) => [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16)) as [number, number, number];

test("on dark pages a dark accent is lightened and keeps its hue", () => {
  const green = onDark("#243b30");
  assert.ok(contrast(green, "#16181d") >= 4.5, green);
  const [r, g, b] = rgb(green);
  assert.ok(g > r && g > b, `not green: ${green}`);
  assert.equal(onDark("#6ccbd3"), "#6ccbd3");
});

test("every accent ends up readable on dark, grey stays grey", () => {
  for (const hex of ["#000000", "#0000ff", "#ff0000", "#243b30", "#555555", "#ffffff"]) {
    assert.ok(contrast(onDark(hex), "#16181d") >= 4.5, hex);
  }
  const [r, g, b] = rgb(tint("#555555"));
  assert.ok(Math.max(r, g, b) - Math.min(r, g, b) <= 2);
});

test("text on a lightened accent stays readable", () => {
  for (const hex of ["#243b30", "#0000ff", "#ff0000", "#000000", "#555555"]) {
    const ground = onDark(hex);
    const text = softBlack(ground);
    assert.ok(contrast(text, ground) >= 4.5, `${hex}: ${text} on ${ground}`);
  }
});
