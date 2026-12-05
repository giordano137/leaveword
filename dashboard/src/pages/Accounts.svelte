<script lang="ts">
  import { codeOf, errorText } from "../lib/errors.ts";
  import type { Admin, FormInfo, Invitation, Person, Role } from "../lib/admin.ts";
  import { linkURL } from "../lib/linkURL.ts";
  import { settings, t } from "../lib/settings.svelte.ts";
  import type { Key } from "../lib/text.ts";

  let { api, signOut }: { api: Admin; signOut: () => void } = $props();

  const roles: [Role, Key, Key][] = [["admin", "roleAdmin", "mayAdmin"], ["editor", "roleEditor", "mayEditor"], ["viewer", "roleViewer", "mayViewer"]];
  const roleName = (role: Role) => t(roles.find((r) => r[0] === role)![1]);

  let people = $state.raw<Person[]>([]);
  let invitations = $state.raw<Invitation[]>([]);
  let forms = $state.raw<FormInfo[]>([]);
  let loaded = $state(false);
  let error = $state("");
  let again = $state(false);
  let busy = $state(false);
  let opened = $state("");
  let made = $state<{ url: string; name: string; expires: string } | null>(null);
  let copied = $state(false);

  // The open row and the invitation dialog edit copies.
  let role = $state<Role>("editor");
  let chosen = $state<string[]>([]);
  let inviteRole = $state<Role>("editor");
  let inviteForms = $state<string[]>([]);
  let inviteDialog = $state<HTMLDialogElement>();
  let deleting = $state.raw<Person | null>(null);
  let deleteDialog = $state<HTMLDialogElement>();

  const when = (iso: string) => new Intl.DateTimeFormat(settings.language, { dateStyle: "medium", timeStyle: "short" }).format(new Date(iso));

  async function load() {
    const [a, f] = await Promise.all([api.accounts(), api.forms()]);
    [people, invitations, forms, loaded] = [a.accounts, a.invitations, f, true];
  }

  async function run(action: () => Promise<unknown>): Promise<boolean> {
    busy = true;
    error = "";
    again = false;
    let ok = false;
    try {
      await action();
      await load();
      ok = true;
    } catch (e) {
      const code = codeOf(e);
      if (code === "sign_in_required") signOut();
      again = code === "sign_in_again";
      error = errorText(code);
    }
    busy = false;
    return ok;
  }
  void run(async () => {});

  function open(p: Person) {
    opened = opened === p.id ? "" : p.id;
    role = p.role;
    chosen = [...p.formIds];
  }

  async function invite(event: SubmitEvent) {
    event.preventDefault();
    const data = new FormData(event.currentTarget as HTMLFormElement);
    const name = String(data.get("name"));
    const ok = await run(async () => {
      const link = await api.invite({ name, email: String(data.get("email")), role: inviteRole, formIds: inviteRole === "admin" ? [] : inviteForms });
      made = { url: linkURL(location.href, link.token), name, expires: link.expires };
      copied = false;
    });
    if (ok) inviteDialog?.close();
  }

  const reset = (p: Person) =>
    run(async () => {
      const link = await api.resetLink(p.id);
      made = { url: linkURL(location.href, link.token), name: p.name, expires: link.expires };
      copied = false;
    });

  async function copy() {
    try {
      await navigator.clipboard.writeText(made!.url);
      copied = true;
    } catch {
      error = t("copyFailed");
    }
  }
</script>

<div class="top">
  <h1>{t("accounts")}</h1>
  <button class="primary" onclick={() => { inviteForms = []; inviteRole = "editor"; error = ""; inviteDialog?.showModal(); }}>+ {t("invite")}</button>
</div>

