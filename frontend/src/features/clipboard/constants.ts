export const DEFAULT_SHORTCUT = "Ctrl+Shift+M";

export function formatShortcut(shortcut: string) {
  return shortcut.split("+").map((part) => (part === "Super" ? "Meta" : part)).join(" + ");
}
