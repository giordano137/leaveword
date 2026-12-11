import assert from "node:assert/strict";
import test from "node:test";
import { formOf, isAuth, screenFor, screenFromHash } from "../src/lib/screens.ts";

test("only known screens are drawn", () => {
  assert.equal(screenFromHash("#setup"), "setup");
  assert.equal(screenFromHash(""), "forms");
  assert.equal(screenFromHash("#<img>"), "forms");
  assert.equal(screenFromHash("#form/doku"), "form/doku");
  assert.equal(screenFromHash("#invite/AB12cd"), "invite/AB12cd");
  assert.equal(screenFromHash("#invite/../x"), "forms");
  assert.equal(isAuth("invite/abc"), true);
  assert.equal(screenFor({ account: {} }, "invite/abc"), "invite/abc");
  assert.equal(screenFromHash("#form/../x"), "forms");
  assert.equal(isAuth("login"), true);
  assert.equal(isAuth("accounts"), false);
});

test("the server decides which screens can be seen", () => {
  assert.equal(screenFor({}, "forms"), "login");
  assert.equal(screenFor({}, "accounts"), "login");
  assert.equal(screenFor({ setup: true }, "forms"), "setup");
  assert.equal(screenFor({ next: "use_key" }, "forms"), "key");
  assert.equal(screenFor({ next: "use_key" }, "recover"), "recover");
  assert.equal(screenFor({ next: "add_key" }, "account"), "addkey");
  assert.equal(screenFor({ account: {} }, "login"), "forms");
  assert.equal(screenFor({ account: {} }, "account"), "account");
});

test("a form has an address for each of its parts", () => {
  assert.equal(screenFromHash("#form/abc/design"), "form/abc/design");
  assert.equal(screenFromHash("#form/abc/other"), "forms");
  assert.deepEqual(formOf("form/abc"), { id: "abc", part: "inbox" });
  assert.deepEqual(formOf("form/abc/settings"), { id: "abc", part: "settings" });
  assert.equal(formOf("accounts"), null);
});

test("the parts of the settings have addresses", () => {
  assert.equal(screenFromHash("#account/devices"), "account/devices");
  assert.equal(screenFromHash("#accounts/invitations"), "accounts/invitations");
  assert.equal(screenFromHash("#account/nothing"), "forms");
});
