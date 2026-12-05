export const authScreens = ["login", "key", "recover", "setup", "invite", "addkey", "codes", "pending"] as const;
export type AuthScreen = (typeof authScreens)[number];
export const pages = ["forms", "account", "accounts"] as const;
export type Page = (typeof pages)[number];
export type Screen = AuthScreen | Page | `form/${string}`;

// The part after "#" names the screen. It only chooses what is drawn, it grants nothing:
// every right is checked by the server.
export function screenFromHash(hash: string): Screen {
  const name = hash.replace(/^#/, "");
  if (/^form\/[a-z0-9]+$/.test(name)) return name as Screen;
  return [...authScreens, ...pages].find((s) => s === name) ?? "forms";
}

export function isAuth(screen: Screen): screen is AuthScreen {
  return (authScreens as readonly string[]).includes(screen);
}

type SessionState = { setup?: boolean; next?: "add_key" | "use_key"; account?: object };

// Which screen the server's answer allows. The part after "#" only chooses
// among those.
export function screenFor(state: SessionState, wanted: Screen): Screen {
  if (state.setup) return "setup";
  if (state.next === "add_key") return "addkey";
  if (state.next === "use_key") return wanted === "recover" ? "recover" : "key";
  if (!state.account) return "login";
  return isAuth(wanted) ? "forms" : wanted;
}
