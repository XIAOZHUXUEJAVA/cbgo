import { Clipboard, LayoutDashboard, Settings } from "lucide-react";
import { NavigationButton } from "./NavigationButton";
import type { NavigationItem, RecordCounts, View } from "../types";

type ClipboardSidebarProps = {
  view: View;
  counts: RecordCounts;
  onNavigate: (view: View) => void;
};

export function ClipboardSidebar({ view, counts, onNavigate }: ClipboardSidebarProps) {
  const items: NavigationItem[] = [
    { label: "概览", icon: LayoutDashboard, active: view === "overview", onClick: () => onNavigate("overview") },
    { label: "历史", icon: Clipboard, count: counts.all, active: view === "history", onClick: () => onNavigate("history") },
    { label: "设置", icon: Settings, active: view === "settings", onClick: () => onNavigate("settings") },
  ];

  return (
    <aside className="hidden w-60 shrink-0 md:sticky md:top-0 md:flex md:h-screen md:flex-col md:self-start">
      <nav className="flex-1 space-y-1 px-3 py-3" aria-label="主导航">
        {items.map((item) => <NavigationButton item={item} key={item.label} />)}
      </nav>
      <div className="flex items-center gap-2 px-4 py-3 text-[11px] text-muted-foreground">
        <span className="size-2 shrink-0 rounded-full bg-emerald-500" />
        <span>监听器运行中</span>
        <span className="ml-auto">本地 · v0.1.0</span>
      </div>
    </aside>
  );
}
