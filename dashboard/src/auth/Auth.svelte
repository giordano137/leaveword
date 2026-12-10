<script lang="ts">
  import Codes from "../components/Codes.svelte";
  import Logo from "../components/Logo.svelte";
  import { Failed, type Admin, type LinkInfo } from "../lib/admin.ts";
  import { errorText } from "../lib/errors.ts";
  import { linkToken, type AuthScreen, type Screen } from "../lib/screens.ts";
  import { t } from "../lib/settings.svelte.ts";
  import type { Key } from "../lib/text.ts";

  let { screen, go, api, minPassword, codes, email, passkey, done }: {
    screen: AuthScreen | `invite/${string}`;
    go: (next: Screen) => void;
    api: Admin;
    minPassword: number;
    codes: string[];
    /** Of the account that is signed in, if known. */
    email: string;
    /** A key can sign in on its own: the server has keys, and this browser can use them. */
    passkey: boolean;
    /** The server was asked: draw what follows. "next" is for the preview without a server. */
    done: (next: Screen, codes?: string[]) => void;
  } = $props();

  let busy = $state(false);
  let error = $state("");
  // A message belongs to the screen it appeared on, except for a run-out sign-in.
  let shown = "";
  $effect(() => {
    if (screen !== shown && shown && screen !== "login") error = "";
    shown = screen;
  });

  /** `refused` replaces the message for a key that was not accepted. */
  async function run(next: Screen, action: () => Promise<unknown>, refused?: Key) {
    busy = true;
    error = "";
    try {
      const result = await action();
      done(next, Array.isArray(result) ? result : undefined);
    } catch (e) {
      const code = e instanceof Failed ? e.code : "internal";
      error = refused && code === "key_not_accepted" ? t(refused) : errorText(code);
      // The step after the password lasts a few minutes only.
      if (code === "sign_in_required") done("login");
    }
    busy = false;
  }

  function submit(next: Screen, action: (field: (name: string) => string) => Promise<unknown>) {
    return (event: SubmitEvent) => {
      event.preventDefault();
      const data = new FormData(event.currentTarget as HTMLFormElement);
      void run(next, () => action((name) => String(data.get(name) ?? "")));
    };
  }

  const token = $derived(linkToken(screen));
  let link = $state.raw<LinkInfo | null>(null);
  const length = $derived(link?.minPassword ?? minPassword);
  $effect(() => {
    link = null;
    if (token) {
      api.link(token).then((l) => (link = l), (e) => (error = errorText(e instanceof Failed ? e.code : "internal")));
    }
  });

  // A typing mistake in a new password would only show at the next sign-in.
  function same(event: Event) {
    const form = (event.currentTarget as HTMLInputElement).form!;
    const first = form.elements.namedItem("password") as HTMLInputElement;
    const second = form.elements.namedItem("repeat") as HTMLInputElement;
    second.setCustomValidity(second.value && second.value !== first.value ? t("passwordsDiffer") : "");
  }

  function glow(event: PointerEvent) {
    const area = event.currentTarget as HTMLElement;
    const box = area.getBoundingClientRect();
    area.style.setProperty("--x", `${event.clientX - box.left}px`);
    area.style.setProperty("--y", `${event.clientY - box.top}px`);
  }
</script>

