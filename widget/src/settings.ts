// What the server says about a form. Everything marked optional falls back to
// the built-in texts and colours (ADR 0008: only additions).
export type Settings = {
  intents: { id: string; label?: string; question?: string }[];
  roles: string[];
  maxMessage: number;
  token: string;
  title?: string;
  lead?: string;
  accent?: string;
  logo?: string;
  /** Missing: the widget decides by the room it has and the shape of the logo. */
  logoPosition?: "top" | "side";
  beam?: boolean;
  /** Sent only to the form page of the server. */
  page?: { layout?: "centered"; lead?: string; trust: boolean; imprint?: string; privacy?: string };
};

/** Settings handed in by the dashboard to look at a form that is not saved. */
export type Preview = Omit<Settings, "token" | "maxMessage">;

type Fetch = (url: URL, init: RequestInit) => Promise<Response>;

/** The only place that talks to the server. A preview never does. */
export function transport(base: URL, form: string, preview: () => Preview | undefined, send: Fetch) {
  const endpoint = (path: string) => new URL(`api/v1/forms/${encodeURIComponent(form)}${path}`, base);
  return {
    async settings(): Promise<Settings> {
      const shown = preview();
      if (shown) return { ...shown, maxMessage: 10000, token: "" };
      const response = await send(endpoint(""), { credentials: "omit" });
      if (!response.ok) throw new Error(`settings: ${response.status}`);
      return (await response.json()) as Settings;
    },
    /** null in a preview: nothing was sent. */
    async submit(payload: unknown): Promise<Response | null> {
      if (preview()) return null;
      return send(endpoint("/submissions"), {
        method: "POST",
        credentials: "omit",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload),
      });
    },
  };
}

/** A six-digit hex colour, or nothing. */
export function accent(value: string | undefined): string | undefined {
  return value && /^#[0-9a-f]{6}$/i.test(value) ? value : undefined;
}

/** White or black, whichever reads better on the colour. */
export function textOn(hex: string): "#fff" | "#000" {
  const [r, g, b] = [1, 3, 5].map((i) => {
    const c = parseInt(hex.slice(i, i + 2), 16) / 255;
    return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  const light = 0.2126 * r! + 0.7152 * g! + 0.0722 * b!;
  return 1.05 / (light + 0.05) >= (light + 0.05) / 0.05 ? "#fff" : "#000";
}

/** A web address to link to, or nothing: never a script address. */
export function webLink(value: string | undefined): string | undefined {
  return value && /^https?:\/\//i.test(value) ? value : undefined;
}

/** A logo comes from the leaveword server itself, or as image data in a preview. */
export function logo(value: string | undefined, base: URL): string | undefined {
  if (!value) return undefined;
  if (/^data:image\/(png|webp|svg\+xml)[;,]/.test(value)) return value;
  try {
    const url = new URL(value, base);
    return url.origin === base.origin && /^https?:$/.test(url.protocol) ? url.href : undefined;
  } catch {
    return undefined;
  }
}

/**
 * The server a `server` attribute names: https (http only for localhost), the
 * address of a host and nothing else. Anything else is undefined, so a wrong
 * value never sends messages somewhere other than where the script is from.
 */
export function serverAddress(value: string | null): URL | undefined {
  if (!value) return undefined;
  try {
    const url = new URL(value);
    if (url.protocol !== "https:" && !(url.protocol === "http:" && url.hostname === "localhost")) return undefined;
    // The only href of a bare host is its origin and a slash: no path, query,
    // fragment or credentials survive this comparison.
    return url.href === `${url.origin}/` ? url : undefined;
  } catch {
    return undefined;
  }
}
