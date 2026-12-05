import assert from "node:assert/strict";
import test from "node:test";
import { pageName } from "../src/lib/pageName.ts";

test("path and section, or the text as it is", () => {
  assert.equal(pageName("https://a.example/doku/%C3%A4#start", "Home"), "/doku/ä#start");
  assert.equal(pageName("https://a.example/%E0%A4%A", "Home"), "https://a.example/%E0%A4%A");
  assert.equal(pageName("not a url", "Home"), "not a url");
  assert.equal(pageName("https://a.example/", "Home"), "Home");
  assert.equal(pageName("https://a.example/#start", "Home"), "Home#start");
});
