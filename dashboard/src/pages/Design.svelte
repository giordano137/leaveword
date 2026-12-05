<script lang="ts">
  import { getDesign, publishDesign, saveDraft, type Design } from "../lib/api.ts";
  import { textOn } from "../lib/check.ts";
  import { t } from "../lib/settings.svelte.ts";
  import Preview from "./Preview.svelte";

  let { formId }: { formId: string } = $props();

  let draft = $state<Design | null>(null);
  let published = $state("");
  const changed = $derived(draft !== null && JSON.stringify(draft) !== published);
  const on = $derived(draft ? textOn(draft.accent) : null);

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
      <details>
        <summary>{t("looks")}</summary>
        <label>{t("accent")} <input type="color" bind:value={draft.accent} /></label>
        <p class="dim">{t(on.color === "#fff" ? "contrastWhite" : "contrastBlack")} {on.ratio.toFixed(1)} : 1</p>
        <label class="check"><input type="checkbox" bind:checked={draft.beam} />{t("beam")}</label>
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
  details { padding: 4px 0; border-bottom: 1px solid var(--line); }
  summary { padding: 12px 0; font-weight: 700; cursor: pointer; }
  fieldset { margin: 0 0 8px; padding: 0 0 0 12px; border: 0; border-left: 3px solid var(--line); }
  .actions { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 18px; }
  @media (max-width: 900px) { .studio { grid-template-columns: minmax(0, 1fr); } }
</style>
