// <quiet-form form="…">. All texts and labels are set as text, never as HTML.
import { cleanMessage, cleanPage, isAnchor, length } from "./clean.ts";
import { texts } from "./i18n.ts";
import css from "./styles.css";

type Settings = {
  intents: { id: string; label?: string }[];
  roles: string[];
  maxMessage: number;
  token: string;
};

// The server that delivered this script is the one that receives the messages.
const base = new URL("../", import.meta.url);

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

/** Works for any CSS color syntax, because the canvas does the parsing. */
function isDark(color: string): boolean {
  const ctx = document.createElement("canvas").getContext("2d");
  if (!ctx || !color) return false;
  ctx.fillStyle = color;
  ctx.fillRect(0, 0, 1, 1);
  const [r = 0, g = 0, b = 0] = ctx.getImageData(0, 0, 1, 1).data;
  return 0.2126 * r + 0.7152 * g + 0.0722 * b < 110;
}

class QuietForm extends HTMLElement {
  #root = this.attachShadow({ mode: "open" });
  #view?: IntersectionObserver;
  #theme?: MutationObserver;
  #t = texts("en", false);

  connectedCallback() {
    const lang = this.getAttribute("lang") || this.closest("[lang]")?.getAttribute("lang") || "en";
    this.#t = texts(lang, this.hasAttribute("formal"));
    const body = h("div", { class: "body" });
    const card = h("section", { class: "card", "aria-label": this.#t("title") },
      h("header", {}, h("h2", {}, this.#t("title")), h("p", {}, this.#t("lead"))), body);
    this.#root.replaceChildren(h("style", {}, css), card);

    this.#matchHost();
    this.#theme = new MutationObserver(() => this.#matchHost());
    for (const node of [document.documentElement, document.body]) this.#theme.observe(node, { attributes: true });
    matchMedia("(prefers-color-scheme: dark)").addEventListener("change", () => this.#matchHost());

    // Ask the server only once the form is about to be seen (ADR 0009).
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
  }

  #matchHost() {
    const bg = backgroundOf(this);
    if (bg) this.style.setProperty("--host-bg", bg);
    else this.style.removeProperty("--host-bg");
    this.style.setProperty("--host-text", getComputedStyle(this).color);
    // Only set when it changes, the observer below must not see its own work.
    const dark = isDark(bg);
    if (dark !== this.hasAttribute("data-dark")) this.toggleAttribute("data-dark", dark);
  }

  #endpoint(path: string) {
    return new URL(`api/v1/forms/${encodeURIComponent(this.getAttribute("form") ?? "")}${path}`, base);
  }

  async #settings(): Promise<Settings> {
    const response = await fetch(this.#endpoint(""), { credentials: "omit" });
    if (!response.ok) throw new Error(`settings: ${response.status}`);
    return (await response.json()) as Settings;
  }

  async #show(card: HTMLElement, body: HTMLElement) {
    try {
      this.#build(card, body, await this.#settings());
    } catch {
      const retry = h("button", { type: "button", class: "extra" }, this.#t("retry"));
      retry.onclick = () => void this.#show(card, body);
      body.replaceChildren(h("p", { role: "alert" }, this.#t("errorLoad")), retry);
    }
  }

  #build(card: HTMLElement, body: HTMLElement, settings: Settings) {
    const t = this.#t;
    let token = settings.token;
    const name = (i: { id: string; label?: string }) => i.label ?? t("intent." + i.id);

    const option = (cls: string, group: string, value: string, text: string, icon?: string) => {
      const input = h("input", { type: "radio", name: group, value });
      if (group === "intent") input.required = true;
      if (group === "role" && !value) input.defaultChecked = true;
      return h("label", { class: cls }, input, ...(icon ? [svg(icon)] : []), h("span", {}, text));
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
      const headings = [...document.querySelectorAll<HTMLElement>("h2[id], h3[id]")].filter((el) => isAnchor(el.id));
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
      if (chosen) question.textContent = t(icons[chosen.id] && !chosen.label ? "ask." + chosen.id : "ask.other");
      const left = settings.maxMessage - length(p.message);
      count.hidden = left > settings.maxMessage / 10;
      count.textContent = t("remaining").replace("{n}", String(left));
      message.setCustomValidity(left < 0 || (message.value && !p.message) ? t("errorMessage") : "");
      const values = [chosen ? name(chosen) : "", p.message, p.role || t("roleNone"), p.email || "–", p.page];
      rows.forEach((dd, i) => (dd.textContent = values[i] || t("empty")));
    };

    tiles.onchange = () => { readSections(); update(); };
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

    const post = () => fetch(this.#endpoint("/submissions"), {
      method: "POST",
      credentials: "omit",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload()),
    });

    form.onsubmit = async (e) => {
      e.preventDefault();
      if (send.disabled) return;
      send.disabled = true;
      send.textContent = t("sending");
      error.hidden = true;
      try {
        let response = await post();
        let result = ((await response.json()) as { result: string }).result;
        if (result === "token_expired") {
          token = (await this.#settings()).token;
          // A token younger than 3 seconds would count as spam (ADR 0010).
          await new Promise((resolve) => setTimeout(resolve, 3500));
          response = await post();
          result = ((await response.json()) as { result: string }).result;
        }
        if (response.status === 201) return this.#done(body, () => this.#show(card, body), card);
        const keys: Record<string, string> = {
          too_many_requests: "errorLimit", invalid_email: "errorEmail", invalid_message: "errorMessage",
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

if (!customElements.get("quiet-form")) customElements.define("quiet-form", QuietForm);
