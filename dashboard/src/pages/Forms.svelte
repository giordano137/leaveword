<script lang="ts">
  import type { Admin, FormInfo } from "../lib/admin.ts";
  import Icon from "../components/Icon.svelte";
  import { origin } from "../lib/check.ts";
  import { embedCode } from "../lib/embed.ts";
  import { codeOf, errorText } from "../lib/errors.ts";
  import { settings, t } from "../lib/settings.svelte.ts";

  let { api, staff, open, creating = $bindable(false) }: {
    api: Admin; staff: boolean; open: (id: string, part?: "design" | "settings") => void; creating?: boolean;
  } = $props();

  let list = $state.raw<FormInfo[] | null>(null);
  let error = $state("");
  let problem = $state("");
  let busy = $state(false);
  let dialog = $state<HTMLDialogElement>();
  const day = $derived(new Intl.DateTimeFormat(settings.language, { day: "numeric", month: "long" }));

  async function load() {
    try {
      list = await api.forms();
    } catch (e) {
      error = errorText(codeOf(e));
    }
  }
  void load();

  // Said at the button of the form it belongs to.
  let copied = $state("");
  let forget: ReturnType<typeof setTimeout>;
  async function copyCode(id: string) {
    try {
      await navigator.clipboard.writeText(embedCode(location.href, id));
      copied = id;
      clearTimeout(forget);
      forget = setTimeout(() => (copied = ""), 4000);
    } catch {
      error = t("copyFailed");
    }
  }

  // Asked for from the sidebar.
  $effect(() => {
    if (!creating || !dialog) return;
    creating = false;
    if (staff) {
      problem = "";
      dialog.showModal();
    }
  });

  async function create(event: SubmitEvent) {
    event.preventDefault();
    const data = new FormData(event.currentTarget as HTMLFormElement);
    const website = origin(String(data.get("website")));
    if (!website) {
      problem = errorText("invalid_origin");
      return;
    }
    busy = true;
    problem = "";
    try {
      const made = await api.createForm(String(data.get("name")), [website]);
      dialog?.close();
      // Its page shows the code to embed first.
      open(made.id, "settings");
    } catch (e) {
      problem = errorText(codeOf(e));
    }
    busy = false;
  }
</script>

<div class="column">
<div class="top">
  <h1>{t("forms")}</h1>
  {#if staff}
    <button class="primary" onclick={() => { problem = ""; dialog?.showModal(); }}>+ {t("newForm")}</button>
  {/if}
</div>

{#if error}<p role="alert">{error}</p>{/if}
{#if !list}
  {#if !error}<p class="dim" role="status">{t("loading")}</p>{/if}
{:else}
  {#each list as form (form.id)}
    <article>
      <!-- A form with nothing to read yet starts with the code to embed. -->
      <button class="form" onclick={() => open(form.id, !form.open && !form.latest && form.access === "manage" ? "settings" : undefined)}>
        <span class="tile" aria-hidden="true">{form.name.slice(0, 1).toUpperCase()}</span>
        <span class="main">
          <strong>{form.name}</strong>
          <span class="dim">{form.origins.join(", ")}</span>
        </span>
        <span class="dim count">{form.open} {t("openCount")}</span>
        {#if form.unread}<span class="badge">{form.unread} {t("newCount")}</span>{/if}
        {#if form.latest && form.latestAt}
          <span class="latest">
            <span class="dim">{day.format(new Date(form.latestAt))}</span>
            <span class="text">{form.latest}</span>
          </span>
        {/if}
      </button>
      <div class="quick">
        <button onclick={() => open(form.id)}><Icon name="open" size={15} />{t("inbox")}</button>
        {#if form.access === "manage"}
          <button onclick={() => open(form.id, "design")}><Icon name="design" size={15} />{t("design")}</button>
          <button onclick={() => open(form.id, "settings")}><Icon name="settings" size={15} />{t("settingsTab")}</button>
          <button onclick={() => copyCode(form.id)}><Icon name="code" size={15} />{copied === form.id ? "✓ " + t("codeCopied") : t("copyCode")}</button>
        {/if}
      </div>
    </article>
  {:else}
    <p class="dim">{staff ? t("noForms") : t("noFormsForYou")}</p>
  {/each}
{/if}
</div>

<dialog bind:this={dialog}>
  <h2>{t("newForm")}</h2>
  <form onsubmit={create} novalidate>
    <label>{t("formName")}<input name="name" required maxlength="80" /></label>
    <label>{t("website")}<input name="website" type="url" required placeholder="https://doku.example.org" /></label>
    <p class="dim">{t("websitesHelp")}</p>
    {#if problem}<p role="alert">{problem}</p>{/if}
    <div class="actions">
      <button type="button" class="plain" onclick={() => dialog?.close()}>{t("cancel")}</button>
      <button class="primary" disabled={busy}>{t("create")}</button>
    </div>
  </form>
</dialog>

<style>
  .top { display: flex; flex-wrap: wrap; align-items: end; justify-content: space-between; gap: 12px; }
  dialog { width: min(440px, calc(100vw - 32px)); padding: 22px; color: var(--ink); background: var(--raised); border: 1px solid var(--line); border-radius: 18px; }
  dialog::backdrop { background: oklch(0 0 0 / 0.55); }
  dialog h2 { margin: 0 0 14px; font-size: 18px; }
  .actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 14px; }
  .column { max-width: 680px; margin-inline: auto; }
  h1 { margin: 22px 0 0; font-size: 24px; }
  article { margin-top: 12px; overflow: hidden; background: var(--sheet); border: 1px solid var(--line); border-radius: 12px; box-shadow: var(--near); }
  .form { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 14px; width: 100%; padding: 16px 20px; text-align: left; border: 0; background: none; }
  .form:hover { background: var(--wash); }
  .form:focus-visible, .quick button:focus-visible { outline-offset: -3px; }
  .tile { flex: none; display: grid; place-items: center; width: 38px; height: 38px; border-radius: 10px; background: var(--petrol); color: var(--on-petrol); font-weight: 700; }
  .main { display: grid; flex: 1; min-width: 0; overflow-wrap: anywhere; }
  strong { font-size: 17px; letter-spacing: -0.01em; }
  .count { white-space: nowrap; }
  .latest { display: flex; gap: 10px; width: 100%; min-width: 0; padding-left: 52px; font-size: 14px; }
  .latest .dim { white-space: nowrap; }
  .text { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .quick { display: flex; flex-wrap: wrap; gap: 2px; padding: 6px 10px; border-top: 1px solid var(--line); }
  .quick button { display: inline-flex; align-items: center; gap: 7px; min-height: 34px; padding: 3px 10px; font-size: 14px; color: var(--dim); border: 0; border-radius: 8px; background: none; }
  .quick button:hover { background: var(--wash); color: var(--ink); }
  @media (max-width: 620px) { .latest { display: none; } }
</style>
