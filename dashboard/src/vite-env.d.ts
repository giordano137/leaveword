// Also covers the widget, which imports its style sheet as text.
declare module "*.css" {
  const text: string;
  export default text;
}
