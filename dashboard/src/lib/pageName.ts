// The page of a submission without the host, which the form page already names.
// The value is from a stranger: it is only ever shown as text.
// A lone slash reads like a separator, so the start page gets a word.
export function pageName(url: string, home: string): string {
  try {
    const u = new URL(url);
    const path = decodeURI(u.pathname);
    return (path === "/" ? home : path) + decodeURI(u.hash);
  } catch {
    return url;
  }
}
