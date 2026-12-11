<script lang="ts">
  import type { Admin, FormInfo } from "../lib/admin.ts";
  import { codeOf, errorText } from "../lib/errors.ts";
  import type { FormPart } from "../lib/screens.ts";
  import { t } from "../lib/settings.svelte.ts";
  import Design from "./Design.svelte";
  import FormSettings from "./FormSettings.svelte";
  import Inbox from "./Inbox.svelte";

  let { id, part, api, back, changed, openSettings, signOut }: {
    id: string;
    part: FormPart;
    api: Admin;
    back: () => void;
    changed: () => void;
    openSettings: () => void;
    signOut: () => void;
  } = $props();

  let form = $state.raw<FormInfo | null | undefined>(undefined);
  let error = $state("");
  // Only whoever manages a form sees its design and settings. Hiding is a courtesy, the server refuses others.
  const manage = $derived(form?.access === "manage");

  async function load() {
    try {
      // svelte-ignore state_referenced_locally
      form = (await api.forms()).find((f) => f.id === id) ?? null;
    } catch (e) {
      error = errorText(codeOf(e));
    }
  }
  void load();
</script>

{#if error}
  <p role="alert">{error}</p>
{:else if form === undefined}
  <p class="dim" role="status">{t("loading")}</p>
{:else if form === null}
  <p class="dim">{t("empty")}</p>
{:else}
  {#if part === "inbox" || !manage}
    <Inbox {form} {api} {changed} openSettings={openSettings} {signOut} />
  {:else}
    <header class:narrow={part === "settings"}>
      <h1>{part === "design" ? t("design") : form.name}</h1>
      <div class="dim">{part === "design" ? form.name : t("formSettings")}</div>
    </header>
    {#if part === "design"}
      <Design formId={form.id} {api} {signOut} />
    {:else}
      <FormSettings {form} {api} {signOut} saved={(next) => { form = next; changed(); }} gone={back} />
    {/if}
  {/if}
{/if}

<style>
  header { margin-bottom: 16px; overflow-wrap: anywhere; }
  header h1 { margin: 22px 0 0; font-size: 24px; }
  .narrow { max-width: 680px; margin-inline: auto; }
</style>
