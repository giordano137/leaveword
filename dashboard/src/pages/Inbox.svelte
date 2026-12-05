<script lang="ts">
  import { listSubmissions, type Box, type Filter, type Form, type Intent, type Submission } from "../lib/api.ts";
  import { t } from "../lib/settings.svelte.ts";
  import type { Key } from "../lib/text.ts";
  import SubmissionSlip from "./SubmissionSlip.svelte";

  let { form }: { form: Form } = $props();

  const boxes: [Box, Key][] = [["open", "open"], ["done", "doneBox"], ["starred", "starredBox"], ["spam", "spamBox"]];
  const intents: [Intent, Key][] = [["feedback", "intentFeedback"], ["idea", "intentIdea"], ["wish", "intentWish"], ["question", "intentQuestion"]];
  const filter = $state<Filter>({ box: "open", intent: "", page: "", search: "" });
  let items = $state<Submission[]>([]);
  let more = $state(false);
  let loading = $state(true);
  let opened = $state<number | null>(null);
  let status = $state("");
  // Answers can arrive out of order while someone types. Only the newest counts.
  let latest = 0;

  async function load(after: number | null) {
    const request = ++latest;
    loading = true;
    const result = await listSubmissions(form.id, $state.snapshot(filter), after);
    if (request !== latest) return;
    items = after === null ? result.items : [...items, ...result.items];
    more = result.more;
    loading = false;
  }

  $effect(() => {
    // Reading each field here makes the effect run again when one changes.
    void [filter.box, filter.intent, filter.page, filter.search];
    opened = null;
    load(null);
  });

  function remove(id: number, message: string) {
    items = items.filter((s) => s.id !== id);
    opened = null;
    status = message;
  }
</script>

<div class="boxes">
  {#each boxes as [value, label] (value)}
    <button aria-pressed={filter.box === value} onclick={() => (filter.box = value)}>{t(label)}</button>
  {/each}
</div>

<div class="filters">
  <input type="search" placeholder={t("search")} aria-label={t("search")} bind:value={filter.search} />
  <select aria-label={t("allKinds")} bind:value={filter.intent}>
    <option value="">{t("allKinds")}</option>
    {#each intents as [value, label] (value)}<option {value}>{t(label)}</option>{/each}
  </select>
  <select aria-label={t("allPages")} bind:value={filter.page}>
    <option value="">{t("allPages")}</option>
    {#each form.pages as page (page)}<option value={page}>{page}</option>{/each}
  </select>
</div>

{#each items as item (item.id)}
  <SubmissionSlip
    {item}
    origin={form.origin}
    open={opened === item.id}
    unstarred={() => filter.box === "starred" && remove(item.id, "")}
    toggle={() => (opened = opened === item.id ? null : item.id)}
    gone={(message) => remove(item.id, message)}
    say={(message) => (status = message)}
  />
{:else}
  {#if !loading}<p class="dim">{t("empty")}</p>{/if}
{/each}

{#if loading}<p class="dim">{t("loading")}</p>{/if}
{#if more && !loading}
  <button class="more" onclick={() => load(items[items.length - 1]?.id ?? null)}>{t("more")}</button>
{/if}
<p class="status dim" role="status">{status}</p>

<style>
  .boxes { display: flex; gap: 4px; }
  .boxes button { min-height: 38px; padding: 4px 16px; border: 0; border-radius: 99px; background: none; color: var(--dim); }
  .boxes button[aria-pressed="true"] { background: var(--wash); color: var(--ink); font-weight: 700; }
  .filters { display: flex; flex-wrap: wrap; gap: 8px; margin: 12px 0 16px; }
  input, select { min-height: 42px; max-width: 100%; padding: 8px 12px; font: inherit; color: var(--ink); background: var(--sheet); border: 1px solid var(--line); border-radius: 10px; }
  input { flex: 1 1 200px; }
  .more { min-height: 42px; margin-top: 8px; padding: 6px 18px; border: 1px solid var(--line); border-radius: 10px; background: none; }
  .status { min-height: 1.6em; font-size: 14px; }
</style>
