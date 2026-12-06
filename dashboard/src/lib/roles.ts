// Who may do what with accounts (ADR 0022). The server decides every time, this only keeps the
// dashboard from offering what would be refused.
import type { FormAccess, FormRole, Role } from "./admin.ts";

const rank: Record<Role, number> = { owner: 3, admin: 2, member: 1 };

/** Owners and admins see and manage every form. */
export const isStaff = (role: Role | undefined): boolean => role === "owner" || role === "admin";

/** Everyone manages the level below. */
export const mayManage = (actor: Role, target: Role): boolean => rank[actor] > rank[target];

/** The roles an invitation or a change may give: below the own, and nobody becomes owner this way. */
export const grantable = (actor: Role): Role[] => (["admin", "member"] as const).filter((role) => rank[actor] > rank[role]);

/** The roles on forms as a lookup, and back. A form without an entry is not given. */
export const grants = (access: FormAccess[]): Record<string, FormRole> => Object.fromEntries(access.map((a) => [a.formId, a.role]));
export const accessOf = (given: Record<string, FormRole>): FormAccess[] =>
  Object.entries(given).map(([formId, role]) => ({ formId, role }));
