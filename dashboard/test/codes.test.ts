import assert from "node:assert/strict";
import test from "node:test";
import { codesFile } from "../src/lib/codes.ts";

test("the file says what it belongs to and holds every code", () => {
  const file = codesFile(["aaaa-bbbb", "cccc-dddd"], "https://q.example.org:8443", "a@example.org", new Date("2026-12-05T23:00:00Z"));
  assert.equal(file.name, "quietform-recovery-codes-q.example.org-8443-2026-12-05.txt");
  assert.match(file.text, /q\.example\.org:8443\na@example\.org\n2026-12-05\n[\s\S]*\naaaa-bbbb\ncccc-dddd\n$/);
});
