<script lang="ts">
  import Codes from "../components/Codes.svelte";
  import { Failed, type Admin, type KeyInfo, type SessionInfo } from "../lib/admin.ts";
  import { errorText } from "../lib/errors.ts";
  import { settings, t } from "../lib/settings.svelte.ts";

  let { api, email, signOut }: { api: Admin; email: string; signOut: () => void } = $props();

  let keys = $state<KeyInfo[]>([]);
  let alone = $state(false);
  let codesLeft = $state(0);
  let codes = $state<string[]>([]);
  let sessions = $state<SessionInfo[]>([]);
  let error = $state("");
  let again = $state(false);
  let busy = $state(false);

  const day = (iso: string) => new Intl.DateTimeFormat(settings.language, { dateStyle: "medium", timeStyle: "short" }).format(new Date(iso));

  async function load() {
    const [k, s, st] = await Promise.all([api.keys(), api.sessions(), api.state()]);
    [keys, codesLeft, sessions, alone] = [k.keys, k.recoveryCodesLeft, s, st.account?.passkeyLogin === true];
  }

  async function run(action: () => Promise<unknown>) {
    busy = true;
    error = "";
    again = false;
    try {
      const result = await action();
      if (Array.isArray(result)) codes = result;
      await load();
    } catch (e) {
      const code = e instanceof Failed ? e.code : "internal";
      if (code === "sign_in_required") return signOut();
      again = code === "sign_in_again";
      error = errorText(code);
    }
    busy = false;
  }
  void run(async () => {});

  let note = $state("");
  function changePassword(event: SubmitEvent) {
    event.preventDefault();
    const form = event.currentTarget as HTMLFormElement;
    const data = new FormData(form);
    note = "";
    if (data.get("password") !== data.get("repeat")) {
      error = t("passwordsDiffer");
      return;
    }
    void run(async () => {
      await api.changePassword(String(data.get("current")), String(data.get("password")));
      form.reset();
      note = t("passwordChanged");
    });
  }

  function add(event: SubmitEvent) {
    event.preventDefault();
    const form = event.currentTarget as HTMLFormElement;
    const name = String(new FormData(form).get("keyName") ?? "");
    void run(async () => {
      const made = await api.addKey(name);
      form.reset();
      return made;
    });
  }
</script>

<h1>{t("myAccount")}</h1>

{#if error}
  <p class="error" role="alert">{error}</p>
  {#if again}<button onclick={signOut}>{t("signInAgain")}</button>{/if}
{/if}

<section>
  <h2>{t("keys")}</h2>
  <ul>
    {#each keys as key (key.id)}
      <li>
        <span><strong>{key.name}</strong><small>{key.used ? `${t("lastUsed")} ${day(key.used)}` : `${t("added")} ${day(key.created)}`}</small></span>
        <button disabled={busy} onclick={() => run(() => api.deleteKey(key.id))} aria-label={`${t("remove")}: ${key.name}`}>{t("remove")}</button>
      </li>
    {:else}
      <li class="dim">{t("noKeys")}</li>
    {/each}
  </ul>
  <form onsubmit={add}>
    <label>{t("keyName")}<input name="keyName" required maxlength="60" /></label>
    <button disabled={busy}>{t("addAKey")}</button>
  </form>
  {#if codes.length}
    <p>{t("codesText")}</p>
    <Codes {codes} {email} />
  {/if}
  {#if keys.length}
    <label class="check">
      <input type="checkbox" checked={alone} disabled={busy} onchange={(e) => run(() => api.setPasskeyLogin(e.currentTarget.checked))} />
      {t("passkeyAlone")}
    </label>
    <p class="dim hint">{t("passkeyAloneHelp")}</p>
    <p class="dim">{codesLeft} {t("codesLeft")}</p>
    <button disabled={busy} onclick={() => run(api.newCodes)}>{t("newCodes")}</button>
  {/if}
</section>

<section>
  <h2>{t("password")}</h2>
  <form onsubmit={changePassword}>
    <label>{t("currentPassword")}<input name="current" type="password" required autocomplete="current-password" /></label>
    <label>{t("newPasswordLabel")}<input name="password" type="password" required maxlength="256" autocomplete="new-password" /></label>
    <label>{t("repeatPassword")}<input name="repeat" type="password" required autocomplete="new-password" /></label>
    <button disabled={busy}>{t("changePassword")}</button>
  </form>
  {#if note}<p class="dim" role="status">{note}</p>{/if}
</section>

<section>
  <h2>{t("devices")}</h2>
  <ul>
    {#each sessions as session (session.id)}
      <li>
        <span><strong>{session.device || t("unknownDevice")}</strong><small>{session.current ? t("thisDevice") : `${t("lastUsed")} ${day(session.lastSeen)}`}</small></span>
        {#if !session.current}<button disabled={busy} onclick={() => run(() => api.endSession(session.id))}>{t("endSession")}</button>{/if}
      </li>
    {/each}
  </ul>
  {#if sessions.length > 1}<button disabled={busy} onclick={() => run(api.endOtherSessions)}>{t("endOthers")}</button>{/if}
</section>

<style>
  h1 { margin-block: 28px 8px; }
  section { margin-block-start: 28px; padding: 20px 22px; background: var(--sheet); border: 1px solid var(--line); border-radius: 16px; }
  h2 { margin: 0 0 8px; font-size: 18px; }
  ul { margin: 0 0 14px; padding: 0; list-style: none; }
  li { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 10px 0; border-bottom: 1px solid var(--line); overflow-wrap: anywhere; }
  li span { display: grid; }
  small { color: var(--dim); font-size: 14px; }
  form { display: flex; flex-wrap: wrap; align-items: end; gap: 10px; margin-bottom: 14px; }
  label { display: grid; gap: 4px; flex: 1 1 220px; font-size: 14px; font-weight: 600; }
  input { min-height: 40px; padding: 8px 10px; font: inherit; color: var(--ink); background: var(--paper); border: 1px solid var(--line); border-radius: 10px; }
  button { min-height: 40px; padding: 6px 14px; border: 1px solid var(--line); border-radius: 10px; background: var(--raised); }
  button:disabled { cursor: progress; opacity: 0.65; }
  label.check { display: flex; flex: none; align-items: center; gap: 8px; margin-block: 14px 4px; font-size: 15px; }
  label.check input { min-height: 0; }
  .hint { margin: 0 0 14px; font-size: 14px; }
  .error { padding: 10px 12px; border: 1px solid var(--new); border-radius: 10px; }
</style>
