<script lang="ts">
  import type { Role } from "../lib/admin.ts";
  import { setLanguage, setTheme, settings, t, type Theme } from "../lib/settings.svelte.ts";
  import { initials, locales, type Key, type Language } from "../lib/text.ts";

  type Account = { name: string; email: string; role: Role; pendingRequests: number };
  let { account, open }: { account: Account; open: (page: "account" | "accounts" | "signout") => void } = $props();

  const roles: Record<Role, Key> = { admin: "roleAdmin", editor: "roleEditor", viewer: "roleViewer" };
  const themes: [Theme, Key][] = [["system", "themeSystem"], ["light", "themeLight"], ["dark", "themeDark"]];
  const languages = Object.keys(locales) as Language[];
  const waiting = $derived(account.role === "admin" ? account.pendingRequests : 0);
  let menu: HTMLElement;

  function go(page: "account" | "accounts" | "signout") {
    menu.hidePopover();
    open(page);
  }
</script>

<button class="bubble" popovertarget="account-menu" aria-label={waiting ? `${t("accountMenu")}, ${waiting} ${t("waiting")}` : t("accountMenu")}>
  {initials(account.name)}
  {#if waiting}<span class="dot"></span>{/if}
</button>

<!-- The popover element of the browser closes on Escape and on a click outside. -->
<div id="account-menu" class="menu" popover bind:this={menu}>
  <div class="who">
    <strong>{account.name}</strong>
    <span>{account.email}</span>
    <span>{t(roles[account.role])}</span>
  </div>

  <div class="group">
    <button class="item" onclick={() => go("account")}>{t("myAccount")}</button>
    <!-- Managing accounts is not built yet. -->
    {#if account.role === "admin" && import.meta.env.DEV}
      <button class="item" onclick={() => go("accounts")}>
        {t("accounts")}
        {#if waiting}<span class="count">{waiting}<span class="sr"> {t("waiting")}</span></span>{/if}
      </button>
    {/if}
  </div>

  <fieldset class="group">
    <legend>{t("appearance")}</legend>
    <div class="switch">
      {#each themes as [value, label] (value)}
        <button aria-pressed={settings.theme === value} onclick={() => setTheme(value)}>{t(label)}</button>
      {/each}
    </div>
  </fieldset>

  <fieldset class="group">
    <legend>{t("language")}</legend>
    <div class="switch">
      {#each languages as language (language)}
        <button lang={language} aria-pressed={settings.language === language} onclick={() => setLanguage(language)}>
          {locales[language].languageName}
        </button>
      {/each}
    </div>
  </fieldset>

  <div class="group">
    <button class="item" onclick={() => go("signout")}>{t("signOut")}</button>
  </div>
</div>

<style>
  .bubble {
    position: relative;
    width: 42px;
    height: 42px;
    border-radius: 50%;
    border: 1.5px solid color-mix(in oklab, var(--petrol) 55%, transparent);
    background: color-mix(in oklab, var(--petrol) 22%, var(--sheet));
    color: var(--ink);
    font-size: 14px;
    font-weight: 700;
    transition: box-shadow 0.2s, scale 0.15s;
  }
  .bubble:hover { box-shadow: 0 0 0 4px color-mix(in oklab, var(--petrol) 22%, transparent); }
  .bubble:active { scale: 0.96; }
  .dot { position: absolute; top: -1px; right: -1px; width: 11px; height: 11px; border-radius: 50%; background: var(--new); border: 2px solid var(--paper); }

  .menu {
    position: fixed;
    inset: 72px max(16px, 50% - 380px) auto auto;
    margin: 0;
    width: min(300px, calc(100vw - 32px));
    max-height: calc(100dvh - 88px);
    padding: 6px;
    color: var(--ink);
    background: var(--raised);
    border: 1px solid color-mix(in oklab, var(--ink) 20%, transparent);
    border-radius: 18px;
    box-shadow: 0 28px 70px -20px oklch(0 0 0 / 0.65), 0 4px 14px oklch(0 0 0 / 0.2);
    opacity: 0;
    translate: 0 -6px;
    transition: opacity 0.16s, translate 0.16s, display 0.16s allow-discrete, overlay 0.16s allow-discrete;
  }
  .menu:popover-open { opacity: 1; translate: 0 0; }
  @starting-style { .menu:popover-open { opacity: 0; translate: 0 -6px; } }

  .who { display: grid; padding: 10px 12px 12px; overflow-wrap: anywhere; }
  .who span { color: var(--dim); font-size: 14px; }
  .group { margin: 0; padding: 6px 0 0; border: 0; border-top: 1px solid var(--line); min-width: 0; }
  .group + .group { margin-top: 6px; }
  legend { float: left; width: 100%; padding: 2px 12px 6px; font-size: 13px; color: var(--dim); }
  .item { display: flex; align-items: center; justify-content: space-between; width: 100%; min-height: 42px; padding: 6px 12px; text-align: left; border: 0; border-radius: 10px; background: none; }
  .item:hover { background: var(--wash); }
  .count { min-width: 22px; padding: 0 7px; text-align: center; font-size: 13px; font-weight: 700; border-radius: 99px; background: var(--new); color: var(--on-new); }
  .switch { clear: both; display: flex; gap: 4px; padding: 3px; margin: 0 6px 4px; border-radius: 12px; background: var(--paper); }
  .switch button { flex: 1; min-height: 34px; border: 0; border-radius: 9px; background: none; font-size: 14px; color: var(--dim); }
  .switch button[aria-pressed="true"] { background: var(--raised); color: var(--ink); font-weight: 700; box-shadow: 0 0 0 1px var(--line); }
  .sr { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }
</style>
