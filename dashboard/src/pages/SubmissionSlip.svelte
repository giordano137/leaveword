<script lang="ts">
  import Icon from "../components/Icon.svelte";
  import LightText from "../components/LightText.svelte";
  import Menu from "../components/Menu.svelte";
  import type { Access, Admin, Item, ItemChange } from "../lib/admin.ts";
  import { codeOf, errorText } from "../lib/errors.ts";
  import { pageName } from "../lib/pageName.ts";
  import { settings, t } from "../lib/settings.svelte.ts";
  import type { Key } from "../lib/text.ts";

  let { item, formId, api, access, back, previous, next, changed, gone, say, fail }: {
    item: Item; formId: string; api: Admin; access: Access;
    back: () => void; previous: (() => void) | undefined; next: (() => void) | undefined;
    changed: (next: Item) => void; gone: (message: string) => void;
    say: (message: string) => void; fail: (error: unknown) => void;
  } = $props();

  const names: Record<string, Key> = { feedback: "intentFeedback", idea: "intentIdea", wish: "intentWish", question: "intentQuestion" };
  const kind = $derived(names[item.intent] ? t(names[item.intent]!) : item.intent);
  const day = $derived(new Intl.DateTimeFormat(settings.language, { day: "numeric", month: "long", hour: "2-digit", minute: "2-digit" }));
  const long = $derived(item.message.length > 280);
  // Buttons that change something are a courtesy: the server decides.
  const handles = $derived(access !== "read");
  let confirmBox: HTMLDialogElement | undefined = $state();
  let noteError = $state("");

  async function apply(change: ItemChange): Promise<boolean> {
    try {
      const next = await api.change(formId, item.id, change);
      // It may just have been marked read.
      changed({ ...next, unread: item.unread });
      return true;
    } catch (e) {
      fail(e);
      return false;
    }
  }

  async function move(change: ItemChange, message: string) {
    try {
      await api.change(formId, item.id, change);
      gone(message);
    } catch (e) {
      fail(e);
    }
  }

  async function saveNote(field: HTMLTextAreaElement) {
    noteError = "";
    try {
      changed(await api.change(formId, item.id, { note: field.value, noteVersion: item.noteVersion }));
      say(t("saved"));
    } catch (e) {
      // The typed text stays in the field.
      noteError = errorText(codeOf(e));
    }
  }

  // Without the email address, so it does not wander into other tools by accident.
  async function copy() {
    try {
      await navigator.clipboard.writeText(`${kind}: ${item.page}\n\n${item.message}`);
      say(t("copied"));
    } catch {
      say(t("copyFailed"));
    }
  }

  async function erase() {
    confirmBox?.close();
    try {
      await api.deleteItem(formId, item.id);
      gone("");
    } catch (e) {
      fail(e);
    }
  }
</script>

