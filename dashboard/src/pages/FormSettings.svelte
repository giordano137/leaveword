<script lang="ts">
  import type { Admin, FormInfo } from "../lib/admin.ts";
  import { origin } from "../lib/check.ts";
  import { embedCode } from "../lib/embed.ts";
  import { codeOf, errorText } from "../lib/errors.ts";
  import { t } from "../lib/settings.svelte.ts";

  let { form, api, saved, gone, signOut }: {
    form: FormInfo;
    api: Admin;
    saved: (next: FormInfo) => void;
    gone: () => void;
    signOut: () => void;
  } = $props();

  // The fields start with what is stored and keep what is typed.
  // svelte-ignore state_referenced_locally
  let name = $state(form.name);
  // svelte-ignore state_referenced_locally
  let origins = $state.raw(form.origins);
  // svelte-ignore state_referenced_locally
  let page = $state(form.page);
  // svelte-ignore state_referenced_locally
  let slug = $state(form.slug);
  // svelte-ignore state_referenced_locally
  let imprintUrl = $state(form.imprintUrl);
  // svelte-ignore state_referenced_locally
  let privacyUrl = $state(form.privacyUrl);
  let adding = $state("");
  // svelte-ignore state_referenced_locally
  let retention = $state(form.retentionMonths);
  let status = $state("");
  // Said at the button it belongs to, not at the end of the page.
  let copied = $state("");
  let forget: ReturnType<typeof setTimeout>;
  let error = $state("");
  let again = $state(false);
  let affected = $state(0);
  let typed = $state("");
  let busy = $state(false);
  const tabs = [["general", "general"], ["embed", "embed"], ["page", "formPage"], ["keep", "retentionTab"]] as const;
  // A form with nothing to read yet starts with the code to embed.
  // svelte-ignore state_referenced_locally
  let tab = $state<(typeof tabs)[number][0]>(!form.latest && !form.open ? "embed" : "general");
  let dialog: HTMLDialogElement;

  const code = $derived(embedCode(location.href, form.id));
  const months = $derived([...new Set([0, 6, 12, form.retentionMonths])].sort((a, b) => a - b));
  const removed = $derived(form.origins.filter((o) => !origins.includes(o)));
  const changed = $derived(name !== form.name || page !== form.page || slug !== form.slug || imprintUrl !== form.imprintUrl || privacyUrl !== form.privacyUrl || retention !== form.retentionMonths || adding.trim() !== "" || origins.join() !== form.origins.join());

  /** Takes over what is typed in the line for a new website. */
  function add(): boolean {
    error = "";
    if (!adding.trim()) return true;
    const found = origin(adding);
    if (!found) {
      error = `${t("badOrigin")} ${adding.trim()}`;
      return false;
    }
    if (!origins.includes(found)) origins = [...origins, found];
    adding = "";
    return true;
  }

  function enter(event: KeyboardEvent) {
    if (event.key !== "Enter") return;
    event.preventDefault();
    add();
  }

  async function copyCode() {
    try {
      await navigator.clipboard.writeText(code);
      copied = t("codeCopied");
    } catch {
      copied = t("copyFailed");
    }
    clearTimeout(forget);
    forget = setTimeout(() => (copied = ""), 4000);
  }

  let linked = $state(false);
  async function copyLink() {
    try {
      await navigator.clipboard.writeText(form.pageUrl!);
      linked = true;
      setTimeout(() => (linked = false), 4000);
    } catch {
      error = t("copyFailed");
    }
  }

  function fail(e: unknown) {
    const kind = codeOf(e);
    if (kind === "sign_in_required") return signOut();
    again = kind === "sign_in_again";
    error = errorText(kind);
  }

  // How many submissions the chosen retention would delete.
  async function preview() {
    affected = 0;
    const wanted = retention;
    if (!wanted || (form.retentionMonths && wanted >= form.retentionMonths)) return;
    try {
      const count = await api.expiring(form.id, wanted);
      if (wanted === retention) affected = count;
    } catch (e) {
      fail(e);
    }
  }

  async function save(event: SubmitEvent) {
    event.preventDefault();
    status = error = "";
    again = false;
    if (!add()) return;
    if (!origins.length) {
      error = t("needOrigin");
      return;
    }
    busy = true;
    try {
      const next = await api.updateForm(form.id, { name, origins, page, slug, imprintUrl, privacyUrl, retentionMonths: retention, version: form.version });
      origins = next.origins;
      name = next.name;
      page = next.page;
      [slug, imprintUrl, privacyUrl] = [next.slug, next.imprintUrl, next.privacyUrl];
      affected = 0;
      // The answer carries no counts, they stay as the list gave them.
      saved({ ...form, ...next, open: form.open, unread: form.unread });
      status = t("saved");
    } catch (e) {
      fail(e);
    }
    busy = false;
  }

  async function erase(event: SubmitEvent) {
    event.preventDefault();
    if (typed !== form.name) return;
    dialog.close();
    error = "";
    again = false;
    try {
      await api.deleteForm(form.id);
      gone();
    } catch (e) {
      fail(e);
    }
  }
