<script lang="ts">
  import Icon, { type IconName } from "../components/Icon.svelte";
  import Menu from "../components/Menu.svelte";
  import type { Admin, Box, Filter, FormInfo, Item, ItemChange } from "../lib/admin.ts";
  import { belongs, moveTo, reverse, shortcut } from "../lib/boxes.ts";
  import { codeOf, errorText } from "../lib/errors.ts";
  import { view } from "../lib/inbox.svelte.ts";
  import { pageName } from "../lib/pageName.ts";
  import { settings, t } from "../lib/settings.svelte.ts";
  import type { Key } from "../lib/text.ts";
  import SubmissionSlip from "./SubmissionSlip.svelte";

  let { form, api, changed, openSettings, signOut }: {
    form: FormInfo; api: Admin; changed: () => void; openSettings: () => void; signOut: () => void;
  } = $props();

  const boxes: Record<string, Key> = { open: "open", done: "doneBox", starred: "starredBox", spam: "spamBox" };
  const intents: [IconName, Key][] = [["feedback", "intentFeedback"], ["idea", "intentIdea"], ["wish", "intentWish"], ["question", "intentQuestion"]];
  const filter = $state({ intent: "", page: "", search: "" });
  const wide = matchMedia("(min-width: 861px)");
  let items = $state<Item[]>([]);
  let pages = $state.raw<string[]>([]);
  let more = $state(false);
  let loading = $state(true);
  let selected = $state<number | null>(null);
  // Narrow screens show the list or one submission.
  let reading = $state(false);
  let status = $state("");
  let error = $state("");
  // Answers can arrive out of order while someone types. Only the newest counts.
  let latest = 0;
  // What can still be taken back, for a few seconds.
  let undo = $state.raw<{ text: string; run: () => void } | null>(null);
  let forget: ReturnType<typeof setTimeout>;
  let search: HTMLInputElement;

  const index = $derived(items.findIndex((s) => s.id === selected));
  const current = $derived(items[index]);
  const filtered = $derived(Boolean(filter.intent || filter.page || filter.search));
  const day = $derived(new Intl.DateTimeFormat(settings.language, { day: "numeric", month: "short" }));
  const isIntent = (value: string): value is IconName => intents.some(([intent]) => intent === value);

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
      const asked: Filter = { box: view.box, ...$state.snapshot(filter) };
      // svelte-ignore state_referenced_locally
      const result = await api.inbox(form.id, asked, after);
      if (request !== latest) return;
      items = after ? [...items, ...result.items] : result.items;
      more = result.more;
      // Beside the list there is room for one, so the first is shown.
      if (!after) selected = wide.matches ? (items[0]?.id ?? null) : null;
    } catch (e) {
      if (request === latest) fail(e);
    }
    loading = false;
  }

  let wait: ReturnType<typeof setTimeout>;
  $effect(() => {
    // Reading each field here makes the effect run again when one changes.
    const typed = filter.search;
    void [view.box, filter.intent, filter.page];
    reading = false;
    // Not a request for every letter.
    clearTimeout(wait);
    wait = setTimeout(() => load(0), typed ? 250 : 0);
    return () => clearTimeout(wait);
  });

  // svelte-ignore state_referenced_locally
  api.pages(form.id).then((list) => (pages = list), () => {});

  function read(item: Item) {
    if (!item.unread) return;
    items = items.map((s) => (s.id === item.id ? { ...s, unread: false } : s));
    api.markRead(form.id, item.id).then(changed, fail);
  }

  // The one shown without having been chosen counts as read after a moment.
  const unread = $derived(current?.unread ? current.id : null);
  $effect(() => {
    if (unread === null || !(wide.matches || reading)) return;
    const timer = setTimeout(() => { const item = items.find((s) => s.id === unread); if (item) read(item); }, 1500);
    return () => clearTimeout(timer);
  });

  function choose(item: Item) {
    selected = item.id;
    reading = true;
    read(item);
  }

  function step(by: number) {
    const next = items[index + by];
    if (next) choose(next);
  }

  const moved: Record<Box, Key> = { open: "reopen", done: "markDone", starred: "starredBox", spam: "isSpam" };

  function offer(text: string, run: () => void) {
    clearTimeout(forget);
    undo = { text, run: () => { undo = null; run(); } };
    forget = setTimeout(() => (undo = null), 6000);
  }

  // Every move goes through here, from a button, a key or a drop.
  async function move(item: Item, change: ItemChange, text: string) {
    // The box and the place may be others by the time the answer is here.
    const box = view.box;
    try {
      const next = { ...(await api.change(form.id, item.id, change)), unread: item.unread };
      changed();
      if (box !== view.box) return;
      if (belongs(next, box)) {
        items = items.map((s) => (s.id === next.id ? next : s));
        return;
      }
      remove(next.id, "");
      offer(text, () => void restore(next, reverse(item, change), box));
    } catch (e) {
      fail(e);
    }
  }

  async function restore(item: Item, back: ItemChange, box: Box) {
    try {
      const next = { ...(await api.change(form.id, item.id, back)), unread: item.unread };
      changed();
      if (box !== view.box || !belongs(next, box)) return;
      // The list is newest first, by ID.
      items = [...items.filter((s) => s.id !== next.id), next].sort((a, b) => b.id - a.id);
      selected = next.id;
    } catch (e) {
      fail(e);
    }
  }

  const may = $derived(form.access !== "read");
  const toggleDone = (item: Item) => move(item, { done: !item.done }, t(item.done ? "reopen" : "markDone"));
  const toggleStar = (item: Item) => move(item, { starred: !item.starred }, t("highlight"));

  $effect(() => {
    view.drop = (box) => {
      const item = items.find((s) => s.id === view.dragged);
      view.dragged = null;
      if (item) void move(item, moveTo[box], t(moved[box]));
    };
    return () => { view.drop = null; view.dragged = null; clearTimeout(forget); };
  });

  function startDrag(event: DragEvent, item: Item) {
    // Only the number: the text of a stranger does not travel to other windows.
    event.dataTransfer!.setData("text/plain", String(item.id));
    event.dataTransfer!.effectAllowed = "move";
    view.dragged = item.id;
  }

  function press(event: KeyboardEvent) {
    if (!settings.shortcuts || event.defaultPrevented || event.metaKey || event.ctrlKey || event.altKey) return;
    const target = event.target as Element;
    // Not while someone types, and not behind an open dialog or menu.
    if (target.closest("input, textarea, select, [contenteditable]") || document.querySelector("dialog[open], :popover-open")) return;
    const wanted = shortcut(event.key);
    if (wanted === "search") search.focus();
    else if (wanted === "next") step(1);
    else if (wanted === "previous") step(-1);
    else if (wanted === "done" && may && current && !current.spam) void toggleDone(current);
    else if (wanted === "star" && may && current) void toggleStar(current);
    else return;
    event.preventDefault();
  }

  function remove(id: number, message: string) {
    const at = items.findIndex((s) => s.id === id);
    if (selected === id) selected = (items[at + 1] ?? items[at - 1])?.id ?? null;
    items = items.filter((s) => s.id !== id);
    if (!wide.matches) reading = false;
    status = message;
  }
