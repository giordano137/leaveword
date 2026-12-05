<script lang="ts">
  import Auth from "./auth/Auth.svelte";
  import AccountMenu from "./components/AccountMenu.svelte";
  import Logo from "./components/Logo.svelte";
  import FormPage from "./pages/FormPage.svelte";
  import Forms from "./pages/Forms.svelte";
  import { currentAccount } from "./lib/api.ts";
  import { isAuth, screenFromHash, type Screen } from "./lib/screens.ts";
  import { apply, t } from "./lib/settings.svelte.ts";

  apply();
  const account = currentAccount();
  let screen = $state<Screen>(screenFromHash(location.hash));

  function go(next: Screen) {
    location.hash = next;
  }
</script>

<svelte:window onhashchange={() => (screen = screenFromHash(location.hash))} />

{#if isAuth(screen)}
  <Auth {screen} {go} />
{:else}
  <header>
    <button class="brand" onclick={() => go("forms")}><Logo />quietform</button>
    {#await account then who}
      <AccountMenu account={who} open={(next) => go(next === "signout" ? "login" : next)} />
    {/await}
  </header>

  <main>
    {#if screen === "forms"}
      <Forms open={(id) => go(`form/${id}`)} />
    {:else if screen === "account" || screen === "accounts"}
      <h1>{t(screen === "account" ? "myAccount" : "accounts")}</h1>
      <p class="dim">{t("comingSoon")}</p>
    {:else}
      {#key screen}<FormPage id={screen.slice(5)} back={() => go("forms")} />{/key}
    {/if}
    <p class="note dim">{t("mockData")}</p>
  </main>
{/if}

<style>
  header, header + main { max-width: 760px; margin: 0 auto; padding-inline: 24px; }
  header { display: flex; justify-content: space-between; align-items: center; padding-top: 20px; }
  .brand { display: flex; align-items: center; gap: 10px; padding: 0; border: 0; border-radius: 8px; background: none; font-size: 19px; font-weight: 700; letter-spacing: -0.02em; }
  header + main .note { font-size: 14px; margin-top: 48px; }
  header + main { padding-bottom: 80px; }
</style>
