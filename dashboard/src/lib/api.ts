// The only way components reach data. Today it returns made-up values, later it
// calls /api/admin/v1/ and the components stay as they are.
export type Role = "admin" | "editor" | "viewer";
export type Account = { name: string; email: string; role: Role; pendingRequests: number };

// Shown once after a key was added. Made up here, the server creates real ones.
export async function newRecoveryCodes(): Promise<string[]> {
  return ["DEMO-0001", "DEMO-0002", "DEMO-0003", "DEMO-0004", "DEMO-0005", "DEMO-0006", "DEMO-0007", "DEMO-0008"];
}

export async function currentAccount(): Promise<Account> {
  return { name: "Demo Person", email: "demo@example.org", role: "admin", pendingRequests: 1 };
}
