<script lang="ts">
  import type { Access, Admin, Box, Filter, Item } from "../lib/admin.ts";
  import { codeOf, errorText } from "../lib/errors.ts";
  import { pageName } from "../lib/pageName.ts";
  import { t } from "../lib/settings.svelte.ts";
  import type { Key } from "../lib/text.ts";
  import SubmissionSlip from "./SubmissionSlip.svelte";

  let { formId, api, access, signOut }: { formId: string; api: Admin; access: Access; signOut: () => void } = $props();

  const boxes: [Box, Key][] = [["open", "open"], ["done", "doneBox"], ["starred", "starredBox"], ["spam", "spamBox"]];
  const intents: [string, Key][] = [["", "allKinds"], ["feedback", "intentFeedback"], ["idea", "intentIdea"], ["wish", "intentWish"], ["question", "intentQuestion"]];
  const filter = $state<Filter>({ box: "open", intent: "", page: "", search: "" });
  let items = $state<Item[]>([]);
  let pages = $state.raw<string[]>([]);
  let more = $state(false);
  let loading = $state(true);
  let opened = $state<number | null>(null);
  let status = $state("");
  let error = $state("");
  // Answers can arrive out of order while someone types. Only the newest counts.
  let latest = 0;

  function fail(e: unknown) {
    const code = codeOf(e);
    if (code === "sign_in_required") return signOut();
    error = errorText(code);
  }

  async function load(after: number) {
    const request = ++latest;
    loading = true;
    error = "";
    try {
      const result = await api.inbox(formId, $state.snapshot(filter), after);
      if (request !== latest) return;
      items = after ? [...items, ...result.items] : result.items;
      more = result.more;
    } catch (e) {
      if (request === latest) fail(e);
    }
    loading = false;
  }

  let wait: ReturnType<typeof setTimeout>;
  $effect(() => {
    // Reading each field here makes the effect run again when one changes.
    const typed = filter.search;
    void [filter.box, filter.intent, filter.page];
    opened = null;
    // Not a request for every letter.
    clearTimeout(wait);
    wait = setTimeout(() => load(0), typed ? 250 : 0);
    return () => clearTimeout(wait);
  });

  // svelte-ignore state_referenced_locally
  api.pages(formId).then((list) => (pages = list), () => {});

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
  <input type="search" placeholder={t("search")} aria-label={t("search")} maxlength="200" bind:value={filter.search} />
  {#if pages.length > 1}
    <select aria-label={t("allPages")} bind:value={filter.page}>
      <option value="">{t("allPages")}</option>
      {#each pages as page (page)}<option value={page}>{pageName(page, t("homePage"))}</option>{/each}
    </select>
  {/if}
</div>
<div class="kinds">
  {#each intents as [value, label] (value)}
    <button aria-pressed={filter.intent === value} onclick={() => (filter.intent = value)}>{t(label)}</button>
  {/each}
</div>

{#if filter.box === "spam"}<p class="dim hint">{t("spamHint")}</p>{/if}
{#if error}<p role="alert">{error}</p>{/if}

{#each items as item (item.id)}
  <SubmissionSlip
    {item}
    {formId}
    {api}
    {access}
    open={opened === item.id}
    toggle={() => (opened = opened === item.id ? null : item.id)}
    changed={(next) => (filter.box === "starred" && !next.starred ? remove(next.id, "") : (items = items.map((s) => (s.id === next.id ? next : s))))}
    gone={(message) => remove(item.id, message)}
    say={(message) => (status = message)}
    {fail}
  />
{:else}
  {#if !loading && !error}<p class="dim">{t("empty")}</p>{/if}
{/each}

{#if loading}<p class="dim">{t("loading")}</p>{/if}
{#if more && !loading}
  <button class="more" onclick={() => load(items[items.length - 1]?.id ?? 0)}>{t("more")}</button>
{/if}
<p class="status dim" role="status">{status}</p>

<style>
  .boxes { display: flex; gap: 4px; }
  .boxes button { min-height: 38px; padding: 4px 16px; border: 0; border-radius: 99px; background: none; color: var(--dim); }
  .boxes button[aria-pressed="true"] { background: var(--wash); color: var(--ink); font-weight: 700; }
  .kinds { display: flex; flex-wrap: wrap; gap: 6px; margin-bottom: 16px; }
  .kinds button { min-height: 34px; padding: 3px 13px; font-size: 14px; color: var(--dim); background: none; border: 1px solid var(--line); border-radius: 99px; }
  .kinds button[aria-pressed="true"] { color: var(--on-petrol); background: var(--petrol); border-color: var(--petrol); font-weight: 700; }
  .hint { font-size: 14px; }
  .filters { display: flex; flex-wrap: wrap; gap: 8px; margin: 12px 0 10px; }
  select { appearance: none; padding-inline-end: 34px !important; background-image: linear-gradient(45deg, transparent 50%, currentColor 50%), linear-gradient(135deg, currentColor 50%, transparent 50%) !important; background-position: calc(100% - 17px) 55%, calc(100% - 12px) 55% !important; background-size: 5px 5px !important; background-repeat: no-repeat !important; }
  input, select { min-height: 42px; max-width: 100%; padding: 8px 12px; font: inherit; color: var(--ink); background: var(--sheet); border: 1px solid var(--line); border-radius: 10px; }
  input { flex: 1 1 200px; }
  .more { min-height: 42px; margin-top: 8px; padding: 6px 18px; border: 1px solid var(--line); border-radius: 10px; background: none; }
  .status { min-height: 1.6em; font-size: 14px; }
</style>
