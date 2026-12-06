import assert from "node:assert/strict";
import test from "node:test";
import { accessOf, grantable, grants, isStaff, mayManage } from "../src/lib/roles.ts";

test("everyone manages the level below and nobody the own", () => {
  assert.equal(mayManage("owner", "admin"), true);
  assert.equal(mayManage("owner", "member"), true);
  assert.equal(mayManage("admin", "member"), true);
  for (const role of ["owner", "admin", "member"] as const) assert.equal(mayManage(role, role), false);
  assert.equal(mayManage("admin", "owner"), false);
  assert.equal(mayManage("member", "admin"), false);
});

test("only roles below the own are given, never owner", () => {
  assert.deepEqual(grantable("owner"), ["admin", "member"]);
  assert.deepEqual(grantable("admin"), ["member"]);
  assert.deepEqual(grantable("member"), []);
});

test("owners and admins are staff", () => {
  assert.equal(isStaff("owner"), true);
  assert.equal(isStaff("admin"), true);
  assert.equal(isStaff("member"), false);
  assert.equal(isStaff(undefined), false);
});

test("roles on forms go back and forth", () => {
  const access = [{ formId: "a", role: "editor" as const }, { formId: "b", role: "viewer" as const }];
  assert.deepEqual(grants(access), { a: "editor", b: "viewer" });
  assert.deepEqual(accessOf(grants(access)), access);
  assert.deepEqual(accessOf({}), []);
});
