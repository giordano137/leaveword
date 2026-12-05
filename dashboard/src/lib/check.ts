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

// The most used colours of an image, from RGBA pixels. Muted and dark brand
// colours count. Left out: transparent, nearly white (also cream), nearly black
// and pure grey.
export function colours(pixels: ArrayLike<number>, limit = 3): string[] {
  const groups = new Map<string, { n: number; r: number; g: number; b: number }>();
  for (let i = 0; i + 3 < pixels.length; i += 4) {
    const [r, g, b, a] = [pixels[i]!, pixels[i + 1]!, pixels[i + 2]!, pixels[i + 3]!];
    const high = Math.max(r, g, b);
    const low = Math.min(r, g, b);
    if (a < 200 || high - low < 16 || high < 40 || low > 190) continue;
    const key = `${r >> 5},${g >> 5},${b >> 5}`;
    const group = groups.get(key) ?? { n: 0, r: 0, g: 0, b: 0 };
    groups.set(key, { n: group.n + 1, r: group.r + r, g: group.g + g, b: group.b + b });
  }
  const hex = (sum: number, n: number) => Math.round(sum / n).toString(16).padStart(2, "0");
  return [...groups.values()]
    .sort((x, y) => y.n - x.n)
    .slice(0, limit)
    .map((c) => `#${hex(c.r, c.n)}${hex(c.g, c.n)}${hex(c.b, c.n)}`);
}

type Accent = { accent: string; beforeLogo: string };

// The accent after the logo was replaced or removed. A colour that came from
// the old logo does not outlive it. "found" is the new logo's colour, if any.
export function accentForLogo(now: Accent, found: string | undefined): Accent {
  const own = now.beforeLogo || now.accent;
  return found ? { accent: found, beforeLogo: own } : { accent: own, beforeLogo: "" };
}