<article>
  <div class="bar">
    <button class="tool back" aria-label={t("back")} onclick={back}><Icon name="back" /></button>
    <button class="tool" aria-label={t("previous")} title={t("previous")} disabled={!previous} onclick={previous}><Icon name="up" /></button>
    <button class="tool" aria-label={t("next")} title={t("next")} disabled={!next} onclick={next}><Icon name="down" /></button>
    <span class="space"></span>
    <button class="tool" disabled={!handles} aria-pressed={item.starred} aria-label={t("highlight")} title={t("highlight")} onclick={() => apply({ starred: !item.starred })}>
      <Icon name="starred" size={20} filled={item.starred} />
    </button>
    {#if handles && !item.spam}
      <button class="main" onclick={() => move({ done: !item.done }, t(item.done ? "reopen" : "markDone"))}><Icon name="done" />{t(item.done ? "reopen" : "markDone")}</button>
    {:else if handles}
      <button class="main" onclick={() => move({ spam: false }, t("notSpam"))}>{t("notSpam")}</button>
    {/if}
    <Menu id="submission-menu" label={t("moreActions")}>
      {#snippet button()}<Icon name="more" size={20} />{/snippet}
      {#snippet children(close)}
        <button onclick={() => { close(); void copy(); }}>{t("copy")}</button>
        {#if handles && !item.spam}<button onclick={() => { close(); void move({ spam: true }, t("isSpam")); }}>{t("isSpam")}</button>{/if}
        {#if access === "manage"}<button onclick={() => { close(); confirmBox?.showModal(); }}>{t("delete")}</button>{/if}
      {/snippet}
    </Menu>
  </div>

  <div class="read">
    <div class="sheet" class:fresh={item.unread}>
      <div class="full" class:long><LightText source={item.message} /></div>
      <dl>
        <dt>{t("kind")}</dt><dd>{kind}</dd>
        <dt>{t("status")}</dt>
        <dd><span class="badge" class:plain={!item.unread}>{t(item.spam ? "spamBox" : item.done ? "doneBox" : item.unread ? "unread" : "open")}</span></dd>
        <dt>{t("page")}</dt><dd>{item.page}</dd>
        <dt>{t("role")}</dt><dd>{item.role || t("noRole")}</dd>
        <dt>{t("email")}</dt>
        <dd>{#if item.email}<a href={`mailto:${encodeURIComponent(item.email).replace("%40", "@")}`}>{item.email}</a>{:else}<span class="dim">{t("noEmail")}</span>{/if}</dd>
        <dt>{t("received")}</dt><dd>{day.format(new Date(item.createdAt))}</dd>
      </dl>
      {#if handles}
        <label class="note">{t("note")}<textarea value={item.note} maxlength="5000" onchange={(e) => saveNote(e.currentTarget)}></textarea></label>
        {#if noteError}<p role="alert">{noteError}</p>{/if}
      {:else if item.note}
        <p class="dim">{t("note")}: {item.note}</p>
      {/if}
    </div>
  </div>

  <dialog bind:this={confirmBox}>
    <h2>{t("deleteQuestion")}</h2>
    <p class="dim">{t("deleteText")}</p>
    <div class="actions">
      <span class="space"></span>
      <!-- First in order, so it has the focus when the dialog opens. -->
      <button onclick={() => confirmBox?.close()}>{t("cancel")}</button>
      <button class="primary" onclick={erase}>{t("delete")}</button>
    </div>
  </dialog>
</article>

<style>
  article { flex: 1; display: flex; flex-direction: column; min-height: 0; }
  .bar, .read > .sheet { width: calc(100% - 48px); max-width: 700px; margin-inline: auto; }
  .bar { display: flex; align-items: center; gap: 4px; min-height: 62px; }
  .space { flex: 1; }
  .tool { display: inline-grid; place-items: center; width: 38px; height: 38px; padding: 0; border: 0; border-radius: 9px; background: none; color: var(--dim); }
  .tool:hover:not(:disabled) { background: var(--wash); color: var(--ink); }
  .back { display: none; }
  .main { display: inline-flex; align-items: center; gap: 7px; min-height: 38px; padding: 0 14px; border: 1px solid var(--line); border-radius: 10px; background: var(--raised); box-shadow: var(--near); }
  .read { flex: 1; display: flex; flex-direction: column; align-items: center; padding: 6px 0 40px; overflow-y: auto; }
  /* The shadow follows the folded corner, so it is a filter and not a box-shadow. */
  .sheet { position: relative; isolation: isolate; display: flex; flex-direction: column; flex-shrink: 0; padding: 40px 44px 32px; filter: drop-shadow(0 2px 3px var(--shade)) drop-shadow(0 16px 24px var(--shade)); }
  .sheet::before { content: ""; position: absolute; inset: 0; z-index: -1; background: var(--raised); border-radius: 10px; clip-path: polygon(0 0, calc(100% - 34px) 0, 100% 34px, 100% 100%, 0 100%); }
  /* The corner is yellow while the submission is new. */
  .sheet::after { content: ""; position: absolute; top: 0; right: 0; width: 34px; height: 34px; background: color-mix(in oklab, var(--petrol) 24%, var(--raised)); border-bottom-left-radius: 6px; clip-path: polygon(0 0, 100% 100%, 0 100%); }
  .sheet.fresh::after { background: var(--new); }
  .full { margin-bottom: 24px; overflow-wrap: anywhere; font-size: 22px; line-height: 1.45; }
  /* Long texts are for reading, not for a headline. */
  .full.long { max-width: 68ch; font-size: 17px; line-height: 1.7; }
  dl { display: grid; grid-template-columns: 96px minmax(0, 1fr); gap: 8px 14px; margin: 0 0 24px; padding: 16px 0; border-block: 1px solid var(--line); overflow-wrap: anywhere; }
  dt { color: var(--dim); }
  dd { margin: 0; }
  .badge.plain { background: var(--wash); color: var(--ink); }
  a { color: var(--petrol); }
  .note { margin: 0; color: var(--dim); font-size: 13px; }
  .note textarea { width: 100%; min-height: 90px; margin-top: 6px; resize: vertical; }
  .actions { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; }
  .actions button { min-height: 40px; padding: 6px 16px; border: 1px solid var(--line); border-radius: 10px; background: none; }
  .actions .primary { border-color: var(--petrol); background: var(--petrol); color: var(--on-petrol); font-weight: 700; }
  dialog { width: min(400px, calc(100vw - 32px)); padding: 22px; color: var(--ink); background: var(--raised); border: 1px solid var(--line); border-radius: 18px; }
  dialog::backdrop { background: oklch(0 0 0 / 0.55); }
  h2 { margin: 0 0 6px; font-size: 19px; }
  @media (max-width: 860px) {
    .back { display: inline-grid; }
    .bar, .read > .sheet { width: calc(100% - 8px); }
    .read { overflow: visible; }
    .sheet { padding: 28px 20px 24px; }
    dl { grid-template-columns: 80px minmax(0, 1fr); }
    .full { font-size: 19px; }
  }
</style>
