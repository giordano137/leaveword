# ADR 0022: Owner, admins and roles per form

Status: accepted, 2026-12-06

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
| Account | **owner**, **admin**, **member** | An owner or admin sees and manages all forms. A member has only what is given to them. |
| Form | **editor**, **viewer** | Given to a member for one form. No role on a form means no access to it, and the form does not appear to exist. |

The first account, made at setup, is the **owner**. There is exactly one. The former admins are admins.

### Everyone manages the level below

| | Owner | Admin | Member |
|---|---|---|---|
| Create and delete forms, change their settings and design | yes | yes | no |
| Read submissions, mark, write notes, archive | all forms | all forms | by role on the form |
| Delete submissions | yes | yes | no |
| Invite, change, disable, delete, reset members | yes | yes | no |
| Invite, change, disable, delete, reset admins | yes | no | no |
| Hand over the ownership | yes | no | no |

- An account may act on another one only if its rank is higher: owner over admin over member. It may
  give only roles below its own. Nobody changes, disables or deletes their own account.
- **The owner stays.** Nobody changes, disables or deletes them. They leave by **handing over**: they
  name an active admin, who becomes the owner, with a sign-in from the last 10 minutes. The previous
  owner is then an admin. Nothing moves up by itself.
- There is always one active owner.
- A second factor is required for owners and admins (`REQUIRE_ADMIN_2FA`).
- A server command, `leaveword account make-owner EMAIL`, names a new owner for the case that the
  account is lost. It needs access to the server, which stands above every role anyway.
- A change of role or access ends the sessions of that account, as before.

### Prepared for later, not built

A third form role, **manager of a form**, manages the settings of one form and the editors and viewers
on it, like a workspace. It is left out of the first step because it needs rules of its own: whom it
may invite, and a list of people that shows only those on its forms. It can be added without breaking
anything, since it is one more value for the role on a form. The column allows it now (`manager` is
reserved), the API does not accept it. It is not called admin, so that the word keeps one meaning.

## Alternatives

| Alternative | Why not |
|---|---|
| Keep three roles, add an owner above admin | Keeps one role for all forms, so no reading one form and handling another |
| Several owners, equal among themselves | A second owner could remove the first, which is what the one owner is there to prevent |
| The next admin takes over automatically when the owner leaves | A silent rule that surprises people later. A hand-over is a decision somebody makes |
| Roles per form for owners and admins too | They are meant to see everything |
| Form managers in the same step | The most rules and the most possible gaps, and nobody needs them yet |

## Consequences

- The schema changes in steps 3, 5 and 8, which are not released: `accounts.role` is `owner`, `admin`
  or `member` with one owner at most (a partial unique index), `form_access` gets a role, and an
  invitation carries a role per form. The test instance has no account, so nothing is migrated. After
  the first release such a change is a new step.
- `forms.Allowed` takes the role on the form. The test that runs every route with every kind of caller
  gets the owner, an admin, an editor and a viewer on a form, and fails for a route without a rule.
- The role *admin* keeps its name and changes its meaning: it no longer reaches the owner or other
  admins. `REQUIRE_ADMIN_2FA` keeps its name, and now describes owners and admins.
- A single owner is a single point: when that account is lost, only the server command helps. The
  recovery of sign-in (codes, `reset-2fa`) works as for everybody.
- Replaces what ADR 0003 says about roles and the last admin, and the matching lines of
  [ADR 0018](../decisions/0018-managing-accounts.md) and [ADR 0020](0020-access-and-deletion.md).
