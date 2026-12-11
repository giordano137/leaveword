<script lang="ts">
  import type { FormInfo, Role } from "../lib/admin.ts";
  import type { FormPart, Screen } from "../lib/screens.ts";
  import { t } from "../lib/settings.svelte.ts";
  import type { Key } from "../lib/text.ts";
  import AccountMenu from "./AccountMenu.svelte";
  import Logo from "./Logo.svelte";

  let { forms, current, part, account, go, create, signOut }: {
    forms: FormInfo[];
    /** The open form, or the one that was open last. */
    current: FormInfo | undefined;
    /** Undefined on a page that belongs to no form. */
    part: FormPart | undefined;
    account: { name: string; email: string; role: Role } | undefined;
    go: (screen: Screen) => void;
    create: () => void;
    signOut: () => void;
  } = $props();

  const parts: [FormPart, Key, string][] = [
    ["inbox", "inbox", "M4 13h4l1.5 3h5L16 13h4M4 13l3-8h10l3 8v6H4z"],
    ["design", "design", "M4 20l1-4L16 5l3 3L8 19z"],
    ["settings", "settingsTab", "M4 8h10M18 8h2M4 16h2M10 16h10M18 8a2 2 0 1 1-4 0 2 2 0 0 1 4 0zM10 16a2 2 0 1 1-4 0 2 2 0 0 1 4 0z"],
  ];
  // Only whoever manages a form sees its design and settings. Hiding is a courtesy, the server refuses others.
  const shown = $derived(current?.access === "manage" ? parts : parts.slice(0, 1));
  let menu: HTMLElement | undefined = $state();

  function pick(screen: Screen) {
    menu?.hidePopover();
    go(screen);
  }
</script>

<div class="side">
  <button class="brand" onclick={() => go("forms")}><Logo />leaveword</button>

  {#if current}
    <button class="switcher" popovertarget="form-menu">
      <span class="tile" aria-hidden="true">{current.name.slice(0, 1).toUpperCase()}</span>
      <span class="id"><strong>{current.name}</strong><small>{t("switchForm")}</small></span>
      <svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true"><path d="M8 10l4-4 4 4M8 14l4 4 4-4" /></svg>
    </button>
    <div id="form-menu" class="menu" popover bind:this={menu}>
      {#each forms as form (form.id)}
        <button aria-current={form.id === current.id ? "true" : undefined} onclick={() => pick(`form/${form.id}`)}>{form.name}</button>
      {/each}
      <hr />
      <button onclick={() => pick("forms")}>{t("allForms")}</button>
      {#if account && account.role !== "member"}
        <button onclick={() => { menu?.hidePopover(); create(); }}>+ {t("newForm")}</button>
      {/if}
    </div>

    <nav aria-label={t("formNav")}>
      {#each shown as [value, label, path] (value)}
        <button aria-current={part === value ? "page" : undefined} onclick={() => go(value === "inbox" ? `form/${current.id}` : `form/${current.id}/${value}`)}>
          <svg viewBox="0 0 24 24" width="17" height="17" aria-hidden="true"><path d={path} /></svg>{t(label)}
        </button>
      {/each}
    </nav>
  {:else}
    <nav aria-label={t("formNav")}><button aria-current="page" onclick={() => go("forms")}>{t("allForms")}</button></nav>
  {/if}

  {#if account}
    <div class="account">
      <AccountMenu account={{ ...account, pendingRequests: 0 }} open={(next) => (next === "signout" ? signOut() : go(next))} />
    </div>
  {/if}
</div>

<style>
  .side { position: sticky; top: 0; display: flex; flex-direction: column; gap: 4px; height: 100dvh; padding: 16px 12px; overflow-y: auto; }
  button { border: 0; background: none; text-align: left; }
  svg { flex: none; fill: none; stroke: currentColor; stroke-width: 1.7; stroke-linecap: round; stroke-linejoin: round; }
  .brand { display: flex; align-items: center; gap: 10px; padding: 0 6px 14px; font-size: 18px; font-weight: 700; letter-spacing: -0.02em; }
  .switcher { display: flex; align-items: center; gap: 9px; width: 100%; margin-bottom: 10px; padding: 8px 9px; border: 1px solid var(--line); border-radius: 12px; background: var(--sheet); box-shadow: var(--near); }
  .switcher:hover { border-color: color-mix(in oklab, var(--petrol) 55%, transparent); }
  .switcher svg { color: var(--dim); }
  .tile { flex: none; display: grid; place-items: center; width: 28px; height: 28px; border-radius: 8px; background: var(--petrol); color: var(--on-petrol); font-size: 13px; font-weight: 700; }
  .id { display: grid; flex: 1; min-width: 0; line-height: 1.3; overflow-wrap: anywhere; }
  .id strong { font-size: 13.5px; }
  .id small { color: var(--dim); font-size: 12.5px; }
  nav { display: grid; gap: 2px; }
  nav button { display: flex; align-items: center; gap: 10px; min-height: 36px; padding: 5px 10px; border-radius: 9px; }
  nav button:hover { background: color-mix(in oklab, var(--sheet) 60%, transparent); }
  nav button[aria-current] { background: var(--sheet); font-weight: 700; box-shadow: var(--near); }
  .account { margin-top: auto; padding-top: 12px; }

  .menu { position: fixed; inset: 132px auto auto 12px; margin: 0; width: min(260px, calc(100vw - 24px)); max-height: calc(100dvh - 148px); padding: 6px; color: var(--ink); background: var(--raised); border: 1px solid var(--line); border-radius: 14px; box-shadow: var(--far); }
  .menu button { display: block; width: 100%; min-height: 40px; padding: 6px 12px; border-radius: 9px; overflow-wrap: anywhere; }
  .menu button:hover { background: var(--wash); }
  .menu button[aria-current] { font-weight: 700; }
  hr { margin: 6px 4px; border: 0; border-top: 1px solid var(--line); }

  /* Narrow: the sidebar is the head of the page. */
  @media (max-width: 860px) {
    .side { position: static; flex-direction: row; flex-wrap: wrap; align-items: center; height: auto; overflow: visible; padding: 12px 16px 0; }
    .brand { flex: 1; padding: 0; }
    .account { order: 1; margin: 0; padding: 0; }
    .switcher { order: 2; margin: 6px 0 0; }
    nav { order: 3; display: flex; width: 100%; overflow-x: auto; padding-block: 4px; }
    .menu { inset: 118px 16px auto 16px; width: auto; }
  }
</style>