</script>

<svelte:window onkeydown={press} />

<div class="inbox" class:reading={reading && current}>
  <section class="list" aria-label={t(boxes[view.box]!)}>
    <h1>{t(boxes[view.box]!)}</h1>
    <div class="tools">
      <input bind:this={search} type="search" placeholder={t("search")} aria-label={t("search")} maxlength="200" bind:value={filter.search} />
      <Menu id="filter-menu" label={t("filter")}>
        {#snippet button()}
          <Icon name={isIntent(filter.intent) ? filter.intent : "filter"} />
          {#if filter.intent || filter.page}<span class="on"></span>{/if}
        {/snippet}
        {#snippet children(close)}
          <button aria-pressed={!filter.intent} onclick={() => { filter.intent = ""; close(); }}><Icon name="filter" />{t("allKinds")}</button>
          {#each intents as [intent, label] (intent)}
            <button aria-pressed={filter.intent === intent} onclick={() => { filter.intent = intent; close(); }}><Icon name={intent} />{t(label)}</button>
          {/each}
          {#if pages.length > 1}
            <hr />
            <button aria-pressed={!filter.page} onclick={() => { filter.page = ""; close(); }}>{t("allPages")}</button>
            {#each pages as page (page)}
              <button aria-pressed={filter.page === page} onclick={() => { filter.page = page; close(); }}>{pageName(page, t("homePage"))}</button>
            {/each}
          {/if}
        {/snippet}
      </Menu>
    </div>

    {#if view.box === "spam"}<p class="dim hint">{t("spamHint")}</p>{/if}
    {#if error}<p role="alert">{error}</p>{/if}

    <ul>
      {#each items as item (item.id)}
        <li>
          <!-- Not a button element: Firefox does not drag those. -->
          <div class="row" role="button" tabindex="0" class:unread={item.unread} class:dragged={view.dragged === item.id}
            aria-current={item.id === selected ? "true" : undefined} draggable={may} onclick={() => choose(item)}
            onkeydown={(e) => { if (e.key === "Enter" || e.key === " ") { e.preventDefault(); choose(item); } }}
            ondragstart={(e) => startDrag(e, item)} ondragend={() => (view.dragged = null)}>
            <span class="line">
              {#if isIntent(item.intent)}<span class="kind"><Icon name={item.intent} size={15} /></span>{/if}
              <span class="page">{pageName(item.page, t("homePage"))}</span>
              {#if item.starred}<Icon name="starred" size={14} filled /><span class="sr">{t("starredBox")}</span>{/if}
              <span class="when">{day.format(new Date(item.createdAt))}</span>
            </span>
            <!-- What a sender wrote is always shown as text, never as HTML. -->
            <span class="message">{item.message}</span>
            {#if item.unread}<span class="sr">{t("unread")}</span>{/if}
          </div>
        </li>
      {/each}
    </ul>
    {#if !items.length && !loading && !error}<p class="dim">{t("empty")}</p>{/if}
    {#if loading}<p class="dim">{t("loading")}</p>{/if}
    {#if more && !loading}
      <button class="more" onclick={() => load(items[items.length - 1]?.id ?? 0)}>{t("more")}</button>
    {/if}
    <p class="status dim" role="status">{status}</p>
    <!-- Always there, so that what appears in it is announced. -->
    <div role="status">
      {#if undo}<div class="toast">{undo.text}<button onclick={undo.run}>{t("undo")}</button></div>{/if}
    </div>
  </section>

  <div class="detail">
    {#if current}
      {#key current.id}
        <SubmissionSlip
          item={current}
          formId={form.id}
          {api}
          access={form.access}
          back={() => (reading = false)}
          previous={index > 0 ? () => step(-1) : undefined}
          next={index < items.length - 1 ? () => step(1) : undefined}
          changed={(next) => (items = items.map((s) => (s.id === next.id ? next : s)))}
          move={(change, text) => move(current, change, text)}
          gone={() => { remove(current.id, ""); changed(); }}
          say={(message) => (status = message)}
          {fail}
        />
      {/key}
    {:else if !loading && !items.length && !error}
      <div class="nothing">
        <svg viewBox="0 0 120 96" width="120" height="96" aria-hidden="true">
          <path class="behind" d="M24 14h44l14 14v54H24z" /><path class="front" d="M36 10h40l16 16v60H36z" /><path class="fold" d="M76 10l16 16H76z" /><path class="lines" d="M48 44h32M48 56h32M48 68h18" />
        </svg>
        <h2>{t("empty")}</h2>
        <!-- Only where nothing was ever sent: the next step is to put the form somewhere. -->
        {#if view.box === "open" && !filtered && !form.latest && form.access === "manage"}
          <div class="actions">
            {#if form.page && form.pageUrl}<a class="primary" href={form.pageUrl} target="_blank" rel="noopener">{t("openPage")}</a>{/if}
            <button onclick={openSettings}>{t("embed")}</button>
          </div>
        {/if}
      </div>
    {/if}
  </div>
</div>

<style>
  .inbox { flex: 1; display: grid; grid-template-columns: minmax(250px, 370px) minmax(0, 1fr); gap: 4px; min-height: 0; }
  .list { margin: 12px 0; padding: 4px 8px 12px; overflow-y: auto; background: var(--paper-near); border: 1px solid var(--line); border-radius: 14px; box-shadow: var(--far); }
  h1 { margin: 8px 6px 10px; font-size: 18px; letter-spacing: -0.01em; }
  .tools { display: flex; gap: 6px; margin-bottom: 8px; }
  .tools input { flex: 1; min-width: 0; }
  .on { width: 7px; height: 7px; border-radius: 50%; background: var(--petrol); }
  .hint { margin: 0 6px 8px; font-size: 14px; }
  ul { margin: 0; padding: 0; list-style: none; }
  .row { cursor: pointer; user-select: none; -webkit-user-select: none; position: relative; display: block; width: 100%; padding: 10px 12px 10px 24px; text-align: left; border: 0; border-radius: 10px; background: none; }
  .row:hover { background: var(--wash); }
  .row[aria-current] { background: var(--raised); box-shadow: var(--near); }
  .row.unread::before { content: ""; position: absolute; left: 9px; top: 18px; width: 8px; height: 8px; border-radius: 50%; background: var(--new); }
  .row:focus-visible { outline-offset: -3px; }
  .row[draggable="true"] { -webkit-user-drag: element; }
  .row.dragged { opacity: 0.45; }
  .toast { position: fixed; z-index: 3; left: 50%; bottom: 20px; translate: -50% 0; display: flex; align-items: center; gap: 16px; padding: 9px 16px; white-space: nowrap; border-radius: 10px; background: var(--ink); color: var(--paper-near); box-shadow: var(--far); }
  .toast button { padding: 4px 6px; border: 0; border-radius: 6px; background: none; color: inherit; font-weight: 700; text-decoration: underline; }
  .line { display: flex; align-items: center; gap: 8px; color: var(--dim); font-size: 12.500px; }
  .kind { display: inline-flex; color: var(--petrol); }
  .page { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .when { margin-left: auto; white-space: nowrap; }
  .message { display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 2; line-clamp: 2; margin-top: 2px; overflow: hidden; overflow-wrap: anywhere; line-height: 1.45; }
  .unread .message { font-weight: 700; }
  .sr { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }
  .more { min-height: 42px; margin: 8px 6px 0; padding: 6px 18px; border: 1px solid var(--line); border-radius: 10px; background: none; }
  .status { min-height: 1.6em; margin: 8px 6px 0; font-size: 14px; }
  .detail { display: flex; flex-direction: column; min-width: 0; min-height: 0; }
  .nothing { flex: 1; display: grid; place-content: center; justify-items: center; padding: 24px; text-align: center; }
  .nothing svg { filter: drop-shadow(0 12px 14px var(--shade)); }
  .behind { fill: var(--wash); transform: rotate(-7deg); transform-origin: 52px 50px; }
  .front { fill: var(--sheet); stroke: var(--petrol); stroke-width: 2; stroke-linejoin: round; }
  .fold { fill: var(--new); }
  .lines { stroke: var(--petrol); stroke-width: 3; stroke-linecap: round; opacity: 0.4; }
  .nothing h2 { margin: 16px 0 14px; font-size: 18px; }
  .actions { display: flex; flex-wrap: wrap; gap: 8px; justify-content: center; }
  .actions :is(a, button) { display: inline-flex; align-items: center; min-height: 42px; padding: 6px 18px; border: 1px solid var(--line); border-radius: 10px; background: var(--sheet); color: var(--ink); text-decoration: none; }
  .actions .primary { border-color: var(--petrol); background: var(--petrol); color: var(--on-petrol); font-weight: 700; }
  @media (max-width: 1100px) and (min-width: 861px) { .inbox { grid-template-columns: 270px minmax(0, 1fr); } }
  @media (max-width: 860px) {
    .inbox { display: block; }
    .list { overflow: visible; margin-top: 8px; }
    .inbox:not(.reading) .detail { min-height: 0; }
    .inbox:not(.reading) .detail :global(article), .inbox.reading .list { display: none; }
    .inbox:not(.reading) .nothing { display: none; }
  }
</style>
