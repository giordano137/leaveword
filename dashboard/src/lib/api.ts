// The only way components reach data. Today it returns made-up values, later it
// calls /api/admin/v1/ and the components stay as they are.
export type Role = "admin" | "editor" | "viewer";
export type Account = { name: string; email: string; role: Role; pendingRequests: number };

export async function currentAccount(): Promise<Account> {
  return { name: "Demo Person", email: "demo@example.org", role: "admin", pendingRequests: 1 };
}
