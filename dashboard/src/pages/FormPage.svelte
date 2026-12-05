<script lang="ts">
  import type { Admin, FormInfo } from "../lib/admin.ts";
  import { codeOf, errorText } from "../lib/errors.ts";
  import { t } from "../lib/settings.svelte.ts";
  import FormSettings from "./FormSettings.svelte";

  let { id, api, admin, samples, back, signOut }: {
    id: string;
    api: Admin;
    admin: boolean;
    /** Inbox and design with made-up data, during development only. */
    samples: typeof import("../lib/sample.ts") | null;
    back: () => void;
    signOut: () => void;
  } = $props();

  let form = $state.raw<FormInfo | null | undefined>(undefined);
  let error = $state("");
  const tabs = [["inbox", "inbox"], ["design", "design"], ["settings", "settingsTab"]] as const;
  // Without submissions in the dashboard yet, the settings with the code come first.
  // svelte-ignore state_referenced_locally
  let tab = $state<(typeof tabs)[number][0]>(samples ? "inbox" : "settings");

  async function load() {
    try {
      // svelte-ignore state_referenced_locally
      form = (await api.forms()).find((f) => f.id === id) ?? null;
    } catch (e) {
      error = errorText(codeOf(e));
    }
  }
  void load();

  // What the pages with made-up data expect.
  const sample = $derived(form ? { id: form.id, name: form.name, origin: form.origins[0] ?? "", pages: [] as string[] } : null);
</script>

<button class="back dim" onclick={back}>← {t("forms")}</button>
{#if error}
  <p role="alert">{error}</p>
{:else if form === undefined}
  <p class="dim" role="status">{t("loading")}</p>
{:else if form === null}
  <p class="dim">{t("empty")}</p>
{:else}
  <h1>{form.name}</h1>
  <div class="dim">{form.origins.join(", ")}</div>
  <nav>
    {#each tabs as [value, label] (value)}
      <button aria-current={tab === value ? "page" : undefined} onclick={() => (tab = value)}>{t(label)}</button>
    {/each}
  </nav>
  {#if tab === "settings"}
    <!-- Hiding is a courtesy. The server refuses others (ADR 0003). -->
    {#if admin}
      <FormSettings {form} {api} {signOut} saved={(next) => (form = next)} gone={back} />
    {:else}
      <p class="dim">{t("adminOnly")}</p>
    {/if}
  {:else if samples && sample}
    {#if tab === "inbox"}<samples.Inbox form={sample} />{:else}<samples.Design formId={sample.id} />{/if}
  {:else}
    <p class="dim">{t("comingSoon")}</p>
  {/if}
{/if}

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
