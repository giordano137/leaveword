// <leave-word form="…">. All texts and labels are set as text, never as HTML.
import { cleanMessage, cleanPage, isSection, length } from "./clean.ts";
import { texts } from "./i18n.ts";
import { onDark, softBlack, tint } from "./colour.ts";
import { accent, logo, serverAddress, textOn, transport, type Preview, type Settings, webLink } from "./settings.ts";
import css from "./styles.css";

// A constructed style sheet: a <style> element would need 'unsafe-inline' in the
// Content Security Policy of the website.
let sheet: CSSStyleSheet | undefined;
function styles(): CSSStyleSheet {
  if (!sheet) {
    sheet = new CSSStyleSheet();
    sheet.replaceSync(css);
  }
  return sheet;
}

// Without a `server` attribute, the server that delivered this script is the one
// that receives the messages.
const scriptBase = new URL("../", import.meta.url);

const icons: Record<string, string> = {
  feedback: "M4 5h16v11H9l-5 4z",
  idea: "M9 18h6M10 21h4M12 3a6 6 0 0 0-3 11v1h6v-1a6 6 0 0 0-3-11z",
  wish: "M12 4l2.4 5 5.6.7-4 3.8 1 5.5-5-2.7L7 19l1-5.5-4-3.8L9.6 9z",
  question: "M9 9a3 3 0 1 1 4 3c-1 .5-1 1-1 2M12 18h.01",
  other: "M5 12h14M12 5v14",
};

type Child = Node | string;
function h<K extends keyof HTMLElementTagNameMap>(tag: K, props: Record<string, string> = {}, ...children: Child[]) {
  const el = document.createElement(tag);
  for (const [name, value] of Object.entries(props)) el.setAttribute(name, value);
  el.append(...children);
  return el;
}

function svg(d: string, cls = "", box = "0 0 24 24") {
  const ns = "http://www.w3.org/2000/svg";
  const el = document.createElementNS(ns, "svg");
  const path = document.createElementNS(ns, "path");
  el.setAttribute("viewBox", box);
  el.setAttribute("aria-hidden", "true");
  if (cls) el.setAttribute("class", cls);
  path.setAttribute("d", d);
  path.setAttribute("pathLength", "1");
  el.append(path);
  return el;
}

/** The first background around the element that is not transparent. */
function backgroundOf(el: Element): string {
  for (let node: Element | null = el; node; node = node.parentElement) {
    const color = getComputedStyle(node).backgroundColor;
    if (color !== "transparent" && !/,\s*0\)$|\/\s*0\)$/.test(color)) return color;
  }
  return "";
}

// One canvas for every reading. A new one each time is slow on small devices, and a page can
// make the readings frequent by changing an attribute of <html> or <body> often.
let probe: CanvasRenderingContext2D | null | undefined;

/** From 0 (black) to 255. Works for any CSS color syntax, because the canvas does the parsing. */
function luminance(color: string): number | undefined {
  if (!color) return;
  try {
    probe ??= document.createElement("canvas").getContext("2d", { willReadFrequently: true });
    if (!probe) return;
    // A color the canvas cannot parse leaves the old one in place, so start from black.
    probe.clearRect(0, 0, 1, 1);
    probe.fillStyle = "#000";
    probe.fillStyle = color;
    probe.fillRect(0, 0, 1, 1);
    const [r = 0, g = 0, b = 0, a = 0] = probe.getImageData(0, 0, 1, 1).data;
    // A browser that hides what a canvas holds answers with transparent black. That says
    // nothing about the page, and must not read as a dark one.
    if (a === 0) return;
    return 0.2126 * r + 0.7152 * g + 0.0722 * b;
  } catch {
    return;
  }
}

class LeaveWord extends HTMLElement {
  static observedAttributes = ["server"];
  #root = this.attachShadow({ mode: "open" });
  #view?: IntersectionObserver;
  #theme?: MutationObserver;
  #scheme = matchMedia("(prefers-color-scheme: dark)");
  #frame = 0;
  #seen = "";
  #t = texts("en", false);
  #preview?: Preview;
  #picked = "";
  #rendered = false;

