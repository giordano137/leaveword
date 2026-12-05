// What a website puts into its page. The server is where the dashboard is.
export function embedCode(dashboard: string, formId: string): string {
  const script = new URL("v1/widget.js", dashboard.split("#")[0]).href;
  return `<script type="module" src="${script}"></script>\n<quiet-form form="${formId}"></quiet-form>`;
}
