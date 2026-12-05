// White or black, whichever reads better on the colour. One of both always
// reaches at least 4.5 to 1.
export function textOn(hex: string): { color: "#fff" | "#000"; ratio: number } {
  const [r, g, b] = [1, 3, 5].map((i) => {
    const c = parseInt(hex.slice(i, i + 2), 16) / 255;
    return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  const light = 0.2126 * r! + 0.7152 * g! + 0.0722 * b!;
  const white = 1.05 / (light + 0.05);
  const black = (light + 0.05) / 0.05;
  return white >= black ? { color: "#fff", ratio: white } : { color: "#000", ratio: black };
}

// The same rule as in the server: what a browser sends as Origin.
// The server checks again, this only helps while typing.
export function origin(input: string): string | null {
  try {
    const url = new URL(input.trim());
    const bare = url.pathname === "/" && !url.search && !url.hash && !url.username && !url.password;
    return bare && (url.protocol === "https:" || url.protocol === "http:") ? url.origin : null;
  } catch {
    return null;
  }
}
