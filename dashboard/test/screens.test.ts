import assert from "node:assert/strict";
import test from "node:test";
import { isAuth, screenFromHash } from "../src/lib/screens.ts";

test("only known screens are drawn", () => {
  assert.equal(screenFromHash("#setup"), "setup");
  assert.equal(screenFromHash(""), "forms");
  assert.equal(screenFromHash("#<img>"), "forms");
  assert.equal(screenFromHash("#form/doku"), "form/doku");
  assert.equal(screenFromHash("#form/../x"), "forms");
  assert.equal(isAuth("login"), true);
  assert.equal(isAuth("accounts"), false);
});
