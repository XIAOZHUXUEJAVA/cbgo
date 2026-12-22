import { cn } from "@/lib/utils";
import type { NavigationItem } from "../types";

export function NavigationButton({ item }: { item: NavigationItem }) {
  const Icon = item.icon;

  return (
    <button
      className={cn(
        "flex h-8 w-full items-center gap-2 rounded-md px-2.5 text-left text-sm transition-colors",
        item.active
          ? "bg-muted font-medium text-foreground"
          : "text-muted-foreground hover:bg-muted hover:text-foreground",
      )}
      type="button"
      onClick={item.onClick}
    >
      <Icon className={cn("size-4", item.active ? "text-foreground" : "text-muted-foreground")} />
      <span>{item.label}</span>
      {item.count !== undefined && <span className="ml-auto text-xs text-muted-foreground">{item.count}</span>}
    </button>
  );
}
