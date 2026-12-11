<script lang="ts">
  import type { Admin, FormInfo } from "../lib/admin.ts";
  import { origin } from "../lib/check.ts";
  import { codeOf, errorText } from "../lib/errors.ts";
  import { settings, t } from "../lib/settings.svelte.ts";

  let { api, staff, open, creating = $bindable(false) }: {
    api: Admin; staff: boolean; open: (id: string, part?: "settings") => void; creating?: boolean;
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

<div class="top">
  <h1>{t("forms")}</h1>
  {#if staff}
    <button class="primary" onclick={() => { problem = ""; dialog?.showModal(); }}>+ {t("newForm")}</button>
  {/if}
</div>

{#if error}
  <p role="alert">{error}</p>
{:else if !list}
  <p class="dim" role="status">{t("loading")}</p>
{:else}
  {#each list as form (form.id)}
    <!-- A form with nothing to read yet starts with the code to embed. -->
    <button class="slip form" onclick={() => open(form.id, !form.open && !form.latest && form.access === "manage" ? "settings" : undefined)}>
      <span class="main">
        <strong>{form.name}</strong>
        <span class="dim">{form.origins.join(", ")}</span>
        <span>{form.open} {t("openCount")} {#if form.unread}<span class="badge">{form.unread} {t("newCount")}</span>{/if}</span>
      </span>
      {#if form.latest && form.latestAt}
        <span class="latest">
          <span class="dim">{day.format(new Date(form.latestAt))}</span>
          <span class="text">{form.latest}</span>
        </span>
      {/if}
    </button>
  {:else}
    <p class="dim">{staff ? t("noForms") : t("noFormsForYou")}</p>
  {/each}
{/if}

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
  .form { display: flex; gap: 24px; align-items: center; width: 100%; margin-top: 14px; padding: 22px 26px; border: 0; text-align: left; transition: translate 0.2s, background 0.2s; }
  .form:hover { translate: 0 -2px; background: var(--wash); }
  .form:focus-visible { outline-offset: -4px; }
  .main, .latest { display: grid; flex: 1; min-width: 0; }
  strong { font-size: 21px; letter-spacing: -0.02em; }
  .latest { font-size: 14px; }
  .text { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  @media (max-width: 620px) { .latest { display: none; } }
</style>
