<script lang="ts">
  import Auth from "./auth/Auth.svelte";
  import AccountMenu from "./components/AccountMenu.svelte";
  import Confirm from "./components/Confirm.svelte";
  import Logo from "./components/Logo.svelte";
  import Account from "./pages/Account.svelte";
  import Accounts from "./pages/Accounts.svelte";
  import FormPage from "./pages/FormPage.svelte";
  import Forms from "./pages/Forms.svelte";
  import { admin, onConfirm, type Admin, type State } from "./lib/admin.ts";
  import { isStaff } from "./lib/roles.ts";
  import { errorText } from "./lib/errors.ts";
  import { isAuth, linkToken, screenFor, screenFromHash, type Screen } from "./lib/screens.ts";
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

  const screen = $derived<Screen>(codes.length ? "codes" : preview || !session ? wanted : screenFor(session, wanted));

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
  <header>
    <button class="brand" onclick={() => go("forms")}><Logo />leaveword</button>
    {#if session.account}
      <AccountMenu account={{ ...session.account, pendingRequests: 0 }} open={(next) => (next === "signout" ? signOut() : go(next))} />
    {/if}
  </header>

  <main>
    {#if session.secondFactorOff && !preview}<p class="warning">{t("secondFactorOff")}</p>{/if}
    {#if screen === "account"}
      <Account {api} {signOut} email={session.account?.email ?? ""} />
    {:else if screen === "accounts" && session.account && isStaff(session.account.role)}
      <Accounts {api} me={session.account.role} {signOut} />
    {:else if screen.startsWith("form/")}
      {#key screen}
        <FormPage id={screen.slice(5)} {api} back={() => go("forms")} {signOut} />
      {/key}
    {:else}
      <Forms {api} staff={isStaff(session.account?.role)} open={(id) => go(`form/${id}`)} />
    {/if}
    {#if preview}<p class="dim note">{t("mockData")}</p>{/if}
    {#if session.version}<p class="dim note version">leaveword {session.version}</p>{/if}
  </main>
{/if}

{#if confirming}
  <Confirm {api} hasKey={session?.account?.hasKey ?? false} finish={confirming} {signOut} />
{:else if preview && location.hash.startsWith("#confirm")}
  <!-- Only in development: the dialog without a server, with #confirm-key or #confirm-password. -->
  <Confirm {api} hasKey={location.hash === "#confirm-key"} finish={() => {}} {signOut} />
{/if}

<style>
  header, header + main { max-width: 760px; margin: 0 auto; padding-inline: 24px; }
  header { display: flex; justify-content: space-between; align-items: center; padding-top: 20px; }
  .brand { display: flex; align-items: center; gap: 10px; padding: 0; border: 0; border-radius: 8px; background: none; font-size: 19px; font-weight: 700; letter-spacing: -0.02em; }
  header + main { padding-bottom: 80px; }
  .note { margin-top: 48px; font-size: 14px; }
  .version { margin-top: 28px; font-size: 13px; }
  .message { display: grid; place-content: center; justify-items: center; gap: 12px; min-height: 100dvh; padding: 24px; }
  .warning { margin-top: 24px; padding: 10px 14px; border: 1px solid var(--new); border-radius: 12px; font-size: 15px; }
</style>
