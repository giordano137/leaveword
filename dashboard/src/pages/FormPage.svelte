<script lang="ts">
  import { currentAccount, listForms } from "../lib/api.ts";
  import { t } from "../lib/settings.svelte.ts";
  import Design from "./Design.svelte";
  import FormSettings from "./FormSettings.svelte";
  import Inbox from "./Inbox.svelte";

  let { id, back }: { id: string; back: () => void } = $props();
  // The component is created anew for every form, so reading id once is right.
  // svelte-ignore state_referenced_locally
  const form = listForms().then((list) => list.find((f) => f.id === id));
  const account = currentAccount();
  const tabs = [["inbox", "inbox"], ["overview", "overview"], ["design", "design"], ["settings", "settingsTab"]] as const;
  let tab = $state<(typeof tabs)[number][0]>("inbox");
</script>

<button class="back dim" onclick={back}>← {t("forms")}</button>
{#await form then found}
  {#if found}
    <h1>{found.name}</h1>
    <div class="dim">{found.origin}</div>
    <nav>
      {#each tabs as [value, label] (value)}
        <button aria-current={tab === value ? "page" : undefined} onclick={() => (tab = value)}>{t(label)}</button>
      {/each}
    </nav>
    {#if tab === "inbox"}
      <Inbox form={found} />
    {:else if tab === "overview"}
      <p class="dim">{t("comingSoon")}</p>
    {:else}
      <!-- Hiding is a courtesy. The server has to refuse others (ADR 0003). -->
      {#await account then who}
        {#if who.role !== "admin"}
          <p class="dim">{t("adminOnly")}</p>
        {:else if tab === "design"}
          <Design formId={found.id} />
        {:else}
          <FormSettings form={found} gone={back} />
        {/if}
      {/await}
    {/if}
  {:else}
    <p class="dim">{t("empty")}</p>
  {/if}
{/await}

<style>
  /* The design tab needs room for the preview. */
  :global(header:has(+ main .studio)), :global(header + main:has(.studio)) { max-width: 1180px !important; }
  .back { margin: 20px 0 0 -10px; padding: 6px 10px; border: 0; border-radius: 8px; background: none; }
  h1 { margin-top: 12px; }
  nav { display: flex; gap: 4px; margin: 22px 0; border-bottom: 1px solid var(--line); overflow-x: auto; }
  nav button { padding: 10px 14px; border: 0; border-bottom: 3px solid transparent; background: none; color: var(--dim); white-space: nowrap; }
  nav button[aria-current] { border-bottom-color: var(--petrol); color: var(--ink); font-weight: 700; }
  nav button:focus-visible { outline-offset: -3px; }
</style>
