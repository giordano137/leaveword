import assert from "node:assert/strict";
import test from "node:test";
import { linkURL } from "../src/lib/linkURL.ts";

test("the token is only behind #", () => {
  const url = new URL(linkURL("https://q.example.org/#accounts", "AB12"));
  assert.equal(url.href, "https://q.example.org/#invite/AB12");
  assert.equal(url.pathname + url.search, "/");
});
