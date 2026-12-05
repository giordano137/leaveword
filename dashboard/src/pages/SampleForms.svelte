<script lang="ts">
  // The pages with made-up data, for development only.
  import type { Screen } from "../lib/screens.ts";
  import { t } from "../lib/settings.svelte.ts";
  import FormPage from "./FormPage.svelte";
  import Forms from "./Forms.svelte";

  let { screen, go }: { screen: Screen; go: (next: Screen) => void } = $props();
</script>

{#if screen === "forms"}
  <Forms open={(id) => go(`form/${id}`)} />
{:else if screen === "accounts"}
  <h1>{t("accounts")}</h1>
  <p class="dim">{t("comingSoon")}</p>
{:else}
  {#key screen}<FormPage id={screen.slice(5)} back={() => go("forms")} />{/key}
{/if}
<p class="note dim">{t("mockData")}</p>

<style>
  .note { font-size: 14px; margin-top: 48px; }
</style>
