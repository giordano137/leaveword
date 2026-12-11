export const authScreens = ["login", "key", "recover", "setup", "invite", "addkey", "codes", "pending"] as const;
export type AuthScreen = (typeof authScreens)[number];
export const pages = ["forms", "account", "accounts"] as const;
export type Page = (typeof pages)[number];
/** The parts of the settings of oneself and of the accounts, each with an address. */
export const sections = ["account", "account/password", "account/devices", "account/look", "accounts", "accounts/invitations"] as const;
export type Section = (typeof sections)[number];
export type Screen = AuthScreen | Page | Section | `form/${string}` | `invite/${string}`;

export const isSection = (screen: Screen): screen is Section => (sections as readonly string[]).includes(screen);

export type FormPart = "inbox" | "design" | "settings";

/** The form and the part of it that a screen names, null for every other screen. */
export function formOf(screen: Screen): { id: string; part: FormPart } | null {
  const [kind, id, part] = screen.split("/");
  return kind === "form" && id ? { id, part: (part ?? "inbox") as FormPart } : null;
}

/** The token of an invitation or reset link. It stays behind "#", so no server sees it. */
export const linkToken = (screen: Screen): string => (screen.startsWith("invite/") ? screen.slice(7) : "");

// The part after "#" names the screen. It only chooses what is drawn, it grants nothing:
// every right is checked by the server.
export function screenFromHash(hash: string): Screen {
  const name = hash.replace(/^#/, "");
  if (/^form\/[a-z0-9]+(\/(design|settings))?$/.test(name) || /^invite\/[A-Za-z0-9]+$/.test(name)) return name as Screen;
  return [...authScreens, ...pages, ...sections].find((s) => s === name) ?? "forms";
}

export function isAuth(screen: Screen): screen is AuthScreen | `invite/${string}` {
  return (authScreens as readonly string[]).includes(screen) || screen.startsWith("invite/");
}

type SessionState = { setup?: boolean; next?: "add_key" | "use_key"; account?: object };

// Which screen the server's answer allows. The part after "#" only chooses
// among those.
export function screenFor(state: SessionState, wanted: Screen): Screen {
  if (state.setup) return "setup";
  // A link works whoever is signed in.
  if (wanted.startsWith("invite/")) return wanted;
  if (state.next === "add_key") return "addkey";
  if (state.next === "use_key") return wanted === "recover" ? "recover" : "key";
  if (!state.account) return "login";
  return isAuth(wanted) ? "forms" : wanted;
}
