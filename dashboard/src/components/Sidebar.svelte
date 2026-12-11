<script lang="ts">
  import type { Box, FormInfo, Role } from "../lib/admin.ts";
  import { view } from "../lib/inbox.svelte.ts";
  import type { FormPart, Screen, Section } from "../lib/screens.ts";
  import { t } from "../lib/settings.svelte.ts";
  import type { Key } from "../lib/text.ts";
  import AccountMenu from "./AccountMenu.svelte";
  import Icon, { type IconName } from "./Icon.svelte";
  import Logo from "./Logo.svelte";

  let { forms, current, part, section, account, version, go, create, signOut }: {
    version: string | undefined;
    /** Set on the settings of oneself or of the accounts: the sidebar is their outline then. */
    section: Section | undefined;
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

  const boxes: [Box, Key, IconName][] = [["open", "open", "open"], ["done", "doneBox", "done"], ["starred", "starredBox", "starred"], ["spam", "spamBox", "spam"]];
  const own: [Section, Key, IconName][] = [["account", "keys", "key"], ["account/password", "password", "lock"], ["account/devices", "devices", "device"], ["account/look", "appearance", "sun"]];
  const admin: [Section, Key, IconName][] = [["accounts", "accounts", "people"], ["accounts/invitations", "invitations", "mail"]];
  // Only whoever manages a form sees its design and settings. Hiding is a courtesy, the server refuses others.
  const manage = $derived(current?.access === "manage");

  function show(box: Box) {
    view.box = box;
    go(`form/${current!.id}`);
  }
  let menu: HTMLElement | undefined = $state();

  // The box a dragged submission is over.
  let over = $state<Box | null>(null);
  const takes = (box: Box) => view.dragged !== null && view.drop !== null && box !== view.box;

  function drag(event: DragEvent, box: Box) {
    if (!takes(box)) return;
    event.preventDefault();
    over = box;
  }

  function drop(event: DragEvent, box: Box) {
    over = null;
    if (!takes(box)) return;
    event.preventDefault();
    view.drop!(box);
  }

  function pick(screen: Screen) {
    view.box = "open";
    menu?.hidePopover();
    go(screen);
  }
</script>

<div class="side">
  <button class="brand" onclick={() => go("forms")}><Logo />leaveword</button>

  {#if section}
    <nav aria-label={t("settingsTab")}>
      <button onclick={() => go(current ? `form/${current.id}` : "forms")}><Icon name="back" />{t(current ? "backToInbox" : "allForms")}</button>
      {#each [["myAccount", own], ["administration", admin]] as const as [heading, list] (heading)}
        {#if heading === "myAccount" || (account && account.role !== "member")}
          <h2>{t(heading)}</h2>
          {#each list as [target, label, icon] (target)}
            <button aria-current={section === target ? "page" : undefined} onclick={() => go(target)}><Icon name={icon} />{t(label)}</button>
          {/each}
        {/if}
      {/each}
    </nav>
  {:else if current}
    <button class="switcher" popovertarget="form-menu">
      <span class="tile" aria-hidden="true">{current.name.slice(0, 1).toUpperCase()}</span>
      <span class="id"><strong>{current.name}</strong><small>{t("switchForm")}</small></span>
      <span class="chevron"><Icon name="choose" size={16} /></span>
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
      {#each boxes as [box, label, icon] (box)}
        <button aria-current={part === "inbox" && view.box === box ? "page" : undefined} onclick={() => show(box)}
          class:target={takes(box)} class:over={over === box && view.dragged !== null}
          ondragover={(e) => drag(e, box)} ondragleave={() => (over = null)} ondrop={(e) => drop(e, box)}>
          <Icon name={icon} />{t(label)}
          {#if box === "open" && current.open}<span class="n">{current.open}</span>{/if}
        </button>
      {/each}
      {#if manage}
        <hr />
        <button aria-current={part === "design" ? "page" : undefined} onclick={() => go(`form/${current.id}/design`)}><Icon name="design" />{t("design")}</button>
        <button aria-current={part === "settings" ? "page" : undefined} onclick={() => go(`form/${current.id}/settings`)}><Icon name="settings" />{t("settingsTab")}</button>
      {/if}
    </nav>
  {:else}
    <nav aria-label={t("formNav")}><button aria-current="page" onclick={() => go("forms")}>{t("allForms")}</button></nav>
  {/if}

  {#if account}
    <div class="account">
      <AccountMenu account={{ ...account, pendingRequests: 0 }} open={(next) => (next === "signout" ? signOut() : go(next))} />
    </div>
  {/if}
  {#if version}<p class="version">leaveword {version}</p>{/if}
</div>

<style>
  .side { position: sticky; top: 0; display: flex; flex-direction: column; gap: 4px; height: 100dvh; padding: 16px 12px; overflow-y: auto; }
  button { border: 0; background: none; text-align: left; }
  .brand { display: flex; align-items: center; gap: 10px; padding: 0 6px 14px; font-size: 18px; font-weight: 700; letter-spacing: -0.02em; }
  .switcher { display: flex; align-items: center; gap: 9px; width: 100%; margin-bottom: 10px; padding: 8px 9px; border: 1px solid var(--line); border-radius: 12px; background: var(--sheet); box-shadow: var(--near); }
  .switcher:hover { border-color: color-mix(in oklab, var(--petrol) 55%, transparent); }
  .chevron { display: inline-flex; color: var(--dim); }
  .n { margin-left: auto; color: var(--dim); font-size: 12.500px; font-weight: 400; }
  .version { margin: 8px 6px 0; color: var(--dim); font-size: 12.500px; }
  .tile { flex: none; display: grid; place-items: center; width: 28px; height: 28px; border-radius: 8px; background: var(--petrol); color: var(--on-petrol); font-size: 13px; font-weight: 700; }
  .id { display: grid; flex: 1; min-width: 0; line-height: 1.3; overflow-wrap: anywhere; }
  .id strong { font-size: 13.5px; }
  .id small { color: var(--dim); font-size: 12.5px; }
  nav { display: grid; gap: 2px; }
  h2 { margin: 16px 10px 4px; font-size: 12.500px; font-weight: 600; color: var(--dim); }
  nav button { display: flex; align-items: center; gap: 10px; min-height: 36px; padding: 5px 10px; border-radius: 9px; }
  nav button:hover { background: color-mix(in oklab, var(--sheet) 60%, transparent); }
  nav button.target { outline: 1.5px dashed color-mix(in oklab, var(--petrol) 60%, transparent); outline-offset: -2px; }
  nav button.over { background: var(--wash); outline-style: solid; outline-color: var(--petrol); }
  /* So that leaving a child of the button does not count as leaving the button. */
  nav button > :global(*) { pointer-events: none; }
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
    .version, nav hr, h2 { display: none; }
    nav button { flex: none; white-space: nowrap; }
    .switcher { order: 2; margin: 6px 0 0; }
    nav { order: 3; display: flex; width: 100%; overflow-x: auto; padding-block: 4px; }
    .menu { inset: 118px 16px auto 16px; width: auto; }
  }
</style>
