<script lang="ts">
  import { codeOf, errorText } from "../lib/errors.ts";
  import type { Admin, FormInfo, FormRole, Invitation, Person, Role } from "../lib/admin.ts";
  import { linkURL } from "../lib/linkURL.ts";
  import { accessOf, grantable, grants, mayManage } from "../lib/roles.ts";
  import { settings, t } from "../lib/settings.svelte.ts";
  import type { Key } from "../lib/text.ts";

  // me is the role of the signed-in account. Everyone manages the level below (ADR 0022): the
  // buttons only follow that, the server decides.
  let { api, me, invites, signOut }: { api: Admin; me: Role; invites: boolean; signOut: () => void } = $props();

  const roles: Record<Role, [Key, Key]> = { owner: ["roleOwner", "mayOwner"], admin: ["roleAdmin", "mayAdmin"], member: ["roleMember", "mayMember"] };
  const roleName = (role: Role) => t(roles[role][0]);
  const onForm: [FormRole | "", Key][] = [["", "noAccess"], ["viewer", "roleViewer"], ["editor", "roleEditor"]];
  const without = (given: Record<string, FormRole>, id: string, role: FormRole | "") => {
    const next = { ...given };
    if (role) next[id] = role;
    else delete next[id];
    return next;
  };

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
  let madeBox = $state<HTMLElement>();
  // Whose changes were saved just now, so that the button answers.
  let saved = $state("");
  let savedTimer: ReturnType<typeof setTimeout> | undefined;

  // The open row and the invitation dialog edit copies.
  let role = $state<Role>("member");
  let given = $state<Record<string, FormRole>>({});
  let inviteRole = $state<Role>("member");
  let inviteGiven = $state<Record<string, FormRole>>({});
  let inviteDialog = $state<HTMLDialogElement>();
  let deleting = $state.raw<Person | null>(null);
  let deleteDialog = $state<HTMLDialogElement>();
  let handing = $state.raw<Person | null>(null);
  let handDialog = $state<HTMLDialogElement>();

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

  async function save(p: Person) {
    clearTimeout(savedTimer);
    saved = "";
    if (await run(() => api.setAccess(p.id, role, role === "member" ? accessOf(given) : []))) {
      saved = p.id;
      savedTimer = setTimeout(() => (saved = ""), 4000);
    }
  }

  function open(p: Person) {
    saved = "";
    opened = opened === p.id ? "" : p.id;
    role = p.role;
    given = grants(p.access);
  }

  // The link is shown above the list, so the page goes there: it is the one thing to copy.
  function show(token: string, name: string, expires: string) {
    made = { url: linkURL(location.href, token), name, expires };
    copied = false;
    setTimeout(() => madeBox?.scrollIntoView({ block: "nearest" }), 0);
  }

  async function invite(event: SubmitEvent) {
    event.preventDefault();
    const data = new FormData(event.currentTarget as HTMLFormElement);
    const name = String(data.get("name"));
    const ok = await run(async () => {
      const link = await api.invite({ name, email: String(data.get("email")), role: inviteRole, access: inviteRole === "member" ? accessOf(inviteGiven) : [] });
      show(link.token, name, link.expires);
    });
    if (ok) inviteDialog?.close();
  }

  // The link of an invitation cannot be shown again, the server keeps no more than a hash of it.
  // So the same invitation is made anew: the earlier link stops working and the new one is shown.
  const remake = (i: Invitation) =>
    run(async () => {
      const link = await api.invite({ name: i.name, email: i.email, role: i.role, access: i.access });
      show(link.token, i.name, link.expires);
    });

  const reset = (p: Person) =>
    run(async () => {
      const link = await api.resetLink(p.id);
      show(link.token, p.name, link.expires);
    });

  // The role of the signed-in account changes, so the page starts again from what the server says.
  async function handOver() {
    handDialog?.close();
    if (await run(() => api.handOver(handing!.id))) location.reload();
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(made!.url);
      copied = true;
    } catch {
      error = t("copyFailed");
    }
  }
</script>

