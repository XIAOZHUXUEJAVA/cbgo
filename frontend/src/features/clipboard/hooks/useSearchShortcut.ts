import { useEffect } from "react";

function isSearchShortcut(event: KeyboardEvent) {
  return event.ctrlKey && !event.altKey && !event.shiftKey && (event.code === "KeyK" || event.key.toLowerCase() === "k");
}

export function useSearchShortcut(handler: () => void, capture = false) {
  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (!isSearchShortcut(event)) return;
      event.preventDefault();
      event.stopPropagation();
      handler();
    };
    window.addEventListener("keydown", onKeyDown, capture);
    return () => window.removeEventListener("keydown", onKeyDown, capture);
  }, [handler, capture]);
}