  get preview(): Preview | undefined {
    return this.#preview;
  }

  /** Set by the dashboard. A property on purpose: no markup can switch it on. */
  set preview(value: Preview | undefined) {
    this.#preview = value;
    if (this.isConnected) this.#render();
  }

  /** The `server` attribute if it is valid, otherwise where the script came from. */
  #base(): URL {
    const value = this.getAttribute("server");
    const named = serverAddress(value);
    if (value !== null && !named) console.warn("leave-word: ignoring server, it has to look like https://feedback.example.org");
    return named ?? scriptBase;
  }

  attributeChangedCallback(_name: string, before: string | null, after: string | null) {
    if (this.#rendered && before !== after) this.#render();
  }

  #server() {
    return transport(this.#base(), this.getAttribute("form") ?? "", () => this.#preview, (url, init) => fetch(url, init));
  }

  connectedCallback() {
    // A value assigned before the element was defined sits on the instance.
    if (Object.hasOwn(this, "preview")) {
      const early = (this as { preview?: Preview }).preview;
      delete (this as { preview?: Preview }).preview;
      this.#preview = early;
    }
    this.#render();
  }

  #render() {
    this.#rendered = true;
    this.#view?.disconnect();
    this.#theme?.disconnect();
    this.#scheme.removeEventListener("change", this.#later);
    const lang = this.getAttribute("lang") || this.closest("[lang]")?.getAttribute("lang") || "en";
    this.#t = texts(lang, this.hasAttribute("formal"));
    const body = h("div", { class: "body" });
    const card = h("section", { class: "card", "aria-label": this.#t("title") },
      h("header", {}, h("h2", {}, this.#t("title")), h("p", {}, this.#t("lead"))), body);
    this.#root.adoptedStyleSheets = [styles()];
    this.#root.replaceChildren(card);

    this.#matchHost();
    this.#theme = new MutationObserver(this.#later);
    for (const node of [document.documentElement, document.body]) this.#theme.observe(node, { attributes: true });
    this.#scheme.addEventListener("change", this.#later);

    if (this.#preview) {
      // Drawn at once, without the animation of unfolding.
      card.classList.add("instant");
      this.#build(card, body, { ...this.#preview, maxMessage: 10000, token: "" });
      requestAnimationFrame(() => requestAnimationFrame(() => card.classList.remove("instant")));
      return;
    }

    // Ask the server only once the form is about to be seen (decision 0009).
    this.#view = new IntersectionObserver((entries) => {
      if (!entries.some((e) => e.isIntersecting)) return;
      this.#view?.disconnect();
      void this.#show(card, body);
    }, { rootMargin: "200px" });
    this.#view.observe(this);
  }

  disconnectedCallback() {
    this.#view?.disconnect();
    this.#theme?.disconnect();
    this.#scheme.removeEventListener("change", this.#later);
    cancelAnimationFrame(this.#frame);
    this.#frame = 0;
  }

  /** At most once per frame, however often the page changes <html> or <body>. */
  #later = () => {
    if (this.#frame) return;
    this.#frame = requestAnimationFrame(() => {
      this.#frame = 0;
      this.#matchHost();
    });
  };

  #matchHost() {
    const text = getComputedStyle(this).color;
    const background = backgroundOf(this);
    // The same colors as the last time need no work.
    if (`${text}|${background}` === this.#seen) return;
    this.#seen = `${text}|${background}`;
    // A page may set no background at all and let the browser draw a dark one
    // (color-scheme). Light text then needs a dark card.
    const bg = background || ((luminance(text) ?? 0) > 160 ? "#1c1c1e" : "#fff");
    this.style.setProperty("--host-bg", bg);
    this.style.setProperty("--host-text", text);
    // Only set when it changes, the observer below must not see its own work.
    const dark = (luminance(bg) ?? 255) < 110;
    if (dark !== this.hasAttribute("data-dark")) this.toggleAttribute("data-dark", dark);
  }

  /** Texts, colour, logo and light as the form is set up. */
  #dress(card: HTMLElement, settings: Settings) {
    const header = card.querySelector("header")!;
    header.querySelector("h1, h2")!.textContent = settings.title || this.#t("title");
    header.querySelector("p")!.textContent = settings.lead || this.#t("lead");
    card.setAttribute("aria-label", settings.title || this.#t("title"));

    header.querySelector(".logo")?.remove();
    const source = logo(settings.logo, this.#base());
    const position = settings.logoPosition;
    header.className = source ? (position === "top" || position === "side" ? position : "auto") : "";
    if (source) {
      const image = h("img", { class: "logo", src: source, alt: "" }) as HTMLImageElement;
      // A wide wordmark beside the text would squeeze it. Decided once it is loaded.
      image.onload = () => {
        const ratio = (image.naturalWidth || image.offsetWidth) / (image.naturalHeight || image.offsetHeight || 1);
        header.classList.toggle("compact", ratio <= 1.6);
      };
      header.prepend(image);
    }

    // Set as its own pair, so that --lw-accent of the website still wins.
    const colour = accent(settings.accent);
    if (colour) {
      this.style.setProperty("--lw-form-accent", colour);
      this.style.setProperty("--lw-form-on-accent", textOn(colour));
      const dark = onDark(colour);
      this.style.setProperty("--lw-form-accent-dark", dark);
      this.style.setProperty("--lw-form-on-accent-dark", textOn(dark) === "#fff" ? "#fff" : softBlack(dark));
      this.style.setProperty("--lw-form-tint", tint(colour));
    } else {
      for (const name of ["accent", "on-accent", "accent-dark", "on-accent-dark", "tint"]) {
        this.style.removeProperty(`--lw-form-${name}`);
      }
    }
    card.classList.toggle("beam", settings.beam === true);
    this.#page(header, settings);
  }

  /** The form page of the server: more room, an introduction and what is promised. */
  #page(header: Element, settings: Settings) {
    const page = this.hasAttribute("page") ? settings.page : undefined;
    header.querySelector(".trust")?.remove();
    header.querySelector("nav")?.remove();
    // The page has no other heading, so the greeting is its h1. Embedded in the
    // page of somebody else it stays an h2 under whatever heading is there.
    const heading = header.querySelector("h1, h2")!;
    if (heading.localName !== (page ? "h1" : "h2")) {
      heading.replaceWith(h(page ? "h1" : "h2", {}, heading.textContent ?? ""));
    }
    if (!page) {
      this.removeAttribute("data-page");
      return;
    }
    this.setAttribute("data-page", page.layout === "centered" ? "centered" : "split");
    header.className = "";
    const lead = header.querySelector("p")!;
    if (page.lead) lead.textContent = page.lead;
    if (page.trust) {
      header.append(h("ul", { class: "trust" },
        ...["trust.account", "trust.email", "trust.ip"].map((key) => h("li", {}, svg("M5 13l4 4L19 7"), h("span", {}, this.#t(key))))));
    }
    // Imprint and privacy notice of whoever offers the page.
    const links = ([["imprint", page.imprint], ["privacy", page.privacy]] as const).flatMap(([key, value]) => {
      const href = webLink(value);
      return href ? [h("a", { href, target: "_blank", rel: "noopener noreferrer" }, this.#t(key))] : [];
    });
    if (links.length) header.append(h("nav", {}, ...links));
  }

  async #show(card: HTMLElement, body: HTMLElement) {
    try {
      this.#build(card, body, await this.#server().settings());
    } catch {
      const retry = h("button", { type: "button", class: "extra" }, this.#t("retry"));
      retry.onclick = () => void this.#show(card, body);
      body.replaceChildren(h("p", { role: "alert" }, this.#t("errorLoad")), retry);
    }
  }

  #build(card: HTMLElement, body: HTMLElement, settings: Settings) {
    const t = this.#t;
    let token = settings.token;
    this.#dress(card, settings);
    const name = (i: { id: string; label?: string }) => i.label ?? t("intent." + i.id);

    const option = (cls: string, group: string, value: string, text: string, icon?: string) => {
      const input = h("input", { type: "radio", name: group, value });
      if (group === "intent") input.required = true;
      if (group === "role" && !value) input.defaultChecked = true;
      // On the form page the tiles have room for a few words more.
      const about = icon && this.hasAttribute("data-page") && icons[value] ? [h("small", {}, this.#t("about." + value))] : [];
      return h("label", { class: cls }, input, ...(icon ? [svg(icon)] : []), h("span", {}, text), ...about);
    };

    const tiles = h("div", { class: "tiles" },
      ...settings.intents.map((i) => option("tile", "intent", i.id, name(i), icons[i.id] ?? icons["other"])));
    tiles.onpointermove = (e) => {
      const tile = (e.target as Element).closest<HTMLElement>(".tile");
      if (!tile) return;
      const box = tile.getBoundingClientRect();
      tile.style.setProperty("--x", `${e.clientX - box.left}px`);
      tile.style.setProperty("--y", `${e.clientY - box.top}px`);
    };

    const question = h("label", { class: "label", for: "message" });
    const message = h("textarea", { id: "message", name: "message", required: "" });
    const count = h("p", { class: "count", hidden: "", "aria-live": "polite" });

    const section = h("select", { id: "section", name: "section" });
    const sectionBox = h("div", { class: "block" }, h("label", { class: "label", for: "section" }, t("section")), h("div", { class: "select" }, section));
    // Read again on every choice: single page applications swap the content.
    const readSections = () => {
      const headings = [...document.querySelectorAll<HTMLElement>("h2[id], h3[id]")].filter(isSection);
      const current = section.value || decodeURIComponentSafe(location.hash.slice(1));
      section.replaceChildren(h("option", { value: "" }, t("sectionNone")),
        ...headings.map((el) => h("option", { value: el.id }, (el.tagName === "H3" ? "– " : "") + (el.textContent ?? "").trim())));
      section.value = headings.some((el) => el.id === current) ? current : "";
      sectionBox.hidden = headings.length === 0;
    };

    const roleBox = h("fieldset", { class: "block" },
      h("legend", { class: "label" }, t("role") + " ", h("span", {}, t("optional"))),
      h("div", { class: "chips" }, option("chip", "role", "", t("roleNone")),
        ...settings.roles.map((r) => option("chip", "role", r, r))));
    roleBox.hidden = settings.roles.length === 0;
    sectionBox.hidden = true;

    const email = h("input", { type: "email", id: "email", name: "email", autocomplete: "email", maxlength: "254" });
    const emailBox = h("div", { class: "block", id: "email-box", hidden: "" },
      h("label", { class: "sr", for: "email" }, t("email")), email);
    const emailButton = h("button", { type: "button", class: "extra", "aria-expanded": "false", "aria-controls": "email-box" }, t("addEmail"));

    const trap = h("input", { type: "text", name: "website", tabindex: "-1", autocomplete: "off" });
    const send = h("button", { type: "submit", class: "send" }, t("send"));
    const error = h("p", { class: "error", role: "alert", hidden: "" });

    const rows = (["sentIntent", "sentMessage", "sentRole", "sentEmail", "sentPage"] as const).map(() => h("dd"));
    const labels = ["sentIntent", "sentMessage", "sentRole", "sentEmail", "sentPage"];
    const preview = h("details", {},
      h("summary", {}, h("span", {},
        svg("M12 3 5 6v5c0 5 3 8 7 10 4-2 7-5 7-10V6zM9 12l2 2 4-4"), t("sent"), svg("m6 9 6 6 6-6", "chev"))),
      h("dl", {}, ...rows.flatMap((dd, i) => [h("dt", {}, t(labels[i]!)), dd]), h("dt", {}, t("sentIp")), h("dd", {}, t("sentIpValue"))));

    const form = h("form", {},
      h("fieldset", {}, h("legend", { class: "sr" }, t("intentLegend")), tiles),
      h("div", { class: "unfold" }, h("div", {}, h("div", { class: "inner" },
        question, message, count, sectionBox, roleBox,
        h("div", { class: "block" }, emailButton), emailBox,
        h("div", { class: "trap", "aria-hidden": "true" }, trap),
        error, send, preview))));

    // One source for what is shown and what is sent.
    const payload = () => {
      const data = new FormData(form);
      const address = new URL(location.href);
      if (section.value) address.hash = section.value;
      return {
        intent: String(data.get("intent") ?? ""),
        message: cleanMessage(message.value),
        role: String(data.get("role") ?? ""),
        email: email.value.trim(),
        page: cleanPage(address.href),
        website: trap.value,
        token,
      };
    };

    const update = () => {
      const p = payload();
      const chosen = settings.intents.find((i) => i.id === p.intent);
      card.classList.toggle("open", Boolean(chosen));
      if (chosen) {
        this.#picked = chosen.id;
        question.textContent = chosen.question || t(icons[chosen.id] && !chosen.label ? "ask." + chosen.id : "ask.other");
      }
      const left = settings.maxMessage - length(p.message);
      count.hidden = left > settings.maxMessage / 10;
      count.textContent = t("remaining").replace("{n}", String(left));
      message.setCustomValidity(left < 0 || (message.value && !p.message) ? t("errorMessage") : "");
      const values = [chosen ? name(chosen) : "", p.message, p.role || t("roleNone"), p.email || "–", p.page];
      rows.forEach((dd, i) => (dd.textContent = values[i] || t("empty")));
    };

    // A preview must not read the headings of the page around it.
    tiles.onchange = () => { if (!this.#preview) readSections(); update(); };
    form.oninput = update;
    section.onchange = update;
    preview.ontoggle = update;
    emailButton.onclick = () => {
      emailBox.hidden = !emailBox.hidden;
      emailButton.setAttribute("aria-expanded", String(!emailBox.hidden));
      if (emailBox.hidden) email.value = ""; // nothing hidden is ever sent
      else email.focus();
      update();
    };
    form.onkeydown = (e) => {
      if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) form.requestSubmit();
    };

    const post = () => this.#server().submit(payload());

    form.onsubmit = async (e) => {
      e.preventDefault();
      if (send.disabled || this.#preview) return;
      send.disabled = true;
      send.textContent = t("sending");
      error.hidden = true;
      try {
        let response = await post();
        if (!response) return;
        let result = ((await response.json()) as { result: string }).result;
        if (result === "token_expired") {
          token = (await this.#server().settings()).token;
          // A token younger than 3 seconds would count as spam (ADR 0010).
          await new Promise((resolve) => setTimeout(resolve, 3500));
          response = await post();
          if (!response) return;
          result = ((await response.json()) as { result: string }).result;
        }
        if (response.status === 201) return this.#done(body, () => this.#show(card, body), card);
        const keys: Record<string, string> = {
          too_many_requests: "errorLimit", form_full: "errorFull", invalid_email: "errorEmail", invalid_message: "errorMessage",
        };
        error.textContent = t(keys[result] ?? "errorSend");
        error.hidden = false;
      } catch {
        error.textContent = t("errorSend");
        error.hidden = false;
      } finally {
        send.disabled = false;
        send.textContent = t("send");
      }
    };

    body.replaceChildren(form);
    // The chosen tile stays chosen while the dashboard changes the preview.
    if (this.#preview) {
      const again = [...form.querySelectorAll<HTMLInputElement>('input[name="intent"]')].find((i) => i.value === this.#picked);
      if (again) again.checked = true;
    }
    update();
  }

  #done(body: HTMLElement, again: () => void, card: HTMLElement) {
    const check = svg("M45 24a21 21 0 1 1-42 0 21 21 0 0 1 42 0", "", "0 0 48 48");
    const tick = document.createElementNS("http://www.w3.org/2000/svg", "path");
    tick.setAttribute("d", "m14 25 7 7 13-15");
    tick.setAttribute("pathLength", "1");
    check.append(tick);
    const more = h("button", { type: "button", class: "extra" }, this.#t("again"));
    more.onclick = () => again();
    card.classList.remove("open");
    body.replaceChildren(h("div", { class: "done", role: "status" },
      check, h("h2", {}, this.#t("thanksTitle")), h("p", {}, this.#t("thanks")), more));
    more.focus({ preventScroll: true });
  }
}

function decodeURIComponentSafe(s: string): string {
  try {
    return decodeURIComponent(s);
  } catch {
    return "";
  }
}

if (!customElements.get("leave-word")) customElements.define("leave-word", LeaveWord);
