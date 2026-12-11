<script lang="ts">
  import { onDestroy } from "svelte";
  import type { Admin, Item } from "../lib/admin.ts";
  import { keep, recall } from "../lib/drafts.ts";
  import { codeOf, errorText } from "../lib/errors.ts";
  import { t } from "../lib/settings.svelte.ts";
  import LightText from "./LightText.svelte";

  // The note of one submission. The component lives as long as that submission is shown.
  let { item, formId, api, changed, say }: {
    item: Item; formId: string; api: Admin; changed: (next: Item) => void; say: (message: string) => void;
  } = $props();

  // Kept, because the last save may run after the component is gone.
  // svelte-ignore state_referenced_locally
  const id = item.id;
  // svelte-ignore state_referenced_locally
  const report = changed;
  // svelte-ignore state_referenced_locally
  const tell = say;
  // What could not be saved last time comes back into the field, and is tried again.
  // svelte-ignore state_referenced_locally
  const lost = recall(formId, id);
  // svelte-ignore state_referenced_locally
  let text = $state(lost ?? item.note);
  // svelte-ignore state_referenced_locally
  let saved = $state(item.note);
  // svelte-ignore state_referenced_locally
  let version = item.noteVersion;
  // A note that is there is read first, an empty one is written. One that was not saved is shown.
  // svelte-ignore state_referenced_locally
  let writing = $state(!item.note || lost !== undefined);
  let error = $state("");
  let wrote = $state(false);

  // One save after the other, each with the version the one before returned.
  let queue: Promise<void> = Promise.resolve();
  function save() {
    queue = queue.then(async () => {
      const sent = text;
      if (sent === saved) return;
      // Kept before the request, so that a tab that dies in between does not matter either.
      keep(formId, id, sent);
      try {
        const next = await api.change(formId, id, { note: sent, noteVersion: version });
        version = next.noteVersion;
        saved = sent;
        keep(formId, id, null);
        wrote = true;
        error = "";
        report(next);
      } catch (e) {
        // The typed text stays in the field. If the note is already closed, the parent says it.
        error = errorText(codeOf(e));
        keep(formId, id, sent);
        tell(`${t("noteNotSaved")} ${error}`);
      }
    });
  }

  // A moment after typing stops, and at once when the field is left.
  $effect(() => {
    if (text === saved) return;
    const wait = setTimeout(save, 1000);
    return () => clearTimeout(wait);
  });

  // Leaving the field does not always happen before another submission is shown.
  onDestroy(save);

  // Closing the tab would lose what is not saved yet: the browser asks first.
  function leaving(event: BeforeUnloadEvent) {
    if (text !== saved) event.preventDefault();
  }
</script>

<svelte:window onbeforeunload={leaving} />

<div class="note">
  <div class="head">
    <label for="note">{t("note")}</label>
    <span class="state" role="status">{text !== saved ? t("unsaved") : wrote ? "✓ " + t("saved") : ""}</span>
    <div class="switch">
      <button type="button" aria-pressed={writing} onclick={() => (writing = true)}>{t("write")}</button>
      <button type="button" aria-pressed={!writing} onclick={() => { save(); writing = false; }}>{t("preview")}</button>
    </div>
  </div>
  {#if writing}
    <textarea id="note" bind:value={text} maxlength="5000" onblur={save}></textarea>
  {:else}
    <div class="shown">
      {#if text.trim()}<LightText source={text} />{:else}<p class="dim">{t("noNote")}</p>{/if}
    </div>
  {/if}
  {#if error}<p role="alert">{error}</p>{/if}
</div>

<style>
  .head { display: flex; flex-wrap: wrap; align-items: center; gap: 6px 12px; margin-bottom: 8px; }
  label { margin: 0; font-size: 13px; color: var(--dim); }
  .state { flex: 1; font-size: 13px; color: var(--dim); text-align: right; }
  .switch { display: flex; gap: 2px; padding: 3px; border-radius: 10px; background: var(--paper); }
  button { min-height: 28px; padding: 1px 11px; font-size: 13px; color: var(--dim); border: 0; border-radius: 8px; background: none; }
  button[aria-pressed="true"] { color: var(--ink); background: var(--raised); font-weight: 700; box-shadow: var(--near); }
  textarea { width: 100%; min-height: 110px; resize: vertical; }
  .shown { min-height: 110px; padding: 10px 13px; border: 1px solid var(--line); border-radius: 10px; overflow-wrap: anywhere; }
  .shown :global(:last-child) { margin-bottom: 0; }
</style>
