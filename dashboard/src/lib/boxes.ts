// Which submissions a box holds, and what moving one into a box changes. The server decides what
// a box lists, this only tells whether a changed submission stays in the shown one.
import type { Box, Item, ItemChange } from "./admin.ts";

type Flags = Pick<Item, "done" | "spam" | "starred">;

/** Highlighted spans open and done, so good ones do not disappear once handled. Spam is apart. */
export function belongs(item: Flags, box: Box): boolean {
  if (box === "spam") return item.spam;
  if (item.spam) return false;
  return box === "starred" ? item.starred : item.done === (box === "done");
}

export const moveTo: Record<Box, ItemChange> = {
  open: { done: false, spam: false },
  done: { done: true, spam: false },
  starred: { starred: true, spam: false },
  spam: { spam: true },
};

/** The change that puts back what the given one overwrote. */
export function reverse(before: Flags, change: ItemChange): ItemChange {
  const keys = (["done", "spam", "starred"] as const).filter((key) => change[key] !== undefined);
  return Object.fromEntries(keys.map((key) => [key, before[key]]));
}

/** What the key asks for, null for a key that is no shortcut. */
export function shortcut(key: string): "next" | "previous" | "done" | "star" | "search" | null {
  const keys = { j: "next", k: "previous", e: "done", s: "star", "/": "search" } as const;
  return keys[key.toLowerCase() as keyof typeof keys] ?? null;
}
