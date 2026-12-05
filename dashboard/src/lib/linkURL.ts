// The address to pass on. The token is behind "#" and never sent to a server by itself.
export function linkURL(dashboard: string, token: string): string {
  return new URL("#invite/" + token, dashboard.split("#")[0]).href;
}
