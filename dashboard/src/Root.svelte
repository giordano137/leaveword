<script lang="ts">
  import App from "./App.svelte";
  import { t } from "./lib/settings.svelte.ts";
</script>

<!-- A browser that changes the page, for example with a focus or reader mode,
     can break the drawing. Say so instead of leaving "Loading" behind. Nothing
     here but text, so that it still appears then. -->
<svelte:boundary onerror={(error) => console.error(error)}>
  <App />
  {#snippet failed()}
    <main class="broken">
      <p>{t("broken")}</p>
      <button onclick={() => location.reload()}>{t("reload")}</button>
    </main>
  {/snippet}
</svelte:boundary>

<style>
  .broken { display: grid; place-content: center; justify-items: center; gap: 12px; min-height: 100dvh; padding: 24px; text-align: center; }
  p { max-width: 46ch; }
</style>
