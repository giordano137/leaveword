# ADR 0022: Owners and roles per form

Status: proposed, 2026-12-06

## Context

[ADR 0003](0003-accounts-and-roles.md) gives each account one role, and an admin may do anything to
any other account, the first one included. One taken-over or careless admin account can lock out all
the others. A person also has the same role on every form they can reach, although a team may want to
read one form and handle another.

Nothing is released, so the model can still change without a migration for operators.

## Decision

### Two levels

| Level | Roles | Meaning |
|---|---|---|
| Account | **owner**, **member** | An owner sees and manages everything. A member has only what is given to them. |
| Form | **editor**, **viewer** | Given to a member for one form. No role on a form means no access to it, and the form does not appear to exist. |

The first account, made at setup, is the **primary owner**. There is exactly one primary owner. The
old role *admin* is gone: the former admins are owners.

### Everyone manages the level below

| | Primary owner | Owner | Member |
|---|---|---|---|
| Create and delete forms, change their settings and design | yes | yes | no |
| Read submissions, mark, write notes, archive | all forms | all forms | by role on the form |
| Delete submissions | yes | yes | no |
| Invite, change, disable, delete, reset members | yes | yes | no |
| Invite, change, disable, delete, reset owners | yes | no | no |
| Hand over the primary role | yes | no | no |

- An account may act on another one only if its rank is higher: primary owner over owner over
  member. It may give only roles below its own. Nobody changes, disables or deletes their own account.
- **The primary owner stays.** Nobody changes, disables or deletes them. They leave by **handing over**:
  they name another active owner, who becomes the primary owner, with a sign-in from the last 10
  minutes. After that they are an ordinary owner. Nothing moves up by itself, because a rule that acts
  silently surprises people later.
- There is always an active owner, and always one primary owner who is active.
- A second factor is required for owners, as it was for admins (`REQUIRE_ADMIN_2FA`).
- A server command, `leaveword account make-primary EMAIL`, names a new primary owner for the case that
  the account is lost. It needs access to the server, which stands above every role anyway.
- A change of role or access ends the sessions of that account, as before.

### Prepared for later, not built

A third form role, **admin of a form**, manages the settings of one form and the editors and viewers on
it, like a workspace. It is left out of the first step because it needs rules of its own: who it may
invite, and a list of people that shows only those on its forms. It can be added without breaking
anything, since it is one more value for the role on a form. The column allows it now (`admin` is
reserved), the API does not accept it.

## Alternatives

| Alternative | Why not |
|---|---|
| Keep three roles, add an owner above admin | Keeps one role for all forms and a global admin that is too much for a team of one form |
| Owners equal among themselves, the first no more than the others | A second owner could remove the first, which is what the primary role is there to prevent |
| The next owner takes over automatically when the primary leaves | A silent rule that surprises people later. A hand-over is a decision somebody makes |
| Roles per form for owners too | An owner is meant to see everything |
| Form admins in the same step | The most rules and the most possible gaps, and nobody needs them yet |

## Consequences

- The schema changes in steps 3, 5 and 8, which are not released: `accounts.role` is `owner` or
  `member`, one account may be primary (a partial unique index), `form_access` gets a role, and an
  invitation carries a role per form. The test instance has no account, so nothing is migrated.
  After the first release such a change is a new step.
- `forms.Allowed` takes the role on the form. The test that runs every route with every kind of caller
  gets the primary owner, an owner, an editor and a viewer on a form, and fails for a route without a
  rule.
- The word *admin* is replaced by *owner* in the code, the API, the dashboard and the documents.
  `REQUIRE_ADMIN_2FA` keeps its name, because form admins will need the second factor too.
- Replaces what ADR 0003 says about roles and the last admin, and the matching lines of
  [ADR 0018](../decisions/0018-managing-accounts.md) and [ADR 0020](0020-access-and-deletion.md).
