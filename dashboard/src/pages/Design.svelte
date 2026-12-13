<script lang="ts">
  import de from "../../../widget/src/locales/de.json";
  import en from "../../../widget/src/locales/en.json";
  import type { Admin } from "../lib/admin.ts";
  import { accentForLogo, textOn } from "../lib/check.ts";
  import { intentIds, toDoc, toFields, type Fields } from "../lib/design.ts";
  import { codeOf, errorText } from "../lib/errors.ts";
  import { readLogo } from "../lib/logo.ts";
  import { settings, t } from "../lib/settings.svelte.ts";
  import Preview from "./Preview.svelte";

  let { formId, api, signOut }: { formId: string; api: Admin; signOut: () => void } = $props();

  let draft = $state<Fields | null>(null);
  // What visitors see, and what the server holds as draft, as text to compare.
  let published = $state("");
  let saved = "";
  let version = 0;
  let error = $state("");
  let busy = $state(false);
  const changed = $derived(draft !== null && JSON.stringify(toDoc(draft)) !== published);
  const on = $derived(draft ? textOn(draft.accent) : null);

  let suggested = $state<string[]>([]);
  let logoMessage = $state<"" | "noColours" | "badLogo">("");
  const positions = [["", "logoAuto"], ["top", "logoTop"], ["side", "logoSide"]] as const;
  // The built-in texts, shown where nothing of one's own is entered, in the language of the dashboard
  // like the preview next to them.
  const builtIn = $derived((settings.language === "de" ? de : en) as Record<string, string>);

  function fail(e: unknown) {
    const code = codeOf(e);
    if (code === "sign_in_required") return signOut();
    error = errorText(code);
  }

  async function load() {
    try {
      const state = await api.design(formId);
      published = JSON.stringify(toDoc(toFields(state.published)));
      draft = toFields(state.draft ?? state.published);
      saved = JSON.stringify(toDoc(draft));
      version = state.version;
    } catch (e) {
      fail(e);
    }
  }
  void load();

  // One save after the other, each with the version the one before returned.
  let queue: Promise<void> = Promise.resolve();
  function save(): Promise<void> {
    queue = queue.then(async () => {
      if (!draft) return;
      const doc = toDoc($state.snapshot(draft));
      const text = JSON.stringify(doc);
      if (text === saved) return;
      version = await api.saveDraft(formId, version, doc);
      saved = text;
      error = "";
    });
    const done = queue;
    queue = queue.catch(() => {});
    return done;
  }

  // Every change is kept as a draft, a moment after typing stops.
  $effect(() => {
    if (!draft) return;
    JSON.stringify(draft);
    const wait = setTimeout(() => save().catch(fail), 700);
    return () => clearTimeout(wait);
  });

  async function publish() {
    busy = true;
    try {
      await save();
      const text = saved;
      await api.publishDesign(formId, version);
      version += 1;
      published = text;
    } catch (e) {
      fail(e);
    }
    busy = false;
  }

  async function discard() {
    busy = true;
    try {
      await queue;
      await api.discardDraft(formId);
      await load();
      suggested = [];
    } catch (e) {
      fail(e);
    }
    busy = false;
  }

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
</script>

