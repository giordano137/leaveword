<script lang="ts">
  import { deleteSubmission, updateSubmission, type Intent, type Submission } from "../lib/api.ts";
  import { settings, t } from "../lib/settings.svelte.ts";
  import LightText from "../components/LightText.svelte";
  import type { Key } from "../lib/text.ts";

  let { item, origin, open, toggle, unstarred, gone, say }: {
    item: Submission; origin: string; open: boolean;
    toggle: () => void; unstarred: () => void; gone: (message: string) => void; say: (message: string) => void;
  } = $props();

  const names: Record<Intent, Key> = { feedback: "intentFeedback", idea: "intentIdea", wish: "intentWish", question: "intentQuestion" };
  const day = $derived(new Intl.DateTimeFormat(settings.language, { day: "numeric", month: "long", hour: "2-digit", minute: "2-digit" }));
  const long = $derived(item.message.length > 280);
  let confirmBox: HTMLDialogElement | undefined = $state();

  function press() {
    toggle();
    if (item.unread) {
      item.unread = false;
      updateSubmission(item.id, { unread: false });
    }
  }

  async function star() {
    item.starred = !item.starred;
    await updateSubmission(item.id, { starred: item.starred });
    if (!item.starred) unstarred();
  }

  async function change(values: { done?: boolean; spam?: boolean }, message: string) {
    await updateSubmission(item.id, values);
    gone(message);
  }

  // Without the email address, so it does not wander into other tools by accident.
  async function copy() {
    try {
      await navigator.clipboard.writeText(`${t(names[item.intent])}: ${origin}${item.page}\n\n${item.message}`);
      say(t("copied"));
    } catch {
      say(t("copyFailed"));
    }
  }

  async function erase() {
    confirmBox?.close();
    await deleteSubmission(item.id);
    gone("");
  }
</script>

