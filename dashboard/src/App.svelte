<script lang="ts">
  import AccountMenu from "./components/AccountMenu.svelte";
  import Logo from "./components/Logo.svelte";
  import { currentAccount } from "./lib/api.ts";
  import { apply, t } from "./lib/settings.svelte.ts";

  apply();
  const account = currentAccount();
  let page = $state<"forms" | "account" | "accounts" | "signout">("forms");
  const titles = { forms: "forms", account: "myAccount", accounts: "accounts", signout: "signOut" } as const;
</script>

<header>
  <button class="brand" onclick={() => (page = "forms")}><Logo />quietform</button>
  {#await account then who}
    <AccountMenu account={who} open={(next) => (page = next)} />
  {/await}
</header>

<main>
  <h1>{t(titles[page])}</h1>
  <p>{t("comingSoon")}</p>
  <p class="note">{t("mockData")}</p>
</main>

<style>
  header, main { max-width: 760px; margin: 0 auto; padding-inline: 24px; }
  header { display: flex; justify-content: space-between; align-items: center; padding-top: 20px; }
  .brand { display: flex; align-items: center; gap: 10px; padding: 0; border: 0; border-radius: 8px; background: none; font-size: 19px; font-weight: 700; letter-spacing: -0.02em; }
  h1 { margin: 44px 0 6px; font-size: 34px; letter-spacing: -0.03em; line-height: 1.15; }
  p { color: var(--dim); }
  .note { font-size: 14px; margin-top: 40px; }
</style>
