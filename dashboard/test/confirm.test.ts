import assert from "node:assert/strict";
import test from "node:test";
import { admin, Failed, onConfirm } from "../src/lib/admin.ts";

type Answer = [number, object | undefined];

// fetch answers one by one and remembers what was asked.
function server(answers: Answer[]) {
  const asked: string[] = [];
  globalThis.fetch = (async (url: string, init?: RequestInit) => {
    asked.push(`${init?.method} ${url} ${init?.body ?? ""}`.trim());
    const [status, body] = answers.shift() ?? [500, { result: "internal" }];
    return new Response(status === 204 ? null : JSON.stringify(body), { status });
  }) as typeof fetch;
  return asked;
}

const stale: Answer = [403, { result: "sign_in_again" }];

test("a refused change is repeated once after the person confirmed", async () => {
  const asked = server([stale, [204, undefined]]);
  let questions = 0;
  onConfirm(async () => (questions++, true));
  await admin.deleteAccount("eve");
  assert.equal(questions, 1);
  assert.deepEqual(asked, ["DELETE api/admin/v1/accounts/eve", "DELETE api/admin/v1/accounts/eve"]);
});

test("the body is sent again as it was", async () => {
  const asked = server([stale, [204, undefined]]);
  onConfirm(async () => true);
  await admin.setAccess("eve", "member", [{ formId: "a", role: "editor" }]);
  assert.equal(asked.length, 2);
  assert.equal(asked[0], asked[1]);
  assert.match(asked[0]!, /"role":"member".*"formId":"a"/);
});

test("without a confirmation the refusal stays, and nothing is sent again", async () => {
  const asked = server([stale]);
  onConfirm(async () => false);
  await assert.rejects(admin.deleteAccount("eve"), (e: Failed) => e.code === "sign_in_again");
  assert.equal(asked.length, 1);
  onConfirm(undefined);
  server([stale]);
  await assert.rejects(admin.deleteAccount("eve"), (e: Failed) => e.code === "sign_in_again");
});

test("it is repeated once, not until it works", async () => {
  const asked = server([stale, stale, stale]);
  let questions = 0;
  onConfirm(async () => (questions++, true));
  await assert.rejects(admin.deleteAccount("eve"), (e: Failed) => e.code === "sign_in_again");
  assert.equal(questions, 1);
  assert.equal(asked.length, 2);
});

test("other refusals are not repeated and do not ask", async () => {
  const asked = server([[403, { result: "not_allowed" }]]);
  let questions = 0;
  onConfirm(async () => (questions++, true));
  await assert.rejects(admin.deleteAccount("eve"), (e: Failed) => e.code === "not_allowed");
  assert.equal(questions, 0);
  assert.equal(asked.length, 1);
});

test("confirming itself never asks to confirm", async () => {
  const asked = server([stale]);
  let questions = 0;
  onConfirm(async () => (questions++, true));
  await assert.rejects(admin.confirmPassword("secret"), (e: Failed) => e.code === "sign_in_again");
  assert.equal(questions, 0);
  assert.deepEqual(asked, ['POST api/admin/v1/confirm {"password":"secret"}']);
});
