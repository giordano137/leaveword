import assert from "node:assert/strict";
import test from "node:test";
import { toBytes, toText } from "../src/lib/webauthn.ts";

test("base64url without padding, both ways", () => {
  for (const length of [0, 1, 2, 3, 32, 64]) {
    const bytes = Uint8Array.from({ length }, (_, i) => (i * 251) % 256);
    const text = toText(bytes.buffer);
    assert.doesNotMatch(text, /[+/=]/);
    assert.deepEqual(toBytes(text), bytes);
  }
  assert.equal(toText(Uint8Array.of(251, 255).buffer), "-_8");
});
