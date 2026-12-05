<script lang="ts">
  import type { Design } from "../lib/api.ts";
  import { t } from "../lib/settings.svelte.ts";

  let { design, textColor }: { design: Design; textColor: string } = $props();
  let phone = $state(false);
  let dark = $state(false);
  let picked = $state(0);
  const roles = $derived(design.roles.split("\n").map((r) => r.trim()).filter(Boolean));
</script>

<section class="canvas" aria-label={t("preview")}>
  <div class="switches">
    <label class="check"><input type="checkbox" bind:checked={phone} />{t("onPhone")}</label>
    <label class="check"><input type="checkbox" bind:checked={dark} />{t("darkSite")}</label>
  </div>
  <div class="device" class:phone class:dark class:beam={design.beam} style:--a={design.accent} style:--on-a={textColor}>
    <div class="top">
      <!-- 64 px high with rounded corners (ADR 0004). -->
      {#if design.logo}<img class="logo" src={design.logo} alt="" />{/if}
      <h2>{design.greeting}</h2>
      <p>{design.subline}</p>
    </div>
    <div class="inner">
      <div class="tiles">
        {#each design.tiles as tile, i (i)}
          <button aria-pressed={picked === i} onclick={() => (picked = i)}>{tile.label}</button>
        {/each}
      </div>
      <p class="question">{design.tiles[picked]?.question}</p>
      <div class="field">{t("yourMessage")}</div>
      {#if roles.length}
        <div class="chips"><span>{t("noRole")}</span>{#each roles as role}<span>{role}</span>{/each}</div>
      {/if}
      <div class="send">{t("send")}</div>
    </div>
  </div>
  <p class="dim small">{t("previewNote")}</p>
</section>

<style>
  .canvas { position: sticky; top: 16px; }
  .switches { display: flex; gap: 18px; }
  .device { --bg: oklch(1 0 0); --fg: oklch(0.24 0.02 240); max-width: 100%; margin: 8px auto 0; overflow: hidden; color: var(--fg); background: var(--bg); border: 1px solid var(--line); border-radius: 26px; transition: max-width 0.3s; }
  .dark { --bg: oklch(0.2 0.012 250); --fg: oklch(0.93 0.008 240); }
  .phone { max-width: 360px; }
  .beam { box-shadow: 0 0 0 2px var(--a), 0 0 28px -4px var(--a); }
  .top { padding: 28px; background: color-mix(in oklab, var(--a) 14%, var(--bg)); overflow-wrap: anywhere; }
  .logo { display: block; height: 64px; width: auto; max-width: min(260px, 100%); margin-bottom: 18px; object-fit: contain; object-position: left; border-radius: 14px; }
  h2 { margin: 0; font-size: 26px; line-height: 1.2; }
  .top p { margin: 8px 0 0; opacity: 0.75; }
  .inner { padding: 22px; container-type: inline-size; overflow-wrap: anywhere; }
  .tiles { display: grid; grid-template-columns: repeat(4, 1fr); gap: 8px; }
  .tiles button { padding: 14px 6px; font-size: 14px; font-weight: 600; color: var(--fg); background: color-mix(in oklab, var(--a) 9%, var(--bg)); border: 0; border-radius: 16px; }
  .tiles button[aria-pressed="true"] { color: var(--on-a); background: var(--a); }
  @container (max-width: 420px) { .tiles { grid-template-columns: 1fr 1fr; } }
  .question { font-weight: 700; }
  .field { min-height: 80px; margin-bottom: 14px; padding: 10px; opacity: 0.65; border: 1px solid color-mix(in oklab, var(--fg) 25%, var(--bg)); border-radius: 12px; }
  .chips { display: flex; flex-wrap: wrap; gap: 6px; }
  .chips span { padding: 5px 12px; font-size: 14px; background: color-mix(in oklab, var(--a) 9%, var(--bg)); border-radius: 99px; }
  .send { margin-top: 16px; padding: 12px; text-align: center; font-weight: 700; color: var(--on-a); background: var(--a); border-radius: 12px; }
  .small { font-size: 13px; text-align: center; }
  @media (max-width: 900px) { .canvas { position: static; } }
</style>