</script>

<div class="column">
  <nav aria-label={t("formSettings")}>
    {#each tabs as [value, label] (value)}
      <button type="button" aria-current={tab === value ? "page" : undefined} onclick={() => (tab = value)}>{t(label)}</button>
    {/each}
  </nav>

  <section aria-labelledby="embed-title" hidden={tab !== "embed"}>
    <header>
      <h2 id="embed-title">{t("embed")}</h2>
      <p>{t("embedHelp")}</p>
    </header>
    <div class="code">
      <pre>{code}</pre>
      <button type="button" onclick={copyCode}>{copied ? "✓ " + copied : t("copyCode")}</button>
      <span class="sr" role="status">{copied}</span>
    </div>
  </section>

  <form onsubmit={save} novalidate>
    <section aria-labelledby="general-title" hidden={tab !== "general"}>
      <header><h2 id="general-title">{t("general")}</h2></header>
      <label class="field">{t("formName")}<input bind:value={name} maxlength="80" required /></label>

      <fieldset>
        <legend>{t("allowedWebsites")}</legend>
        <p>{t("websitesHelp")}</p>
        <ul>
          {#each origins as site (site)}
            <li>
              <span>{site}</span>
              <button type="button" onclick={() => (origins = origins.filter((o) => o !== site))} aria-label={`${t("remove")}: ${site}`}>×</button>
            </li>
          {/each}
        </ul>
        <div class="add">
          <input bind:value={adding} type="url" placeholder="https://doku.example.org" aria-label={t("addWebsite")} onkeydown={enter} spellcheck="false" />
          <button type="button" onclick={add} disabled={!adding.trim()}>{t("add")}</button>
        </div>
        {#if removed.length}<p class="warning">{t("originRemoved")} {removed.join(", ")}</p>{/if}
      </fieldset>
    </section>

    <section aria-labelledby="page-title" hidden={tab !== "page"}>
      <header>
        <h2 id="page-title">{t("formPage")}</h2>
        <p>{t("formPageHelp")}</p>
      </header>
      <label class="toggle">{t("formPageOn")}<input type="checkbox" role="switch" bind:checked={page} /></label>
      {#if page}
        <label class="field spaced">{t("pageAddress")}
          <span class="address"><span>/f/</span><input bind:value={slug} maxlength="40" placeholder={form.id} autocapitalize="off" spellcheck="false" /></span>
        </label>
        <p class="dim">{t("pageAddressHelp")}</p>
        {#if form.slug && slug !== form.slug}<p class="warning">{t("slugChanged")}</p>{/if}
        <label class="field">{t("imprintLink")}<input type="url" bind:value={imprintUrl} maxlength="500" placeholder="https://example.org/impressum" /></label>
        <label class="field">{t("privacyLink")}<input type="url" bind:value={privacyUrl} maxlength="500" placeholder="https://example.org/datenschutz" /></label>
        <p class="dim">{t("legalHelp")}</p>
      {/if}
      {#if form.page && form.pageUrl && page}
        <div class="code">
          <pre>{form.pageUrl}</pre>
          <button type="button" onclick={copyLink}>{linked ? "✓ " + t("linkCopied") : t("copy")}</button>
        </div>
        <p><a href={form.pageUrl} target="_blank" rel="noopener">{t("openPage")}</a></p>
      {/if}
    </section>

    <section aria-labelledby="retention-title" hidden={tab !== "keep"}>
      <header>
        <h2 id="retention-title">{t("retention")}</h2>
        <p>{retention ? t("retentionOn").replace("{n}", String(retention)) : t("retentionOff")}</p>
      </header>
      <div class="segments" role="radiogroup" aria-labelledby="retention-title">
        {#each months as value (value)}
          <label>
            <input type="radio" name="retention" {value} bind:group={retention} onchange={preview} />
            <span>{value === 0 ? t("never") : t("monthsShort").replace("{n}", String(value))}</span>
          </label>
        {/each}
      </div>
      {#if affected}<p class="warning" role="status">{t("wouldDelete").replace("{n}", String(affected))}</p>{/if}
    </section>

    <!-- Stays in view while there is something to save. -->
    <div class="savebar" class:pending={changed} hidden={!changed && !error && !status}>
      {#if error}<p class="error" role="alert">{error}</p>{:else}<p role="status">{changed ? t("unsaved") : status}</p>{/if}
      {#if again}<button type="button" class="plain" onclick={signOut}>{t("signInAgain")}</button>{/if}
      <button class="primary" disabled={busy || !changed}>{t("save")}</button>
    </div>
  </form>

  <section class="danger" aria-labelledby="delete-title" hidden={tab !== "keep"}>
    <header>
      <h2 id="delete-title">{t("deleteForm")}</h2>
      <p>{t("deleteHint")}</p>
    </header>
    <button type="button" onclick={() => { typed = ""; dialog.showModal(); }}>{t("deleteForm")}</button>
  </section>

  <dialog bind:this={dialog}>
    <h2>{t("deleteForm")}: {form.name}</h2>
    <p class="dim">{t("deleteFormText")}</p>
    <form onsubmit={erase}>
      <input bind:value={typed} aria-label={form.name} autocomplete="off" />
      <div class="actions">
        <button type="button" class="plain" onclick={() => dialog.close()}>{t("cancel")}</button>
        <button class="primary" disabled={typed !== form.name}>{t("delete")}</button>
      </div>
    </form>
  </dialog>
</div>

<style>
  .column { display: grid; gap: 14px; max-width: 680px; margin-inline: auto; }
  nav { display: flex; gap: 2px; border-bottom: 1px solid var(--line); overflow-x: auto; }
  nav button { margin-bottom: -1px; padding: 9px 13px; white-space: nowrap; color: var(--dim); border: 0; border-bottom: 3px solid transparent; background: none; }
  nav button[aria-current] { color: var(--ink); border-bottom-color: var(--petrol); font-weight: 700; }
  nav button:focus-visible { outline-offset: -3px; }
  .toggle { display: flex; align-items: center; justify-content: space-between; gap: 16px; margin: 0; font-weight: 400; cursor: pointer; }
  .toggle input { appearance: none; position: relative; flex: none; width: 40px; height: 24px; margin: 0; border: 1px solid var(--dim); border-radius: 99px; background: var(--paper); cursor: pointer; transition: background 0.15s; }
  .toggle input::after { content: ""; position: absolute; top: 3px; left: 3px; width: 16px; height: 16px; border-radius: 50%; background: var(--dim); transition: translate 0.15s; }
  .toggle input:checked { background: var(--petrol); border-color: var(--petrol); }
  .toggle input:checked::after { background: var(--on-petrol); translate: 16px 0; }
  form { display: grid; gap: 18px; }
  section { padding: 20px 22px; background: var(--sheet); border: 1px solid var(--line); border-radius: 12px; box-shadow: var(--near); }
  header { margin-bottom: 16px; }
  h2 { margin: 0; font-size: 18px; letter-spacing: -0.01em; }
  header p, fieldset > p { margin: 2px 0 0; color: var(--dim); font-size: 14px; }

  .code { position: relative; padding: 16px 16px 60px; background: var(--paper); border: 1px solid var(--line); border-radius: 12px; }
  pre { margin: 0; white-space: pre-wrap; overflow-wrap: anywhere; font: 13px/1.7 ui-monospace, SFMono-Regular, Menlo, monospace; }
  .code button { position: absolute; right: 10px; bottom: 10px; min-height: 36px; padding: 4px 14px; font-size: 14px; font-weight: 700; background: var(--raised); border: 1px solid var(--line); border-radius: 9px; }
  .code button:hover { border-color: var(--petrol); }
  .sr { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }

  .field { margin: 0 0 20px; font-size: 14px; }
  fieldset { margin: 0; padding: 0; border: 0; min-width: 0; }
  legend { padding: 0; font-size: 14px; font-weight: 600; }
  ul { margin: 10px 0 8px; padding: 0; list-style: none; }
  li { display: flex; align-items: center; justify-content: space-between; gap: 10px; min-height: 44px; padding: 4px 6px 4px 14px; background: var(--wash); border-radius: 10px; overflow-wrap: anywhere; }
  li + li { margin-top: 6px; }
  li button { flex: none; width: 34px; height: 34px; font-size: 20px; line-height: 1; color: var(--dim); background: none; border: 0; border-radius: 8px; }
  li button:hover { color: var(--ink); background: var(--raised); }
  .add { display: flex; gap: 8px; }
  .add input { flex: 1; min-width: 0; }
  .add button { padding: 4px 16px; background: none; border: 1px solid var(--line); border-radius: 10px; }

  a { color: var(--petrol); }
  .spaced { margin-top: 16px; }
  .address { display: flex; align-items: center; gap: 8px; margin-top: 5px; font-weight: 400; color: var(--dim); }
  .address input { flex: 1; min-width: 0; }
  p.dim { margin: -10px 0 16px; font-size: 14px; }
  .segments { display: inline-flex; flex-wrap: wrap; gap: 4px; padding: 4px; background: var(--paper); border: 1px solid var(--line); border-radius: 12px; }
  .segments label { position: relative; margin: 0; font-weight: 400; }
  .segments input { position: absolute; inset: 0; margin: 0; opacity: 0; cursor: pointer; }
  .segments span { display: block; min-width: 96px; padding: 7px 16px; text-align: center; color: var(--dim); border-radius: 9px; transition: background 0.15s, color 0.15s; }
  .segments input:checked + span { color: var(--on-petrol); background: var(--petrol); font-weight: 700; }
  .segments input:focus-visible + span { outline: 3px solid var(--petrol); outline-offset: 2px; }

  .savebar { display: flex; flex-wrap: wrap; align-items: center; justify-content: flex-end; gap: 10px; padding: 8px 8px 8px 16px; border: 1px solid transparent; border-radius: 14px; }
  .savebar p { flex: 1; margin: 0; color: var(--dim); font-size: 14px; }
  .savebar.pending { position: sticky; bottom: 12px; background: var(--raised); border-color: var(--line); box-shadow: 0 16px 40px -18px oklch(0 0 0 / 0.55); }
  .savebar .error { color: light-dark(oklch(0.5 0.18 28), oklch(0.78 0.13 28)); }
  .warning { margin: 14px 0 0; padding: 10px 14px; border: 1px solid var(--new); border-radius: 10px; font-size: 14px; color: var(--ink); }

  .danger { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 14px; border-color: color-mix(in oklab, oklch(0.65 0.19 28) 45%, var(--line)); }
  .danger header { margin: 0; }
  .danger button { min-height: 40px; padding: 6px 16px; font-weight: 700; color: light-dark(oklch(0.5 0.18 28), oklch(0.78 0.13 28)); background: none; border: 1px solid currentColor; border-radius: 10px; }
  .danger button:hover { background: color-mix(in oklab, currentColor 12%, transparent); }

  dialog { width: min(440px, calc(100vw - 32px)); padding: 22px; color: var(--ink); background: var(--raised); border: 1px solid var(--line); border-radius: 18px; }
  dialog::backdrop { background: oklch(0 0 0 / 0.55); }
  .actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 14px; }
</style>
