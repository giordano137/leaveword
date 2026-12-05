// Also covers the widget, which imports its style sheet as text.
declare module "*.css" {
  const text: string;
  export default text;
}

// Set by Vite: true in the development server only.
interface ImportMeta { readonly env: { readonly DEV: boolean } }
