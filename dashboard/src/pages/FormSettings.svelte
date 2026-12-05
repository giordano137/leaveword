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
  let websites = $state(form.origins.join("\n"));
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
  let dialog: HTMLDialogElement;

  const code = $derived(embedCode(location.href, form.id));
  const months = $derived([...new Set([0, 6, 12, form.retentionMonths])].sort((a, b) => a - b));
  const removed = $derived(form.origins.filter((o) => !websites.split("\n").some((line) => origin(line) === o)));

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
    const lines = websites.split("\n").map((l) => l.trim()).filter(Boolean);
    const bad = lines.find((l) => origin(l) === null);
    if (bad) error = `${t("badOrigin")} ${bad}`;
    else if (!lines.length) error = t("needOrigin");
    if (error) return;
    busy = true;
    try {
      const next = await api.updateForm(form.id, { name, origins: lines.map((l) => origin(l)!), retentionMonths: retention, version: form.version });
      websites = next.origins.join("\n");
      affected = 0;
      saved({ ...form, ...next, open: form.open });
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
  <h2>{t("embed")}</h2>
  <p class="dim">{t("embedHelp")}</p>
  <pre>{code}</pre>
  <div class="copy">
    <button class="plain" onclick={copyCode}>{t("copyCode")}</button>
    <span role="status">{#if copied}✓ {copied}{/if}</span>
  </div>

  <form onsubmit={save} novalidate>
    <label>{t("formName")}<input bind:value={name} maxlength="80" required /></label>
    <label>{t("websites")}<textarea bind:value={websites} spellcheck="false" aria-describedby="websites-help"></textarea></label>
    <p class="dim" id="websites-help">{t("websitesHelp")}</p>
    {#if removed.length}<p class="warning">{t("originRemoved")} {removed.join(", ")}</p>{/if}
    <label>{t("retention")}
      <select bind:value={retention} onchange={preview}>
        {#each months as value (value)}
          <option {value}>{value === 0 ? t("never") : t("afterMonths").replace("{n}", String(value))}</option>
        {/each}
      </select>
    </label>
    {#if affected}<p class="warning" role="status">{t("wouldDelete").replace("{n}", String(affected))}</p>{/if}
    {#if error}<p class="error" role="alert">{error}</p>{/if}
    {#if again}<button type="button" class="plain" onclick={signOut}>{t("signInAgain")}</button>{/if}
    <button class="primary" disabled={busy}>{t("save")}</button>
  </form>
  <p class="dim" role="status">{status}</p>

  <h2>{t("deleteForm")}</h2>
  <button class="plain" onclick={() => { typed = ""; dialog.showModal(); }}>{t("deleteForm")}</button>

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
  .column { max-width: 560px; }
  h2 { margin: 32px 0 10px; font-size: 17px; }
  h2:first-child { margin-top: 0; }
  pre { margin: 0 0 10px; padding: 14px; white-space: pre-wrap; overflow-wrap: anywhere; font-size: 13px; background: var(--wash); border-radius: 10px; }
  form { margin-top: 28px; }
  .copy { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
  .copy span { font-size: 15px; font-weight: 700; color: var(--petrol); }
  .warning { padding: 10px 12px; border: 1px solid var(--new); border-radius: 10px; font-size: 15px; }
  .error { color: light-dark(oklch(0.5 0.18 28), oklch(0.78 0.13 28)); }
  dialog { width: min(440px, calc(100vw - 32px)); padding: 22px; color: var(--ink); background: var(--raised); border: 1px solid var(--line); border-radius: 18px; }
  dialog::backdrop { background: oklch(0 0 0 / 0.55); }
  dialog form { margin-top: 0; }
  .actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 14px; }
</style>
