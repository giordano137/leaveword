import assert from "node:assert/strict";
import { test } from "node:test";
import { accent, logo, textOn, transport, type Preview, webLink } from "../src/settings.ts";

const base = new URL("https://feedback.example.org/");

test("a preview neither loads nor sends anything", async () => {
  const shown: Preview = { intents: [{ id: "idea" }], roles: [], title: "Hi" };
  const server = transport(base, "abc", () => shown, () => assert.fail("the network was used"));
  assert.equal((await server.settings()).title, "Hi");
  assert.equal(await server.submit({ message: "x" }), null);
});

test("without a preview the server is asked", async () => {
  const calls: string[] = [];
  const server = transport(base, "a/b", () => undefined, async (url, init) => {
    calls.push(`${init.method ?? "GET"} ${url.pathname} ${init.credentials}`);
    return new Response("{}");
  });
  await server.settings();
  await server.submit({});
  assert.deepEqual(calls, ["GET /api/v1/forms/a%2Fb omit", "POST /api/v1/forms/a%2Fb/submissions omit"]);
});

test("colour and logo are checked", () => {
  assert.equal(accent("#0B6e75"), "#0B6e75");
  assert.equal(accent("red; background:url(x)"), undefined);
  assert.equal(textOn("#000000"), "#fff");
  assert.equal(textOn("#ffee00"), "#000");
  assert.equal(logo("/v1/logo/abc", base), "https://feedback.example.org/v1/logo/abc");
  assert.ok(logo("data:image/png;base64,AA", base));
  for (const bad of ["https://other.example/x.png", "//other.example/x.png", "javascript:alert(1)", "data:text/html,x", ""]) {
    assert.equal(logo(bad, base), undefined, bad);
  }
});

test("only web addresses are linked", () => {
  assert.equal(webLink("https://a.example/impressum"), "https://a.example/impressum");
  for (const bad of ["javascript:alert(1)", "data:text/html,x", "//a.example", " https://a.example", undefined]) assert.equal(webLink(bad), undefined);
});
