<script lang="ts">
  import "../../../widget/src/element.ts";
  import type { Preview } from "../../../widget/src/settings.ts";
  import { intentIds, toDoc, type Fields } from "../lib/design.ts";
  import { t } from "../lib/settings.svelte.ts";

  let { design }: { design: Fields } = $props();
  let phone = $state(false);
  let dark = $state(false);
  let widget = $state<(HTMLElement & { preview?: Preview }) | undefined>();

  // The same settings the server will send once the design is published.
  $effect(() => {
    if (!widget) return;
    const doc = toDoc(design);
    widget.preview = {
      title: doc.title, lead: doc.lead, accent: doc.accent, logo: doc.widgetLogo ? doc.logo : undefined, logoPosition: doc.logoPosition,
      beam: doc.beam, roles: doc.roles,
      intents: intentIds.map((id) => ({ id, label: doc.intents?.[id]?.label, question: doc.intents?.[id]?.question })),
    };
  });
</script>

<section class="canvas" aria-label={t("preview")}>
  <div class="switches">
    <label class="check"><input type="checkbox" bind:checked={phone} />{t("onPhone")}</label>
    <label class="check"><input type="checkbox" bind:checked={dark} />{t("darkSite")}</label>
  </div>
  <!-- The widget takes its colours from the page around it, so this box plays the website.
       It is built anew when that changes. -->
  <div class="website" class:phone class:dark>
    {#key dark}
      <leave-word lang="de" bind:this={widget}></leave-word>
    {/key}
  </div>
  <p class="dim small">{t("previewNote")}</p>
</section>

<style>
  .canvas { position: sticky; top: 16px; }
  .switches { display: flex; gap: 18px; }
  .website { margin: 8px auto 0; padding: 16px; color: oklch(0.24 0.02 240); background-color: oklch(1 0 0); border: 1px solid var(--line); border-radius: 18px; transition: max-width 0.3s; --lw-max-width: 100%; }
  .dark { color: oklch(0.93 0.008 240); background-color: oklch(0.2 0.012 250); }
  .phone { max-width: 390px; }
  .small { font-size: 13px; text-align: center; }
  @media (max-width: 900px) { .canvas { position: static; } }
</style>
