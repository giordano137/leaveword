<script lang="ts">
  import Auth from "./auth/Auth.svelte";
  import Confirm from "./components/Confirm.svelte";
  import Sidebar from "./components/Sidebar.svelte";
  import Account from "./pages/Account.svelte";
  import Accounts from "./pages/Accounts.svelte";
  import FormPage from "./pages/FormPage.svelte";
  import Forms from "./pages/Forms.svelte";
  import { admin, onConfirm, type Admin, type FormInfo, type State } from "./lib/admin.ts";
  import { forget } from "./lib/drafts.ts";
  import { view } from "./lib/inbox.svelte.ts";
  import { isStaff } from "./lib/roles.ts";
  import { errorText } from "./lib/errors.ts";
  import { formOf, isAuth, isSection, linkToken, screenFor, screenFromHash, type Screen } from "./lib/screens.ts";
  import { apply, t } from "./lib/settings.svelte.ts";

  // In development there is no server: every screen is drawn from the address,
  // with made-up data. A build drops both imports.
  const preview = import.meta.env.DEV;
  const stand = import.meta.env.DEV ? import("./lib/demo.ts") : null;

  apply();
  let wanted = $state<Screen>(screenFromHash(location.hash));
  let api = $state.raw<Admin>(admin);
  let session = $state.raw<State | null>(null);
  let codes = $state.raw<string[]>([]);
  let unreachable = $state(false);

  // A change that asks for a recent sign-in opens the dialog over the page, and goes on once the person
  // has confirmed. Several of them at once share one question.
  let confirming = $state<((ok: boolean) => void) | null>(null);
  let waiting: Promise<boolean> | undefined;
  onConfirm(() =>
    (waiting ??= new Promise<boolean>((resolve) => {
      confirming = (ok) => {
        confirming = null;
        waiting = undefined;
        resolve(ok);
      };
    })),
  );

  // Whoever signs out leaves no note of theirs behind in the page.
  $effect(() => {
    if (isAuth(screen)) forget();
  });

  const screen = $derived<Screen>(codes.length ? "codes" : preview || !session ? wanted : screenFor(session, wanted));

  // The sidebar names the forms. Loaded again whenever the screen changes, so a new, renamed or
  // deleted form shows. A page that fails to load them says so itself.
  let forms = $state.raw<FormInfo[]>([]);
  let lastForm = $state("");
  let creating = $state(false);
  const open = $derived(formOf(screen));
  const current = $derived(forms.find((f) => f.id === (open?.id ?? lastForm)) ?? forms[0]);
  // What is drawn, not only what the address asks for: the design and settings of a form belong to whoever
  // manages it, the accounts to the staff. The sidebar follows what is shown.
  const part = $derived(open && (open.part === "inbox" || current?.access === "manage") ? open.part : open ? "inbox" : undefined);
  const section = $derived(isSection(screen) && (!screen.startsWith("accounts") || isStaff(session?.account?.role)) ? screen : undefined);

  async function loadForms() {
    try {
      forms = await api.forms();
    } catch {
      forms = [];
    }
  }
  $effect(() => {
    if (!session?.account || isAuth(screen)) return;
    if (open) lastForm = open.id;
    void loadForms();
  });

  async function refresh() {
    try {
      session = await api.state();
      unreachable = false;
    } catch {
      unreachable = true;
    }
  }

  async function start() {
    if (stand) api = (await stand).demo;
    await refresh();
    if (preview) codes = wanted === "codes" ? ((await api.addKey("")) ?? []) : [];
  }
  void start();

  function go(next: Screen) {
    location.hash = next;
  }

  async function done(next: Screen, made?: string[]) {
    // The codes stay in memory until the person confirms having them.
    codes = made ?? [];
    if (preview) return go(next);
    // The file with the codes names the account.
    if (codes.length) session = await api.state().catch(() => session);
    if (!codes.length) {
      // The used token leaves the address, before the screen is chosen anew.
      if (linkToken(wanted)) {
        wanted = "forms";
        history.replaceState(null, "", "#forms");
        next = "forms";
      }
      await refresh();
      go(next);
    }
  }

  async function signOut() {
    await api.signOut().catch(() => {});
    await done("login");
  }
</script>

<svelte:window onhashchange={() => (wanted = screenFromHash(location.hash))} />

{#if unreachable}
  <main class="message">
    <p role="alert">{errorText("offline")}</p>
    <button onclick={refresh}>{t("continue")}</button>
  </main>
{:else if !session}
  <main class="message"><p role="status">{t("loading")}</p></main>
{:else if isAuth(screen)}
  <Auth {screen} {go} {api} {codes} {done} email={session.account?.email ?? ""} minPassword={session.minPassword ?? 12}
    passkey={preview || (Boolean(session.passkey) && typeof PublicKeyCredential !== "undefined")} />
{:else}
  <div class="frame">
    <Sidebar {forms} {current} {part} {section} account={session.account} {go}
      create={() => { creating = true; go("forms"); }} version={session.version} {signOut} />

    <main>
      {#if session.secondFactorOff && !preview}<p class="warning">{t("secondFactorOff")}</p>{/if}
      {#if screen === "account" || screen.startsWith("account/")}
        <Account {api} {signOut} section={screen.slice(8) || "security"} email={session.account?.email ?? ""} />
      {:else if screen.startsWith("accounts") && session.account && isStaff(session.account.role)}
        <Accounts {api} me={session.account.role} invites={screen === "accounts/invitations"} {signOut} />
      {:else if open}
        {#key open.id}
          <FormPage id={open.id} part={open.part} {api} back={() => go("forms")} changed={loadForms} openSettings={() => go(`form/${open.id}/settings`)} {signOut} />
        {/key}
      {:else}
        <Forms {api} staff={isStaff(session.account?.role)} bind:creating open={(id, to) => { view.box = "open"; go(to ? `form/${id}/${to}` : `form/${id}`); }} />
      {/if}
      {#if preview}<p class="dim note">{t("mockData")}</p>{/if}
    </main>
  </div>
{/if}

{#if confirming}
  <Confirm {api} hasKey={session?.account?.hasKey ?? false} finish={confirming} {signOut} />
{:else if preview && location.hash.startsWith("#confirm")}
  <!-- Only in development: the dialog without a server, with #confirm-key or #confirm-password. -->
  <Confirm {api} hasKey={location.hash === "#confirm-key"} finish={() => {}} {signOut} />
{/if}

<style>
  .frame { display: grid; grid-template-columns: 236px minmax(0, 1fr); min-height: 100vh; }
  main { width: 100%; max-width: 808px; margin: 0 auto; padding: 0 24px 80px; }
  /* The inbox fills the window, its two columns scroll on their own. */
  main:has(:global(.inbox)) { display: flex; flex-direction: column; max-width: none; height: 100dvh; padding: 0 12px 0 0; }
  main:has(:global(.inbox)) .note { display: none; }
  /* The design page needs room for the preview. */
  main:has(:global(.studio)) { max-width: 1228px; }
  .note { margin-top: 48px; font-size: 14px; }
  .message { display: grid; place-content: center; justify-items: center; gap: 12px; min-height: 100dvh; padding: 24px; }
  .warning { margin-top: 24px; padding: 10px 14px; border: 1px solid var(--new); border-radius: 12px; font-size: 15px; }
  @media (max-width: 860px) {
    .frame { display: block; }
    main { padding-inline: 16px; }
    main:has(:global(.inbox)) { height: auto; padding: 0 12px 40px; }
  }
</style>
