// Shades of an accent colour that keep its hue, computed in OKLCH.
type Lch = { l: number; c: number; h: number };

const linear = (v: number) => (v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4);
const gamma = (v: number) => (v <= 0.0031308 ? v * 12.92 : 1.055 * v ** (1 / 2.4) - 0.055);
const channels = (hex: string) => [1, 3, 5].map((i) => linear(parseInt(hex.slice(i, i + 2), 16) / 255)) as [number, number, number];

export function luminance(hex: string): number {
  const [r, g, b] = channels(hex);
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

export function contrast(a: string, b: string): number {
  const [low, high] = [luminance(a), luminance(b)].sort((x, y) => x - y) as [number, number];
  return (high + 0.05) / (low + 0.05);
}

function toLch(hex: string): Lch {
  const [r, g, b] = channels(hex);
  const l = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b);
  const m = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b);
  const s = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b);
  const L = 0.2104542553 * l + 0.793617785 * m - 0.0040720468 * s;
  const A = 1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s;
  const B = 0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s;
  return { l: L, c: Math.hypot(A, B), h: Math.atan2(B, A) };
}

function toHex({ l, c, h }: Lch): string {
  const A = c * Math.cos(h), B = c * Math.sin(h);
  const x = (l + 0.3963377774 * A + 0.2158037573 * B) ** 3;
  const y = (l - 0.1055613458 * A - 0.0638541728 * B) ** 3;
  const z = (l - 0.0894841775 * A - 1.291485548 * B) ** 3;
  return "#" + [
    4.0767416621 * x - 3.3077115913 * y + 0.2309699292 * z,
    -1.2684380046 * x + 2.6097574011 * y - 0.3413193965 * z,
    -0.0041960863 * x - 0.7034186147 * y + 1.707614701 * z,
  ].map((v) => Math.round(Math.min(1, Math.max(0, gamma(Math.max(0, v)))) * 255).toString(16).padStart(2, "0")).join("");
}

/** Colour strength for muted brand colours. Grey stays grey. */
const livelier = (c: number) => (c < 0.015 ? c : Math.max(c, 0.09));

/** A fresh shade for the soft light behind the greeting. */
export function tint(hex: string): string {
  const { c, h } = toLch(hex);
  return toHex({ l: 0.7, c: livelier(c), h });
}

/** The accent for dark pages: unchanged if it stands out, otherwise lighter. */
export function onDark(hex: string): string {
  const page = "#16181d";
  if (contrast(hex, page) >= 4.5) return hex;
  const { l, c, h } = toLch(hex);
  for (let light = Math.max(l, 0.55); light < 0.97; light += 0.02) {
    const shade = toHex({ l: light, c: livelier(c), h });
    if (contrast(shade, page) >= 4.5) return shade;
  }
  return "#ffffff";
}

/** Instead of plain black on an accent: a very dark shade of it, if readable. */
export function softBlack(hex: string): string {
  const { c, h } = toLch(hex);
  const shade = toHex({ l: 0.2, c: Math.min(c, 0.04), h });
  return contrast(shade, hex) >= 4.5 ? shade : "#000000";
}
