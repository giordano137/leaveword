<script lang="ts">
  import type { Role } from "../lib/admin.ts";
  import { isStaff } from "../lib/roles.ts";
  import { setLanguage, setShortcuts, setTheme, settings, t, type Theme } from "../lib/settings.svelte.ts";
  import { initials, locales, type Key, type Language } from "../lib/text.ts";

  type Account = { name: string; email: string; role: Role; pendingRequests: number };
  let { account, open }: { account: Account; open: (page: "account" | "accounts" | "signout") => void } = $props();

  const roles: Record<Role, Key> = { owner: "roleOwner", admin: "roleAdmin", member: "roleMember" };
  const themes: [Theme, Key][] = [["system", "themeSystem"], ["light", "themeLight"], ["dark", "themeDark"]];
  const languages = Object.keys(locales) as Language[];
  const waiting = $derived(isStaff(account.role) ? account.pendingRequests : 0);
  let menu: HTMLElement;

  function go(page: "account" | "accounts" | "signout") {
    menu.hidePopover();
    open(page);
  }
</script>

<button class="bubble" popovertarget="account-menu" aria-label={waiting ? `${t("accountMenu")}, ${waiting} ${t("waiting")}` : t("accountMenu")}>
  <span class="avatar" aria-hidden="true">{initials(account.name)}</span>
  <span class="label"><strong>{account.name}</strong><small>{t(roles[account.role])}</small></span>
  <svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true"><path d="M8 10l4-4 4 4M8 14l4 4 4-4" /></svg>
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
    {#if isStaff(account.role)}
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
    <label class="keys"><input type="checkbox" checked={settings.shortcuts} onchange={(e) => setShortcuts(e.currentTarget.checked)} />{t("shortcuts")}</label>
    <p class="keyhelp">{t("shortcutsHelp")}</p>
  </div>

  <div class="group">
    <button class="item" onclick={() => go("signout")}>{t("signOut")}</button>
  </div>
</div>

<style>
  .bubble { position: relative; display: flex; align-items: center; gap: 10px; width: 100%; padding: 9px 10px; text-align: left; border: 1px solid var(--line); border-radius: 12px; background: var(--sheet); box-shadow: var(--near); }
  .bubble:hover { border-color: color-mix(in oklab, var(--petrol) 55%, transparent); }
  .avatar { flex: none; display: grid; place-items: center; width: 34px; height: 34px; border-radius: 10px; background: var(--petrol); color: var(--on-petrol); font-size: 14px; font-weight: 700; }
  .label { display: grid; flex: 1; min-width: 0; line-height: 1.3; }
  .label strong, .label small { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .label small { color: var(--dim); font-size: 12.5px; }
  svg { flex: none; fill: none; stroke: var(--dim); stroke-width: 1.7; stroke-linecap: round; stroke-linejoin: round; }
  .dot { position: absolute; top: -1px; right: -1px; width: 11px; height: 11px; border-radius: 50%; background: var(--new); border: 2px solid var(--paper); }

  .menu {
    position: fixed;
    inset: auto auto 84px 12px;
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
  .keys { display: flex; align-items: center; gap: 8px; margin: 0; padding: 6px 12px 2px; font-size: 15px; font-weight: 400; }
  .keyhelp { margin: 0 12px 6px; font-size: 13px; color: var(--dim); }
  .count { min-width: 22px; padding: 0 7px; text-align: center; font-size: 13px; font-weight: 700; border-radius: 99px; background: var(--new); color: var(--on-new); }
  .switch { clear: both; display: flex; gap: 4px; padding: 3px; margin: 0 6px 4px; border-radius: 12px; background: var(--paper); }
  .switch button { flex: 1; min-height: 34px; border: 0; border-radius: 9px; background: none; font-size: 14px; color: var(--dim); }
  .switch button[aria-pressed="true"] { background: var(--raised); color: var(--ink); font-weight: 700; box-shadow: 0 0 0 1px var(--line); }
  .sr { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }
  @media (max-width: 860px) {
    .bubble { width: auto; padding: 0; border: 0; background: none; box-shadow: none; }
    .label, .bubble > svg { display: none; }
    .menu { inset: 60px 16px auto auto; }
  }
</style>
