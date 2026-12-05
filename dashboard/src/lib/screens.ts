export const authScreens = ["login", "key", "recover", "setup", "invite", "addkey", "codes", "pending"] as const;
export type AuthScreen = (typeof authScreens)[number];
export const pages = ["forms", "account", "accounts"] as const;
export type Page = (typeof pages)[number];
export type Screen = AuthScreen | Page;

// The part after "#" names the screen. It only chooses what is drawn, it grants nothing:
// every right is checked by the server.
export function screenFromHash(hash: string): Screen {
  const name = hash.replace(/^#/, "");
  return [...authScreens, ...pages].find((s) => s === name) ?? "forms";
}

export function isAuth(screen: Screen): screen is AuthScreen {
  return (authScreens as readonly string[]).includes(screen);
}
