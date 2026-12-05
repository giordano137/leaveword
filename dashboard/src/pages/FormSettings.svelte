<script lang="ts">
  import { deleteForm, getFormSettings, saveFormSettings, type Form, type FormSettings } from "../lib/api.ts";
  import { origin } from "../lib/check.ts";
  import { t } from "../lib/settings.svelte.ts";

  let { form, gone }: { form: Form; gone: () => void } = $props();

  let websites = $state("");
  let retention = $state<FormSettings["retentionMonths"]>(0);
  let status = $state("");
  let error = $state("");
  let typed = $state("");
  let dialog: HTMLDialogElement;

  const code = $derived(
    `<script type="module" src="https://feedback.example.org/v1/widget.js"><\/script>\n<quiet-form form="${form.id}"></quiet-form>`,
  );

  async function load() {
    const stored = await getFormSettings(form.id);
    websites = stored.origins.join("\n");
    retention = stored.retentionMonths;
  }
  load();

  async function copyCode() {
    try {
      await navigator.clipboard.writeText(code);
      status = t("codeCopied");
    } catch {
      status = t("copyFailed");
    }
  }

  async function save(event: SubmitEvent) {
    event.preventDefault();
    status = error = "";
    const lines = websites.split("\n").map((l) => l.trim()).filter(Boolean);
    const bad = lines.find((l) => origin(l) === null);
    if (bad) error = `${t("badOrigin")} ${bad}`;
    else if (!lines.length) error = t("needOrigin");
    if (error) return;
    const origins = [...new Set(lines.map((l) => origin(l)!))];
    await saveFormSettings(form.id, { origins, retentionMonths: retention });
    websites = origins.join("\n");
    status = t("saved");
  }

  async function erase(event: SubmitEvent) {
    event.preventDefault();
    if (typed !== form.name) return;
    dialog.close();
    await deleteForm(form.id);
    gone();
  }
</script>

<div class="column">
  <h2>{t("embed")}</h2>
  <pre>{code}</pre>
  <button class="plain" onclick={copyCode}>{t("copyCode")}</button>

  <form onsubmit={save} novalidate>
    <label>{t("websites")}<textarea bind:value={websites} spellcheck="false" aria-describedby="websites-help"></textarea></label>
    <p class="dim" id="websites-help">{t("websitesHelp")}</p>
    <label>{t("retention")}
      <select bind:value={retention}>
        <option value={0}>{t("never")}</option>
        <option value={6}>{t("after6")}</option>
        <option value={12}>{t("after12")}</option>
      </select>
    </label>
    {#if error}<p class="error" role="alert">{error}</p>{/if}
    <button class="primary">{t("save")}</button>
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
  pre { margin: 0 0 10px; padding: 14px; overflow-x: auto; font-size: 13px; background: var(--wash); border-radius: 10px; }
  form { margin-top: 28px; }
  .error { color: light-dark(oklch(0.5 0.18 28), oklch(0.78 0.13 28)); }
  dialog { width: min(440px, calc(100vw - 32px)); padding: 22px; color: var(--ink); background: var(--raised); border: 1px solid var(--line); border-radius: 18px; }
  dialog::backdrop { background: oklch(0 0 0 / 0.55); }
  dialog form { margin-top: 0; }
  .actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 14px; }
</style>
