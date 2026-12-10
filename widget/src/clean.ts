// Cleaning that mirrors the server, so that "What is sent" shows exactly what is
// stored. The server stays the authority.

const hidden = /(?![\n\t])[\p{Cc}\p{Bidi_Control}]/gu;
const anchor = /^[\p{L}\p{M}\p{Nd}\-_.:]{1,100}$/u;

export function cleanMessage(text: string): string {
  return text.replace(/\r\n/g, "\n").replace(hidden, "").trim();
}

/** Characters as the server counts them. */
export function length(text: string): number {
  return [...text].length;
}

export function isAnchor(id: string): boolean {
  return anchor.test(id);
}

// A table of contents or a sidebar has headings too, but they are no section of
// the page. "header" is left out on purpose: some sites put real headings in one.
const around = "nav, aside, footer, [role=navigation], [role=complementary], [role=contentinfo]";

/** Whether a heading names a section of the content, to be offered to the reader. */
export function isSection(heading: { id: string; closest(selectors: string): unknown }): boolean {
  return isAnchor(heading.id) && !heading.closest(around);
}

/** Scheme, host, path and a fragment that looks like a heading anchor. */
export function cleanPage(address: string): string {
  const url = new URL(address);
  let fragment = url.hash.slice(1);
  try {
    fragment = decodeURIComponent(fragment);
  } catch {
    fragment = "";
  }
  return url.protocol + "//" + url.host + url.pathname + (isAnchor(fragment) ? url.hash : "");
}
