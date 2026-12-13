<script lang="ts">
  import Icon from "../components/Icon.svelte";
  import LightText from "../components/LightText.svelte";
  import Note from "../components/Note.svelte";
  import type { Access, Admin, Item, ItemChange } from "../lib/admin.ts";
    import { pageName } from "../lib/pageName.ts";
  import { settings, t } from "../lib/settings.svelte.ts";
  import type { Key } from "../lib/text.ts";

  let { item, formId, api, access, back, previous, next, changed, move, gone, say, fail }: {
    item: Item; formId: string; api: Admin; access: Access;
    back: () => void; previous: (() => void) | undefined; next: (() => void) | undefined;
    changed: (next: Item) => void; move: (change: ItemChange, text: string) => void; gone: (id: number) => void;
    say: (message: string) => void; fail: (error: unknown) => void;
  } = $props();

  const names: Record<string, Key> = { feedback: "intentFeedback", idea: "intentIdea", wish: "intentWish", question: "intentQuestion" };
  const kind = $derived(names[item.intent] ? t(names[item.intent]!) : item.intent);
  const day = $derived(new Intl.DateTimeFormat(settings.language, { day: "numeric", month: "long", hour: "2-digit", minute: "2-digit" }));
  const long = $derived(item.message.length > 280);
  // Buttons that change something are a courtesy: the server decides.
  const handles = $derived(access !== "read");
  let confirmBox: HTMLDialogElement | undefined = $state();
  let emailBox: HTMLDialogElement | undefined = $state();

  // Without the email address, so it does not wander into other tools by accident.
  async function copy() {
    try {
      await navigator.clipboard.writeText(`${kind}: ${item.page}\n\n${item.message}`);
      say(t("copied"));
    } catch {
      say(t("copyFailed"));
    }
  }

  // The text and the note stay, only the address goes.
  async function removeEmail() {
    emailBox?.close();
    try {
      await api.clearEmail(formId, item.id);
      changed({ ...item, email: "" });
      say(t("emailRemoved"));
    } catch (e) {
      fail(e);
    }
  }

  async function erase() {
    confirmBox?.close();
    try {
      await api.deleteItem(formId, item.id);
      gone(item.id);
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
    <button class="tool" aria-label={t("copyTitle")} title={t("copyTitle")} onclick={copy}><Icon name="copy" size={20} /></button>
    <button class="tool" disabled={!handles} aria-pressed={item.starred} aria-label={t("highlight")} title={t("highlight")} onclick={() => move({ starred: !item.starred }, t("highlight"))}>
      <Icon name="starred" size={20} filled={item.starred} />
    </button>
    {#if handles && !item.spam}
      <button class="tool" aria-label={t("isSpam")} title={t("isSpam")} onclick={() => move({ spam: true }, t("isSpam"))}><Icon name="spam" size={20} /></button>
    {/if}
    {#if access === "manage"}
      <button class="tool danger" aria-label={t("delete")} title={t("delete")} onclick={() => confirmBox?.showModal()}><Icon name="trash" size={20} /></button>
    {/if}
    {#if handles && !item.spam}
      <button class="main" onclick={() => move({ done: !item.done }, t(item.done ? "reopen" : "markDone"))}><Icon name="done" />{t(item.done ? "reopen" : "markDone")}</button>
    {:else if handles}
      <button class="main" onclick={() => move({ spam: false }, t("notSpam"))}>{t("notSpam")}</button>
    {/if}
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
        <dd class="address">
          {#if item.email}
            <a href={`mailto:${encodeURIComponent(item.email).replace("%40", "@")}`}>{item.email}</a>
            {#if access === "manage"}<button class="remove" onclick={() => emailBox?.showModal()}><Icon name="close" size={14} />{t("remove")}</button>{/if}
          {:else}<span class="dim">{t("noEmail")}</span>{/if}
        </dd>
        <dt>{t("received")}</dt><dd>{day.format(new Date(item.createdAt))}</dd>
      </dl>
      {#if handles}
        <Note {item} {formId} {api} {changed} {say} />
      {:else if item.note}
        <p class="dim">{t("note")}</p>
        <LightText source={item.note} />
      {/if}
    </div>
  </div>

  <dialog bind:this={emailBox}>
    <h2>{t("clearEmailQuestion")}</h2>
    <p class="dim">{t("clearEmailText")}</p>
    <div class="actions">
      <span class="space"></span>
      <button onclick={() => emailBox?.close()}>{t("cancel")}</button>
      <button class="primary" onclick={removeEmail}>{t("clearEmail")}</button>
    </div>
  </dialog>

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
  .tool.danger:hover { color: var(--bad); }
  .address { display: flex; align-items: center; flex-wrap: wrap; gap: 4px 10px; }
  .remove { display: inline-flex; align-items: center; gap: 6px; min-height: 30px; padding: 0 10px; border: 1px solid var(--line); border-radius: 8px; background: none; color: var(--dim); font-size: 14px; }
  .remove:hover { color: var(--bad); border-color: color-mix(in oklab, var(--bad) 50%, var(--line)); }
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