{#snippet newPassword()}
  <label>{t("newPasswordMin").replace("{n}", String(length))}
    <input name="password" type="password" required minlength={length} maxlength="256" autocomplete="new-password" oninput={same} />
  </label>
  <label>{t("repeatPassword")}
    <input name="repeat" type="password" required autocomplete="new-password" oninput={same} />
  </label>
{/snippet}

{#snippet problem()}
  {#if error}<p class="error" role="alert">{error}</p>{/if}
{/snippet}

<!-- The pointer glow is decoration only. -->
<main class="auth" onpointermove={glow}>
  <div class="brand"><Logo light />leaveword</div>

  <section class="stage" aria-hidden="true">
    <p class="headline">{t("headline")}</p>
    <div class="slips">
      <div>{t("slip1")}</div>
      <div>{t("slip2")}</div>
      <div>{t("slip3")}</div>
    </div>
  </section>

  {#key screen}
    <div class="card">
      {#if screen === "login"}
        <h1>{t("signIn")}</h1>
        {@render problem()}
        <form onsubmit={submit("key", (f) => api.signIn(f("email"), f("password")))}>
          <label>{t("email")}<input name="email" type="email" required autocomplete="username" /></label>
          <label>{t("password")}<input name="password" type="password" required autocomplete="current-password" /></label>
          <button class="primary" disabled={busy}>{t("continue")}</button>
        </form>
        {#if passkey}
          <div class="or" role="separator"><span>{t("or")}</span></div>
          <button type="button" class="second" disabled={busy} onclick={() => run("forms", () => api.passkeySignIn(), "passkeyRefused")}>{t("signInWithPasskey")}</button>
          <p class="hint">{t("passkeyHint")}</p>
        {/if}
      {:else if screen === "setup"}
        <h1>{t("setupTitle")}</h1>
        <p>{t("setupText")}</p>
        {@render problem()}
        <form onsubmit={submit("addkey", (f) => api.setup(f("token"), f("name"), f("email"), f("password")))}>
          <label>{t("token")}<input name="token" type="password" required autocomplete="off" /></label>
          <label>{t("name")}<input name="name" required maxlength="80" autocomplete="name" /></label>
          <label>{t("email")}<input name="email" type="email" required autocomplete="username" /></label>
          {@render newPassword()}
          <button class="primary" disabled={busy}>{t("createAdmin")}</button>
        </form>
      {:else if token || screen === "invite"}
        <h1>{t(link?.purpose === "reset" ? "resetTitle" : "inviteTitle")}</h1>
        {@render problem()}
        {#if link}
          <p>{t(link.purpose === "reset" ? "resetText" : "inviteText")}</p>
          <form onsubmit={submit("addkey", (f) => api.acceptLink(token, f("password")))}>
            <!-- So that password managers know which account this is. -->
            <label>{t("email")}<input name="email" type="email" value={link.email} readonly autocomplete="username" /></label>
            {@render newPassword()}
            <button class="primary" disabled={busy}>{t("continue")}</button>
          </form>
        {:else if error}
          <button class="link" onclick={() => go("login")}>{t("signIn")}</button>
        {/if}
      {:else if screen === "key"}
        <h1>{t("keyTitle")}</h1>
        <p>{t("keyText")}</p>
        {@render problem()}
        <button class="primary" disabled={busy} onclick={() => run("forms", api.useKey)}>{t("useKey")}</button>
        <button class="link" onclick={() => go("recover")}>{t("noKey")}</button>
        <button class="link" onclick={() => run("login", api.signOut)}>{t("signOut")}</button>
      {:else if screen === "recover"}
        <h1>{t("recoverTitle")}</h1>
        <p>{t("recoverText")}</p>
        {@render problem()}
        <!-- To the account page on purpose: there the lost key can be removed. -->
        <form onsubmit={submit("account", (f) => api.recover(f("code")))}>
          <label>{t("recoveryCode")}<input name="code" required autocomplete="off" spellcheck="false" /></label>
          <button class="primary" disabled={busy}>{t("signIn")}</button>
        </form>
        <button class="link" onclick={() => go("key")}>{t("back")}</button>
      {:else if screen === "addkey"}
        <h1>{t("addKeyTitle")}</h1>
        <p>{t("addKeyText")}</p>
        {@render problem()}
        <form onsubmit={submit("codes", (f) => api.addKey(f("keyName")))}>
          <label>{t("keyName")}<input name="keyName" required maxlength="60" /></label>
          <button class="primary" disabled={busy}>{t("registerKey")}</button>
        </form>
        <button class="link" onclick={() => run("login", api.signOut)}>{t("signOut")}</button>
      {:else if screen === "codes"}
        <h1>{t("codesTitle")}</h1>
        <p>{t("codesText")}</p>
        <Codes {codes} {email} />
        <form onsubmit={submit("forms", async () => {})}>
          <label class="check"><input type="checkbox" required />{t("codesSaved")}</label>
          <button class="primary">{t("done")}</button>
        </form>
      {:else}
        <h1>{t("pendingTitle")}</h1>
        <p role="status">{t("pendingText")}</p>
        <button class="second" onclick={() => go("login")}>{t("signOut")}</button>
      {/if}
    </div>
  {/key}
</main>

<style>
  /* Always dark. The colours are fixed values, the dark side of each pair in app.css. Orion
     resolved light-dark() with the light side here although color-scheme says dark: dark text
     on a dark background. Nothing is left to resolve this way. */
  .auth {
    color-scheme: dark;
    --paper: oklch(0.19 0.022 225);
    --sheet: oklch(0.24 0.024 225);
    --ink: oklch(0.94 0.01 215);
    --dim: oklch(0.74 0.022 215);
    --raised: oklch(0.285 0.028 222);
    --line: oklch(0.36 0.028 222);
    --petrol: oklch(0.8 0.1 195);
    --on-petrol: oklch(0.2 0.04 220);
    --wash: oklch(0.3 0.042 210);
    position: relative;
    isolation: isolate;
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
    gap: 48px;
    align-content: center;
    align-items: center;
    min-height: 100dvh;
    padding: clamp(64px, 10dvh, 96px) max(32px, 50% - 560px) clamp(24px, 6dvh, 96px);
    color: var(--ink);
    background:
      radial-gradient(75% 90% at 12% -5%, oklch(0.52 0.105 192 / 0.75), transparent 70%),
      radial-gradient(55% 65% at 0% 105%, oklch(0.6 0.11 85 / 0.28), transparent 70%),
      radial-gradient(60% 80% at 100% 60%, oklch(0.45 0.085 235 / 0.35), transparent 70%),
      linear-gradient(105deg, oklch(0.3 0.06 212), oklch(0.22 0.035 225) 55%, oklch(0.18 0.025 235));
  }
  .auth::before, .auth::after { content: ""; position: absolute; inset: 0; z-index: -1; pointer-events: none; }
  .auth::before {
    background: radial-gradient(oklch(1 0 0 / 0.11) 1px, transparent 1.5px) 0 0 / 22px 22px;
    mask-image: radial-gradient(90% 100% at 20% 10%, black, transparent 80%);
  }
  .auth::after { background: radial-gradient(340px at var(--x, 65%) var(--y, 25%), oklch(0.85 0.1 195 / 0.13), transparent 70%); }

  .brand { position: absolute; top: 32px; left: 36px; display: flex; align-items: center; gap: 10px; font-size: 19px; font-weight: 700; }
  .headline { max-width: 15ch; margin: 0 0 40px; font-size: clamp(28px, 3.4vw, 46px); font-weight: 700; line-height: 1.12; letter-spacing: -0.035em; }
  .slips { display: flex; flex-direction: column; align-items: flex-start; gap: 14px; }
  .slips div {
    width: min(330px, 100%);
    padding: 16px 20px;
    rotate: -3deg;
    background: oklch(0.86 0.028 90);
    color: oklch(0.27 0.04 230);
    clip-path: polygon(0 0, calc(100% - 18px) 0, 100% 18px, 100% 100%, 0 100%);
    animation: settle 0.7s cubic-bezier(0.2, 0.8, 0.2, 1) both, float 7s ease-in-out 1s infinite;
  }
  .slips div:nth-child(2) { margin-left: 44px; rotate: 2deg; animation-delay: 0.12s, 2.2s; }
  .slips div:nth-child(3) { margin-left: 16px; rotate: -1deg; box-shadow: inset 5px 0 var(--new); animation-delay: 0.24s, 3.6s; }

  .card {
    justify-self: end;
    width: min(440px, 100%);
    padding: 36px 36px 32px;
    background: oklch(1 0 0 / 0.045);
    border: 1px solid oklch(1 0 0 / 0.1);
    border-radius: 22px;
    backdrop-filter: blur(14px);
    box-shadow: 0 30px 70px -30px oklch(0 0 0 / 0.65);
    animation: rise 0.4s ease both;
  }
  h1 { margin: 0 0 18px; font-size: 34px; line-height: 1.15; letter-spacing: -0.03em; }
  .card p { margin: -6px 0 20px; color: var(--dim); }
  label { display: block; margin-bottom: 14px; font-size: 15px; font-weight: 600; }
  input:not([type="checkbox"]) {
    display: block; width: 100%; min-height: 46px; margin-top: 5px; padding: 10px 12px;
    font: inherit; font-weight: 400; color: var(--ink);
    background: oklch(0 0 0 / 0.22); border: 1px solid oklch(1 0 0 / 0.16); border-radius: 10px;
    transition: border-color 0.2s, box-shadow 0.2s;
  }
  input:focus { outline: 0; border-color: var(--petrol); box-shadow: 0 0 0 4px color-mix(in oklab, var(--petrol) 25%, transparent); }
  .check { display: flex; gap: 10px; align-items: center; font-weight: 400; }

  .primary, .second { width: 100%; min-height: 46px; border-radius: 10px; }
  .primary {
    position: relative; overflow: hidden; border: 0; font-weight: 700; color: var(--on-petrol);
    background: linear-gradient(135deg, var(--petrol), color-mix(in oklch, var(--petrol), oklch(0.75 0.12 160) 45%));
  }
  .primary::after {
    content: ""; position: absolute; inset: 0; translate: -110% 0; transition: translate 0.6s;
    background: linear-gradient(105deg, transparent 35%, oklch(1 0 0 / 0.35) 50%, transparent 65%);
  }
  .primary:hover::after { translate: 110% 0; }
  .second { background: oklch(1 0 0 / 0.04); border: 1px solid oklch(1 0 0 / 0.32); }
  .second:hover { background: oklch(1 0 0 / 0.12); }
  /* A line with a word in it: the other ways in come below the form. */
  /* With .card, or the negative margin of ".card p" pulls it into the button. */
  .card .hint { margin: 10px 0 0; color: var(--dim); font-size: 13px; text-align: center; }
  .or { display: flex; align-items: center; gap: 12px; margin: 18px 0 14px; color: var(--dim); font-size: 14px; }
  .or::before, .or::after { content: ""; flex: 1; height: 1px; background: oklch(1 0 0 / 0.14); }
  .link { display: block; margin: 14px auto 0; padding: 6px 10px; border: 0; background: none; color: var(--dim); text-decoration: underline; }
  .error { margin: -6px 0 16px; padding: 10px 12px; color: var(--ink); border: 1px solid var(--new); border-radius: 10px; }
  .card .error { margin: -4px 0 16px; color: var(--ink); }
  button:disabled { cursor: progress; opacity: 0.65; }

  @keyframes settle { from { translate: 0 -28px; opacity: 0; } }
  @keyframes float { 50% { transform: translateY(-6px); } }
  @keyframes rise { from { opacity: 0; translate: 0 10px; } }

  /* A low window: tighter, so that the form fits without scrolling where it can. The brand is on
     the left and the card on the right, so the card may start near the top. */
  @media (min-width: 781px) and (max-height: 760px) {
    .auth { padding-block: 20px; }
    .card { padding: 22px 28px 20px; }
    h1 { margin-bottom: 8px; font-size: 28px; }
    .card p { margin-bottom: 12px; font-size: 14px; line-height: 1.4; }
    label { margin-bottom: 8px; font-size: 14px; }
    input:not([type="checkbox"]) { min-height: 40px; margin-top: 3px; padding-block: 8px; }
    .primary, .second { min-height: 42px; }
    .headline { margin-bottom: 28px; }
  }

  @media (max-width: 780px) {
    .auth { display: block; padding: 88px 16px 32px; }
    .brand { left: 24px; top: 26px; }
    .stage { display: none; }
    .card { margin: 0 auto; padding: 26px 20px; }
  }
</style>
