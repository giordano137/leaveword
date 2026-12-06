import assert from "node:assert/strict";
import test from "node:test";
import { embedCode } from "../src/lib/embed.ts";

test("the code points at the server of the dashboard", () => {
  assert.equal(embedCode("https://q.example.org/#form/x", "abc"),
    '<script type="module" src="https://q.example.org/v1/widget.js"></script>\n<leave-word form="abc"></leave-word>');
  assert.match(embedCode("https://example.org/feedback/", "abc"), /example\.org\/feedback\/v1\/widget\.js/);
});