<article class="slip" class:unread={item.unread} class:starred={item.starred} class:open>
  <!-- A button of its own beside the head: buttons must not be nested. -->
  <button class="star" aria-pressed={item.starred} aria-label={t("highlight")} title={t("highlight")} onclick={star}>
    <svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true"><path d="M12 3.2l2.7 5.5 6 .9-4.35 4.2 1 6L12 17l-5.35 2.8 1-6L3.3 9.6l6-.9z" /></svg>
  </button>
  <button class="head" aria-expanded={open} onclick={press}>
    <!-- What a sender wrote is always shown as text, never as HTML. -->
    {#if !open}<span class="message">{item.message}</span>{/if}
    <span class="meta dim">
      {#if item.unread}<span class="badge">{t("unread")}</span>{/if}
      <span>{t(names[item.intent])}</span>
      <span>{item.page}</span>
      <span>{day.format(item.createdAt)}</span>
      {#if item.email}<span>{t("canReply")}</span>{/if}
    </span>
  </button>

  {#if open}
    <div class="body">
      <div class="full" class:long><LightText source={item.message} /></div>
      <dl>
        <dt>{t("role")}</dt><dd>{item.role || t("noRole")}</dd>
        <dt>{t("email")}</dt>
        <dd>{#if item.email}<a href={`mailto:${encodeURIComponent(item.email).replace("%40", "@")}`}>{item.email}</a>{:else}<span class="dim">{t("noEmail")}</span>{/if}</dd>
        <dt>{t("page")}</dt><dd>{origin}{item.page}</dd>
      </dl>
      <textarea placeholder={t("note")} aria-label={t("note")} value={item.note}
        onchange={(e) => { item.note = e.currentTarget.value; updateSubmission(item.id, { note: item.note }); }}></textarea>
      <div class="actions">
        {#if !item.spam}
          <button class="primary" onclick={() => change({ done: !item.done }, t(item.done ? "reopen" : "markDone"))}>{t(item.done ? "reopen" : "markDone")}</button>
        {/if}
        <button onclick={copy}>{t("copy")}</button>
        {#if long}<button class="quiet" onclick={toggle}>{t("collapse")}</button>{/if}
        <span class="space"></span>
        <button class="quiet" onclick={() => change({ spam: !item.spam }, t(item.spam ? "notSpam" : "isSpam"))}>{t(item.spam ? "notSpam" : "isSpam")}</button>
        <button class="quiet" onclick={() => confirmBox?.showModal()}>{t("delete")}</button>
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
  {/if}
</article>

<style>
  article { margin-bottom: 10px; transition: translate 0.2s; }
  article:not(.open):hover { translate: 0 -2px; }
  article.unread { box-shadow: inset 5px 0 var(--new); }
  article.open { margin-block: 18px; }
  /* Starred: warm ground and a filled star, so it is not told by colour alone. */
  article.starred { background: color-mix(in oklab, var(--new) 13%, var(--sheet)); box-shadow: inset 0 0 0 1.5px color-mix(in oklab, var(--new) 70%, transparent); }
  article.starred.unread { box-shadow: inset 5px 0 var(--new), inset 0 0 0 1.5px color-mix(in oklab, var(--new) 70%, transparent); }
  .star { position: absolute; top: 24px; right: 12px; z-index: 1; display: grid; place-items: center; width: 40px; height: 40px; padding: 0; border: 0; border-radius: 10px; background: none; color: var(--dim); }
  .star:hover { background: var(--wash); }
  .star svg { fill: none; stroke: currentColor; stroke-width: 1.6; stroke-linejoin: round; }
  .star[aria-pressed="true"] svg { fill: var(--new); stroke: color-mix(in oklab, var(--new), black 30%); }
  .head { display: block; width: 100%; padding: 18px 64px 18px 28px; border: 0; background: none; text-align: left; }
  .head:focus-visible { outline-offset: -4px; }
  .message { display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 2; line-clamp: 2; overflow: hidden; overflow-wrap: anywhere; font-size: 17px; }
  .unread .message { font-weight: 700; }
  .full { overflow-wrap: anywhere; font-size: 22px; line-height: 1.45; margin-bottom: 14px; }
  /* Long texts are for reading, not for a headline. */
  .full.long { max-width: 68ch; font-size: 17px; line-height: 1.7; }
  .meta { display: flex; flex-wrap: wrap; gap: 4px 16px; align-items: center; margin-top: 8px; font-size: 14px; }
  .body { padding: 0 28px 22px; animation: rise 0.25s ease both; }
  @keyframes rise { from { opacity: 0; translate: 0 8px; } }
  dl { display: grid; grid-template-columns: 80px minmax(0, 1fr); gap: 6px 14px; margin: 0 0 18px; overflow-wrap: anywhere; }
  dt { color: var(--dim); }
  dd { margin: 0; }
  a { color: var(--petrol); }
  textarea { width: 100%; min-height: 72px; margin-bottom: 12px; padding: 10px 12px; font: inherit; color: var(--ink); background: var(--paper); border: 1px solid var(--line); border-radius: 10px; resize: vertical; }
  .actions { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; }
  .actions button { min-height: 40px; padding: 6px 16px; border: 1px solid var(--line); border-radius: 10px; background: none; }
  .actions button:hover { background: var(--wash); }
  .actions .primary { border-color: var(--petrol); background: var(--petrol); color: var(--on-petrol); font-weight: 700; }
  .actions .primary:hover { filter: brightness(1.08); background: var(--petrol); }
  .actions .quiet { border-color: transparent; color: var(--dim); }
  .space { flex: 1; }
  dialog { width: min(400px, calc(100vw - 32px)); padding: 22px; color: var(--ink); background: var(--raised); border: 1px solid var(--line); border-radius: 18px; }
  dialog::backdrop { background: oklch(0 0 0 / 0.55); }
  h2 { margin: 0 0 6px; font-size: 19px; }
</style>
