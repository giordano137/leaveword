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
