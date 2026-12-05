// The page of a submission without the host, which the form page already names.
// The value is from a stranger: it is only ever shown as text.
export function pageName(url: string): string {
  try {
    const u = new URL(url);
    return decodeURI(u.pathname + u.hash);
  } catch {
    return url;
  }
}