{#snippet problem()}
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  {#if again}<button type="button" class="plain" onclick={signOut}>{t("signInAgain")}</button>{/if}
{/snippet}

{#snippet access(current: Role, setRole: (r: Role) => void, ids: string[], setIds: (ids: string[]) => void)}
  <div class="segments" role="radiogroup" aria-label={t("role")}>
    {#each roles as [value, label] (value)}
      <label><input type="radio" {value} checked={current === value} onchange={() => setRole(value)} /><span>{t(label)}</span></label>
    {/each}
  </div>
  <p class="dim">{t(roles.find((r) => r[0] === current)![2])}</p>
  {#if current !== "admin"}
    <fieldset>
      <legend>{t("forms")}</legend>
      {#each forms as form (form.id)}
        <label class="check">
          <input type="checkbox" checked={ids.includes(form.id)} onchange={(e) => setIds(e.currentTarget.checked ? [...ids, form.id] : ids.filter((i) => i !== form.id))} />
          {form.name}
        </label>
      {:else}
        <p class="dim">{t("noForms")}</p>
      {/each}
    </fieldset>
  {/if}
{/snippet}

{#if made}
  <section class="made" role="status">
    <h2>{t("linkFor")} {made.name}</h2>
    <p class="dim">{t("linkText")} {when(made.expires)}.</p>
    <pre>{made.url}</pre>
    <div class="actions">
      <button class="plain" onclick={copy}>{copied ? "✓ " + t("linkCopied") : t("copy")}</button>
      <button class="plain" onclick={() => (made = null)}>{t("done")}</button>
    </div>
  </section>
{/if}

{@render problem()}
{#if !loaded && !error}<p class="dim" role="status">{t("loading")}</p>{/if}

{#each people as p (p.id)}
  <section class="person" class:off={p.disabled}>
    <button class="head" aria-expanded={opened === p.id} onclick={() => open(p)}>
      <span><strong>{p.name}</strong><small>{p.email}</small></span>
      <span class="tags">
        <span class="tag">{roleName(p.role)}</span>
        {#if p.self}<span class="tag">{t("you")}</span>{/if}
        {#if p.disabled}<span class="tag warn">{t("disabled")}</span>{/if}
        {#if !p.keys}<span class="tag">{t("noKeyTag")}</span>{/if}
      </span>
    </button>
    {#if opened === p.id}
      <div class="body">
        <p class="dim">{p.lastSeen ? `${t("lastUsed")} ${when(p.lastSeen)}` : t("notSignedIn")}</p>
        {@render access(role, (r) => (role = r), chosen, (ids) => (chosen = ids))}
        <div class="actions">
          <button class="primary" disabled={busy} onclick={() => run(() => api.setAccess(p.id, role, role === "admin" ? [] : chosen))}>{t("save")}</button>
          <span class="space"></span>
          {#if !p.self}
            <button class="plain" disabled={busy} onclick={() => run(() => api.signOutAccount(p.id))}>{t("signOutEverywhere")}</button>
            {#if p.disabled}
              <button class="plain" disabled={busy} onclick={() => run(() => api.enableAccount(p.id))}>{t("enable")}</button>
            {:else}
              <button class="plain" disabled={busy} onclick={() => reset(p)}>{t("resetPassword")}</button>
              <button class="plain" disabled={busy} onclick={() => run(() => api.disableAccount(p.id))}>{t("disable")}</button>
            {/if}
            <button class="plain danger" onclick={() => { deleting = p; deleteDialog?.showModal(); }}>{t("delete")}</button>
          {/if}
        </div>
      </div>
    {/if}
  </section>
{/each}

{#if invitations.length}
  <h2 class="sub">{t("openInvitations")}</h2>
  {#each invitations as i (i.id)}
    <section class="invitation">
      <span><strong>{i.name}</strong><small>{i.email} · {roleName(i.role)} · {t("validUntil")} {when(i.expires)}</small></span>
      <button class="plain" disabled={busy} onclick={() => run(() => api.withdraw(i.id))}>{t("withdraw")}</button>
    </section>
  {/each}
{/if}

<dialog bind:this={inviteDialog}>
  <h2>{t("invite")}</h2>
  <form onsubmit={invite}>
    <label>{t("name")}<input name="name" required maxlength="80" /></label>
    <label>{t("email")}<input name="email" type="email" required /></label>
    {@render access(inviteRole, (r) => (inviteRole = r), inviteForms, (ids) => (inviteForms = ids))}
    {@render problem()}
    <div class="actions">
      <span class="space"></span>
      <button type="button" class="plain" onclick={() => inviteDialog?.close()}>{t("cancel")}</button>
      <button class="primary" disabled={busy}>{t("createLink")}</button>
    </div>
  </form>
</dialog>

<dialog bind:this={deleteDialog}>
  <h2>{t("delete")}: {deleting?.name}</h2>
  <p class="dim">{t("deleteAccountText")}</p>
  <div class="actions">
    <span class="space"></span>
    <button class="plain" onclick={() => deleteDialog?.close()}>{t("cancel")}</button>
    <button class="primary" onclick={() => { deleteDialog?.close(); void run(() => api.deleteAccount(deleting!.id)); }}>{t("delete")}</button>
  </div>
</dialog>

<style>
  .top { display: flex; flex-wrap: wrap; align-items: end; justify-content: space-between; gap: 12px; margin-bottom: 14px; }
  section { margin-bottom: 10px; background: var(--sheet); border: 1px solid var(--line); border-radius: 16px; }
  .person.off .head { opacity: 0.6; }
  .head { display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: 10px; width: 100%; padding: 16px 20px; text-align: left; background: none; border: 0; border-radius: 16px; }
  .head span:first-child, .invitation span { display: grid; min-width: 0; overflow-wrap: anywhere; }
  small { color: var(--dim); font-size: 14px; }
  .tags { display: flex; flex-wrap: wrap; gap: 6px; }
  .tag { padding: 1px 10px; font-size: 13px; color: var(--dim); background: var(--wash); border-radius: 99px; }
  .tag.warn { color: var(--on-new); background: var(--new); }
  .body { padding: 0 20px 18px; }
  .invitation, .made { padding: 14px 20px; }
  .invitation { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 10px; }
  .made { border-color: var(--petrol); }
  .made h2 { margin: 0; font-size: 17px; }
  pre { padding: 12px; white-space: pre-wrap; overflow-wrap: anywhere; font-size: 13px; background: var(--paper); border-radius: 10px; }
  .sub { margin: 26px 0 10px; font-size: 17px; }
  .segments { display: inline-flex; flex-wrap: wrap; gap: 4px; padding: 4px; background: var(--paper); border: 1px solid var(--line); border-radius: 12px; }
  .segments label { position: relative; margin: 0; font-weight: 400; }
  .segments input { position: absolute; inset: 0; margin: 0; opacity: 0; cursor: pointer; }
  .segments span { display: block; padding: 6px 14px; color: var(--dim); border-radius: 9px; }
  .segments input:checked + span { color: var(--on-petrol); background: var(--petrol); font-weight: 700; }
  .segments input:focus-visible + span { outline: 3px solid var(--petrol); outline-offset: 2px; }
  p.dim { margin: 8px 0; font-size: 14px; }
  fieldset { margin: 0 0 12px; padding: 0; border: 0; }
  legend { margin-bottom: 6px; font-size: 14px; font-weight: 600; }
  fieldset .check { margin-bottom: 4px; }
  .actions { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; margin-top: 10px; }
  .space { flex: 1; }
  .danger { color: light-dark(oklch(0.5 0.18 28), oklch(0.78 0.13 28)); }
  .error { color: light-dark(oklch(0.5 0.18 28), oklch(0.78 0.13 28)); }
  dialog { width: min(480px, calc(100vw - 32px)); padding: 22px; color: var(--ink); background: var(--raised); border: 1px solid var(--line); border-radius: 18px; }
  dialog::backdrop { background: oklch(0 0 0 / 0.55); }
  dialog h2 { margin: 0 0 12px; font-size: 18px; }
</style>
