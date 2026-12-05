<script lang="ts">
  import { getDesign, publishDesign, saveDraft, type Design } from "../lib/api.ts";
  import { accentForLogo, textOn } from "../lib/check.ts";
  import { readLogo } from "../lib/logo.ts";
  import { t } from "../lib/settings.svelte.ts";
  import Preview from "./Preview.svelte";

  let { formId }: { formId: string } = $props();

  let draft = $state<Design | null>(null);
  let published = $state("");
  const changed = $derived(draft !== null && JSON.stringify(draft) !== published);
  const on = $derived(draft ? textOn(draft.accent) : null);

  let suggested = $state<string[]>([]);
  let logoMessage = $state<"" | "noColours" | "badLogo">("");

  // The strongest colour is taken over at once. It stays a draft and can be changed.
  async function chooseLogo(input: HTMLInputElement) {
    const file = input.files?.[0];
    input.value = "";
    if (!file || !draft) return;
    try {
      const read = await readLogo(file);
      draft.logo = read.url;
      suggested = read.colours;
      logoMessage = read.colours.length ? "" : "noColours";
      Object.assign(draft, accentForLogo(draft, read.colours[0]));
    } catch {
      logoMessage = "badLogo";
    }
  }

  function removeLogo() {
    if (!draft) return;
    Object.assign(draft, accentForLogo(draft, undefined), { logo: "" });
    suggested = [];
    logoMessage = "";
  }

  async function load() {
    const stored = await getDesign(formId);
    published = JSON.stringify(stored.published);
    draft = stored.draft;
  }
  load();

  // Every change is kept as a draft. Visitors see it only after publishing.
  $effect(() => {
    if (draft) saveDraft(formId, $state.snapshot(draft));
  });

  async function publish() {
    await publishDesign(formId);
    published = JSON.stringify(draft);
  }
  function discard() {
    draft = JSON.parse(published);
  }
</script>

{#if draft && on}
  <div class="studio">
    <div>
      <details open>
        <summary>{t("logoAndColour")}</summary>
        <label>{t("logo")}<input type="file" accept=".svg,.png,.webp,image/svg+xml,image/png,image/webp" onchange={(e) => chooseLogo(e.currentTarget)} /></label>
        {#if draft.logo}
          <button class="plain" onclick={removeLogo}>{t("removeLogo")}</button>
        {/if}
        {#if logoMessage}<p class="dim" role="status">{t(logoMessage)}</p>{/if}
        {#if suggested.length}
          <p class="dim">{t("fromLogo")}</p>
          <div class="swatches">
            {#each suggested as colour (colour)}
              <button aria-label={colour} title={colour} aria-pressed={draft.accent === colour} style:background={colour} onclick={() => (draft!.accent = colour)}></button>
            {/each}
          </div>
        {/if}
        <label>{t("accent")} <input type="color" bind:value={draft.accent} oninput={() => (draft!.beforeLogo = "")} /></label>
        <p class="dim">{t(on.color === "#fff" ? "contrastWhite" : "contrastBlack")} {on.ratio.toFixed(1)} : 1</p>
        <label class="check"><input type="checkbox" bind:checked={draft.beam} />{t("beam")}</label>
      </details>
      <details>
        <summary>{t("texts")}</summary>
        <label>{t("greeting")}<input bind:value={draft.greeting} maxlength="120" /></label>
        <label>{t("subline")}<textarea bind:value={draft.subline} maxlength="300"></textarea></label>
      </details>
      <details>
        <summary>{t("intentsAndRoles")}</summary>
        {#each draft.tiles as tile, i (i)}
          <fieldset>
            <label>{t("tileLabel")} {i + 1}<input bind:value={tile.label} maxlength="40" /></label>
            <label>{t("tileQuestion")}<input bind:value={tile.question} maxlength="120" /></label>
          </fieldset>
        {/each}
        <label>{t("rolesLines")}<textarea bind:value={draft.roles}></textarea></label>
        <p class="dim">{t("noRoleStays")}</p>
      </details>
      <div class="actions">
        <button class="primary" disabled={!changed} onclick={publish}>{t("publish")}</button>
        <button class="plain" disabled={!changed} onclick={discard}>{t("discard")}</button>
      </div>
      <p class="dim" role="status">{t(changed ? "unpublished" : "published")}</p>
    </div>
    <Preview design={draft} textColor={on.color} />
  </div>
{/if}

<style>
  .studio { display: grid; grid-template-columns: minmax(0, 5fr) minmax(0, 6fr); gap: 32px; align-items: start; }
  .swatches { display: flex; gap: 8px; margin-bottom: 14px; }
  .swatches button { width: 40px; height: 40px; border: 2px solid var(--line); border-radius: 50%; }
  .swatches button[aria-pressed="true"] { border-color: var(--ink); box-shadow: 0 0 0 2px var(--paper) inset; }
  details { padding: 4px 0; border-bottom: 1px solid var(--line); }
  summary { padding: 12px 0; font-weight: 700; cursor: pointer; }
  fieldset { margin: 0 0 8px; padding: 0 0 0 12px; border: 0; border-left: 3px solid var(--line); }
  .actions { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 18px; }
  @media (max-width: 900px) { .studio { grid-template-columns: minmax(0, 1fr); } }
</style>
