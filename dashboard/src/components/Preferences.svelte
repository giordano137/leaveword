<script lang="ts">
  import { setLanguage, setShortcuts, setTheme, settings, t, type Theme } from "../lib/settings.svelte.ts";
  import { locales, type Key, type Language } from "../lib/text.ts";

  // Appearance, language and shortcuts: in the account menu and on its own page.
  const themes: [Theme, Key][] = [["system", "themeSystem"], ["light", "themeLight"], ["dark", "themeDark"]];
  const languages = Object.keys(locales) as Language[];
</script>

<fieldset>
  <legend>{t("appearance")}</legend>
  <div class="switch">
    {#each themes as [value, label] (value)}
      <button type="button" aria-pressed={settings.theme === value} onclick={() => setTheme(value)}>{t(label)}</button>
    {/each}
  </div>
</fieldset>

<fieldset>
  <legend>{t("language")}</legend>
  <div class="switch">
    {#each languages as language (language)}
      <button type="button" lang={language} aria-pressed={settings.language === language} onclick={() => setLanguage(language)}>
        {locales[language].languageName}
      </button>
    {/each}
  </div>
</fieldset>

<fieldset>
  <label><input type="checkbox" checked={settings.shortcuts} onchange={(e) => setShortcuts(e.currentTarget.checked)} />{t("shortcuts")}</label>
  <p>{t("shortcutsHelp")}</p>
</fieldset>

<style>
  fieldset { margin: 0; padding: 6px 0 0; border: 0; border-top: 1px solid var(--line); min-width: 0; }
  fieldset + fieldset { margin-top: 6px; }
  fieldset:first-of-type { border-top: 0; }
  legend { float: left; width: 100%; padding: 2px 12px 6px; font-size: 13px; color: var(--dim); }
  .switch { clear: both; display: flex; gap: 4px; padding: 3px; margin: 0 6px 4px; border-radius: 12px; background: var(--paper); }
  button { flex: 1; min-height: 34px; border: 0; border-radius: 9px; background: none; font-size: 14px; color: var(--dim); }
  button[aria-pressed="true"] { background: var(--raised); color: var(--ink); font-weight: 700; box-shadow: 0 0 0 1px var(--line); }
  label { display: flex; align-items: center; gap: 8px; margin: 0; padding: 6px 12px 2px; font-size: 15px; font-weight: 400; }
  p { margin: 0 12px 6px; font-size: 13px; color: var(--dim); }
</style>
