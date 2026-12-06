<script lang="ts">
  import type { Admin } from "../lib/admin.ts";
  import { codeOf, errorText } from "../lib/errors.ts";
  import { t } from "../lib/settings.svelte.ts";

  // Shown over the page when a change asks for a recent sign-in. The page behind it stays as it is,
  // and the change is made again once the person has confirmed (lib/admin.ts).
  let { api, hasKey, finish, signOut }: { api: Admin; hasKey: boolean; finish: (ok: boolean) => void; signOut: () => void } = $props();

  // svelte-ignore state_referenced_locally
  let key = $state(hasKey);
  let busy = $state(false);
  let error = $state("");
  let box = $state<HTMLDialogElement>();
  let field = $state<HTMLInputElement>();
  let useButton = $state<HTMLButtonElement>();
  let answered = false;

  $effect(() => {
    if (box && !box.open) box.showModal();
  });
  $effect(() => {
    (key ? useButton : field)?.focus();
  });

  function answer(ok: boolean) {
    if (answered) return;
    answered = true;
    finish(ok);
  }

  async function ask(action: () => Promise<unknown>) {
    busy = true;
    error = "";
    try {
      await action();
      answer(true);
      box?.close();
    } catch (e) {
      const code = codeOf(e);
      // The page may not know yet that the account has a key now, or has none any more.
      if (code === "key_required") key = true;
      if (code === "no_key") key = false;
      if (code === "sign_in_required") {
        answer(false);
        signOut();
        return;
      }
      error = errorText(code);
    }
    busy = false;
  }

  function submit(event: SubmitEvent) {
    event.preventDefault();
    const password = String(new FormData(event.currentTarget as HTMLFormElement).get("password"));
    void ask(() => api.confirmPassword(password));
  }
</script>

<!-- Closing it, with Escape too, leaves the change undone and shows the refusal that follows. -->
<dialog bind:this={box} onclose={() => answer(false)} aria-labelledby="confirm-title">
  <h2 id="confirm-title">{t("confirmTitle")}</h2>
  {#if key}
    <p class="dim">{t("confirmKeyText")}</p>
    <div class="actions">
      <button class="primary" bind:this={useButton} disabled={busy} onclick={() => ask(() => api.confirmKey())}>{t("useKey")}</button>
    </div>
  {:else}
    <p class="dim">{t("confirmPasswordText")}</p>
    <form onsubmit={submit}>
      <label>{t("password")}<input bind:this={field} name="password" type="password" autocomplete="current-password" required /></label>
      <div class="actions">
        <button class="primary" disabled={busy}>{t("confirmButton")}</button>
      </div>
    </form>
  {/if}
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  <div class="more">
    <button class="plain" onclick={() => box?.close()}>{t("cancel")}</button>
    <button class="plain" onclick={() => { answer(false); box?.close(); signOut(); }}>{t("signInAgain")}</button>
  </div>
</dialog>

<style>
  dialog { width: min(440px, calc(100vw - 32px)); padding: 22px; color: var(--ink); background: var(--raised); border: 1px solid var(--line); border-radius: 18px; }
  dialog::backdrop { background: oklch(0 0 0 / 0.55); }
  h2 { margin: 0 0 8px; font-size: 20px; }
  p { margin: 0 0 14px; }
  /* Outside of main, so the rules for the fields of the pages do not reach it. */
  input { display: block; width: 100%; min-height: 42px; margin-top: 5px; padding: 9px 12px; font: inherit; font-weight: 400; color: var(--ink); background: var(--sheet); border: 1px solid var(--line); border-radius: 10px; }
  .actions { display: flex; margin-top: 4px; }
  .actions button { flex: 1; }
  .error { margin: 12px 0 0; color: light-dark(oklch(0.5 0.18 28), oklch(0.78 0.13 28)); }
  .more { display: flex; flex-wrap: wrap; justify-content: flex-end; gap: 8px; margin-top: 16px; }
</style>