{#if error && !draft}<p role="alert">{error}</p>{/if}
{#if draft && on}
  <div class="studio">
    <div class="column">
      <details class="panel" open>
        <summary><h2>{t("logo")}</h2></summary>
        <p class="dim">{t("logoHelp")}</p>
        <div class="logo">
          {#if draft.logo}<img src={draft.logo} alt="" />{/if}
          <label class="file">{t(draft.logo ? "replaceLogo" : "chooseLogo")}<input type="file" accept=".svg,.png,.webp,image/svg+xml,image/png,image/webp" onchange={(e) => chooseLogo(e.currentTarget)} /></label>
          {#if draft.logo}<button type="button" class="plain" onclick={removeLogo}>{t("removeLogo")}</button>{/if}
        </div>
        {#if logoMessage}<p class="dim" role="status">{t(logoMessage)}</p>{/if}
        <!-- Always there, so that one knows what a logo brings. -->
        <fieldset disabled={!draft.logo}>
          <label class="check show"><input type="checkbox" bind:checked={draft.widgetLogo} />{t("widgetLogo")}</label>
          <p class="dim">{t(draft.logo ? "widgetLogoHelp" : "chooseLogoFirst")}</p>
          <h3 id="position">{t("logoPosition")}</h3>
          <div class="segments" role="radiogroup" aria-labelledby="position">
            {#each positions as [value, label] (value)}
              <label><input type="radio" name="position" {value} bind:group={draft.logoPosition} disabled={!draft.widgetLogo} /><span>{t(label)}</span></label>
            {/each}
          </div>
          {#if draft.logo && draft.widgetLogo && !draft.logoPosition}<p class="dim">{t("logoAutoHelp")}</p>{/if}
        </fieldset>
      </details>

      <details class="panel" open>
        <summary><h2>{t("accent")}</h2></summary>
        {#if suggested.length}
          <p class="dim">{t("fromLogo")}</p>
          <div class="swatches">
            {#each suggested as colour (colour)}
              <button type="button" aria-label={colour} title={colour} aria-pressed={draft.accent === colour} style:background={colour} onclick={() => (draft!.accent = colour)}></button>
            {/each}
          </div>
        {/if}
        <label class="colour"><input type="color" bind:value={draft.accent} oninput={() => (draft!.beforeLogo = "")} /><span>{draft.accent}</span></label>
        <p class="dim">{t(on.color === "#fff" ? "contrastWhite" : "contrastBlack")} {on.ratio.toFixed(1)} : 1</p>
        <label class="check"><input type="checkbox" bind:checked={draft.beam} />{t("beam")}</label>
      </details>

      <details class="panel">
        <summary><h2>{t("texts")}</h2></summary>
        <p class="dim">{t("emptyMeansStandard")}</p>
        <label>{t("greeting")}<input bind:value={draft.title} maxlength="120" placeholder={builtIn.title} /></label>
        <label>{t("subline")}<textarea bind:value={draft.lead} maxlength="300" placeholder={builtIn.lead}></textarea></label>
      </details>

      <details class="panel">
        <summary><h2>{t("intentsAndRoles")}</h2></summary>
        {#each intentIds as id, i (id)}
          <details>
            <summary>{draft.tiles[i]!.label || builtIn[`intent.${id}`] || id}</summary>
            <label>{t("tileLabel")}<input bind:value={draft.tiles[i]!.label} maxlength="40" placeholder={builtIn[`intent.${id}`]} /></label>
            <label>{t("tileQuestion")}<input bind:value={draft.tiles[i]!.question} maxlength="120" placeholder={builtIn[`ask.${id}`]} /></label>
          </details>
        {/each}
        <label class="roles">{t("rolesLines")}<textarea bind:value={draft.roles}></textarea></label>
        <p class="dim">{t("noRoleStays")}</p>
      </details>

      <details class="panel">
        <summary><h2>{t("formPage")}</h2></summary>
        <p class="dim">{t("pageDesignHelp")}</p>
        <h3 id="layout">{t("layout")}</h3>
        <div class="segments" role="radiogroup" aria-labelledby="layout">
          <label><input type="radio" name="layout" value="" bind:group={draft.pageLayout} /><span>{t("layoutSplit")}</span></label>
          <label><input type="radio" name="layout" value="centered" bind:group={draft.pageLayout} /><span>{t("layoutCentered")}</span></label>
        </div>
        <label class="roles">{t("pageLead")}<textarea bind:value={draft.pageLead} maxlength="1000" placeholder={draft.lead || builtIn.lead}></textarea></label>
        <label class="check"><input type="checkbox" checked={!draft.hideTrust} onchange={(e) => (draft!.hideTrust = !e.currentTarget.checked)} />{t("showTrust")}</label>
      </details>

      <div class="savebar" class:pending={changed}>
        {#if error}<p class="error" role="alert">{error}</p>{:else}<p role="status">{t(changed ? "unpublished" : "published")}</p>{/if}
        <button type="button" class="plain" disabled={!changed || busy} onclick={discard}>{t("discard")}</button>
        <button type="button" class="primary" disabled={!changed || busy} onclick={publish}>{t("publish")}</button>
      </div>
    </div>
    <Preview design={draft} />
  </div>
{/if}

<style>
  .studio { display: grid; grid-template-columns: minmax(0, 5fr) minmax(0, 6fr); gap: 28px; align-items: start; }
  .column { display: grid; gap: 16px; }
  .panel { padding: 0 20px; background: var(--sheet); border: 1px solid var(--line); border-radius: 12px; box-shadow: var(--near); }
  .panel[open] { padding-bottom: 16px; }
  summary { cursor: pointer; }
  .panel > summary { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 13px 0; list-style: none; }
  .panel > summary::-webkit-details-marker { display: none; }
  .panel > summary::after { content: "+"; color: var(--dim); font-size: 18px; }
  .panel[open] > summary::after { content: "−"; }
  h2 { margin: 0; font-size: 16px; }
  fieldset { margin: 0; padding: 0; border: 0; min-width: 0; }
  fieldset:disabled, .segments:has(input:disabled) { opacity: 0.5; }
  fieldset:disabled .segments:has(input:disabled) { opacity: 1; }
  .show { margin: 14px 0 0; }
  h3 { margin: 16px 0 8px; font-size: 14px; }
  p.dim { margin: 4px 0 10px; font-size: 14px; }
  label { font-size: 14px; }
  .logo { display: flex; flex-wrap: wrap; align-items: center; gap: 12px; }
  .logo img { height: 56px; max-width: 180px; object-fit: contain; border-radius: 12px; }
  .file { position: relative; margin: 0; padding: 8px 16px; font-weight: 700; border: 1px solid var(--line); border-radius: 10px; cursor: pointer; }
  .file input { position: absolute; inset: 0; opacity: 0; cursor: pointer; }
  .file:focus-within { outline: 3px solid var(--petrol); outline-offset: 2px; }
  .segments { display: inline-flex; flex-wrap: wrap; gap: 4px; padding: 4px; background: var(--paper); border: 1px solid var(--line); border-radius: 12px; }
  .segments label { position: relative; margin: 0; font-weight: 400; }
  .segments input { position: absolute; inset: 0; margin: 0; opacity: 0; cursor: pointer; }
  .segments span { display: block; padding: 6px 16px; color: var(--dim); border-radius: 9px; }
  .segments input:checked + span { color: var(--on-petrol); background: var(--petrol); font-weight: 700; }
  .segments input:focus-visible + span { outline: 3px solid var(--petrol); outline-offset: 2px; }
  .swatches { display: flex; gap: 8px; margin-bottom: 12px; }
  .swatches button { width: 38px; height: 38px; border: 2px solid var(--line); border-radius: 50%; }
  .swatches button[aria-pressed="true"] { border-color: var(--ink); box-shadow: 0 0 0 2px var(--paper) inset; }
  .colour { display: inline-flex; align-items: center; gap: 10px; font-weight: 400; font-family: ui-monospace, monospace; }
  .colour input { width: 52px; height: 38px; padding: 0; background: none; border: 0; cursor: pointer; }
  .panel details { border-bottom: 1px solid var(--line); }
  .panel details summary { padding: 11px 0; font-weight: 600; }
  .roles { margin-top: 18px; }
  .savebar { display: flex; flex-wrap: wrap; align-items: center; justify-content: flex-end; gap: 8px; padding: 8px 8px 8px 16px; border: 1px solid transparent; border-radius: 14px; }
  .savebar p { flex: 1; margin: 0; font-size: 14px; color: var(--dim); }
  .savebar .error { color: light-dark(oklch(0.5 0.18 28), oklch(0.78 0.13 28)); }
  .savebar.pending { position: sticky; bottom: 12px; z-index: 2; background: var(--raised); border-color: var(--line); box-shadow: 0 16px 40px -18px oklch(0 0 0 / 0.55); }
  @media (max-width: 900px) { .studio { grid-template-columns: minmax(0, 1fr); } }
</style>
