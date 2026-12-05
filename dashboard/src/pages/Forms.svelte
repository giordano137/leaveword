<script lang="ts">
  import { listForms } from "../lib/api.ts";
  import { settings, t } from "../lib/settings.svelte.ts";

  let { open }: { open: (id: string) => void } = $props();
  const forms = listForms();
  const day = $derived(new Intl.DateTimeFormat(settings.language, { day: "numeric", month: "long" }));
</script>

<h1>{t("forms")}</h1>
{#await forms}
  <p class="dim" role="status">{t("loading")}</p>
{:then list}
  {#each list as form (form.id)}
    <button class="slip form" onclick={() => open(form.id)}>
      <span class="main">
        <strong>{form.name}</strong>
        <span class="dim">{form.origin}</span>
        <span>{form.open} {t("openCount")} {#if form.unread}<span class="badge">{form.unread} {t("newCount")}</span>{/if}</span>
      </span>
      {#if form.latest}
        <span class="latest">
          <span class="dim">{day.format(form.latest.createdAt)}</span>
          <span class="text">{form.latest.message}</span>
        </span>
      {/if}
    </button>
  {/each}
{/await}

<style>
  .form { display: flex; gap: 24px; align-items: center; width: 100%; margin-top: 14px; padding: 22px 26px; border: 0; text-align: left; transition: translate 0.2s, background 0.2s; }
  .form:hover { translate: 0 -2px; background: var(--wash); }
  .form:focus-visible { outline-offset: -4px; }
  .main, .latest { display: grid; flex: 1; min-width: 0; }
  strong { font-size: 21px; letter-spacing: -0.02em; }
  .latest { font-size: 14px; }
  .text { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  @media (max-width: 620px) { .latest { display: none; } }
</style>