<div class="column">
<div class="top">
  <h1>{t(invites ? "invitations" : "accounts")}</h1>
  <button class="primary" onclick={() => { inviteGiven = {}; inviteRole = "member"; error = ""; inviteDialog?.showModal(); }}>+ {t("invite")}</button>
</div>

{#snippet problem()}
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  {#if again}<button type="button" class="plain" onclick={signOut}>{t("signInAgain")}</button>{/if}
{/snippet}

{#snippet access(prefix: string, current: Role, setRole: (r: Role) => void, now: Record<string, FormRole>, setGiven: (g: Record<string, FormRole>) => void)}
  <div class="segments" role="radiogroup" aria-label={t("role")}>
    {#each grantable(me) as value (value)}
      <label><input type="radio" name={prefix + "-role"} {value} checked={current === value} onchange={() => setRole(value)} /><span>{roleName(value)}</span></label>
    {/each}
  </div>
  <p class="dim">{t(roles[current][1])}</p>
  {#if current === "member"}
    <fieldset>
      <legend>{t("formAccess")}</legend>
      {#each forms as form (form.id)}
        <div class="grant">
          <span>{form.name}</span>
          <div class="segments small" role="radiogroup" aria-label={form.name}>
            {#each onForm as [value, label] (value)}
              <label><input type="radio" name={prefix + "-" + form.id} {value} checked={(now[form.id] ?? "") === value} onchange={() => setGiven(without(now, form.id, value))} /><span>{t(label)}</span></label>
            {/each}
          </div>
        </div>
      {:else}
        <p class="dim">{t("noForms")}</p>
      {/each}
    </fieldset>
  {/if}
{/snippet}

{#if made}
  <section class="made" role="status" bind:this={madeBox}>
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

{#each invites ? [] : people as p (p.id)}
  {@const mine = !p.self && mayManage(me, p.role)}
  <section class="person" class:off={p.disabled}>
    {#snippet head()}
      <span><strong>{p.name}</strong><small>{p.email}</small></span>
      <span class="tags">
        <span class="tag">{roleName(p.role)}</span>
        {#if p.self}<span class="tag">{t("you")}</span>{/if}
        {#if p.disabled}<span class="tag warn">{t("disabled")}</span>{/if}
        {#if !p.keys}<span class="tag">{t("noKeyTag")}</span>{/if}
      </span>
    {/snippet}
    <!-- What you may not change is shown and not opened. -->
    {#if mine}
      <button class="head" aria-expanded={opened === p.id} onclick={() => open(p)}>{@render head()}</button>
    {:else}
      <div class="head">{@render head()}</div>
    {/if}
    {#if mine && opened === p.id}
      <div class="body">
        <p class="dim">{p.lastSeen ? `${t("lastUsed")} ${when(p.lastSeen)}` : t("notSignedIn")}</p>
        {@render access("edit-" + p.id, role, (r) => { role = r; saved = ""; }, given, (g) => { given = g; saved = ""; })}
        <div class="actions">
          <button class="primary" disabled={busy} onclick={() => save(p)}>{t("save")}</button>
          <span class="ok" role="status">{#if saved === p.id}✓ {t("saved")}{/if}</span>
          <span class="space"></span>
          <button class="plain" disabled={busy} onclick={() => run(() => api.signOutAccount(p.id))}>{t("signOutEverywhere")}</button>
          {#if p.disabled}
            <button class="plain" disabled={busy} onclick={() => run(() => api.enableAccount(p.id))}>{t("enable")}</button>
          {:else}
            <button class="plain" disabled={busy} onclick={() => reset(p)}>{t("resetPassword")}</button>
            <button class="plain" disabled={busy} onclick={() => run(() => api.disableAccount(p.id))}>{t("disable")}</button>
            {#if me === "owner" && p.role === "admin"}
              <button class="plain" disabled={busy} onclick={() => { handing = p; handDialog?.showModal(); }}>{t("handOver")}</button>
            {/if}
          {/if}
          <button class="plain danger" onclick={() => { deleting = p; deleteDialog?.showModal(); }}>{t("delete")}</button>
        </div>
      </div>
    {/if}
  </section>
{/each}

{#if invites}
  {#if loaded && !invitations.length}<p class="dim">{t("noInvitations")}</p>{/if}
  {#each invitations as i (i.id)}
    <section class="invitation">
      <span><strong>{i.name}</strong><small>{i.email} · {roleName(i.role)} · {t("validUntil")} {when(i.expires)}</small></span>
      <div class="actions">
        {#if grantable(me).includes(i.role)}
          <button class="plain" disabled={busy} title={t("newLinkHint")} onclick={() => remake(i)}>{t("newLink")}</button>
        {/if}
        <button class="plain" disabled={busy} onclick={() => run(() => api.withdraw(i.id))}>{t("withdraw")}</button>
      </div>
    </section>
  {/each}
{/if}

<dialog bind:this={inviteDialog}>
  <h2>{t("invite")}</h2>
  <form onsubmit={invite}>
    <label>{t("theirName")}<input name="name" required maxlength="80" /></label>
    <label>{t("email")}<input name="email" type="email" required /></label>
    {@render access("invite", inviteRole, (r) => (inviteRole = r), inviteGiven, (g) => (inviteGiven = g))}
    {@render problem()}
    <div class="actions">
      <span class="space"></span>
      <button type="button" class="plain" onclick={() => inviteDialog?.close()}>{t("cancel")}</button>
      <button class="primary" disabled={busy}>{t("createLink")}</button>
    </div>
  </form>
</dialog>

<dialog bind:this={handDialog}>
  <h2>{t("handOver")}: {handing?.name}</h2>
  <p class="dim">{t("handOverText").replaceAll("{name}", handing?.name ?? "")}</p>
  <div class="actions">
    <span class="space"></span>
    <button class="plain" onclick={() => handDialog?.close()}>{t("cancel")}</button>
    <button class="primary" onclick={handOver}>{t("handOverDo")}</button>
  </div>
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
</div>

<style>
  .column { max-width: 680px; margin-inline: auto; }
  h1 { margin: 22px 0 0; font-size: 24px; }
  .top { display: flex; flex-wrap: wrap; align-items: end; justify-content: space-between; gap: 12px; margin-bottom: 14px; }
  section { margin-bottom: 10px; background: var(--sheet); border: 1px solid var(--line); border-radius: 12px; box-shadow: var(--near); }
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
  .segments { display: inline-flex; flex-wrap: wrap; gap: 4px; padding: 4px; background: var(--paper); border: 1px solid var(--line); border-radius: 12px; }
  .segments label { position: relative; margin: 0; font-weight: 400; }
  .segments input { position: absolute; inset: 0; margin: 0; opacity: 0; cursor: pointer; }
  .segments span { display: block; padding: 6px 14px; color: var(--dim); border-radius: 9px; }
  .segments.small span { padding: 3px 10px; font-size: 14px; }
  .grant { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 6px 12px; margin-bottom: 8px; }
  .grant > span { min-width: 0; overflow-wrap: anywhere; }
  .segments input:checked + span { color: var(--on-petrol); background: var(--petrol); font-weight: 700; }
  .segments input:focus-visible + span { outline: 3px solid var(--petrol); outline-offset: 2px; }
  p.dim { margin: 8px 0; font-size: 14px; }
  fieldset { margin: 0 0 12px; padding: 0; border: 0; }
  legend { margin-bottom: 6px; font-size: 14px; font-weight: 600; }
  .actions { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; margin-top: 10px; }
  .space { flex: 1; }
  .invitation .actions { margin-top: 0; }
  .ok { color: var(--petrol); font-weight: 600; }
  .danger { color: light-dark(oklch(0.5 0.18 28), oklch(0.78 0.13 28)); }
  .error { color: light-dark(oklch(0.5 0.18 28), oklch(0.78 0.13 28)); }
  dialog { width: min(480px, calc(100vw - 32px)); padding: 22px; color: var(--ink); background: var(--raised); border: 1px solid var(--line); border-radius: 18px; }
  dialog::backdrop { background: oklch(0 0 0 / 0.55); }
  dialog h2 { margin: 0 0 12px; font-size: 18px; }
</style>
