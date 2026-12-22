import { Clipboard, Copy, File, Image, LayoutDashboard, Settings, Star, Type, Users } from "lucide-react";
import { NavigationButton } from "./NavigationButton";
import type { NavigationItem, RecordCounts, View } from "../types";

type ClipboardSidebarProps = {
  view: View;
  counts: RecordCounts;
  onNavigate: (view: View) => void;
};

export function ClipboardSidebar({ view, counts, onNavigate }: ClipboardSidebarProps) {
  const primary: NavigationItem[] = [
    { label: "概览", icon: LayoutDashboard, active: view === "overview", onClick: () => onNavigate("overview") },
    { label: "全部记录", icon: Clipboard, count: counts.all, active: view === "all", onClick: () => onNavigate("all") },
  ];
  const content: NavigationItem[] = [
    { label: "文本", icon: Type, count: counts.text, active: view === "text", onClick: () => onNavigate("text") },
    { label: "图片", icon: Image, count: counts.image, active: view === "image", onClick: () => onNavigate("image") },
    { label: "文件", icon: File, count: counts.file, active: view === "file", onClick: () => onNavigate("file") },
  ];
  const management: NavigationItem[] = [
    { label: "收藏", icon: Star, count: counts.favorite, active: view === "favorites", onClick: () => onNavigate("favorites") },
    { label: "设置", icon: Settings, active: view === "settings", onClick: () => onNavigate("settings") },
  ];

  return (
    <aside className="hidden w-60 shrink-0 border-r border-border bg-card md:flex md:flex-col">
      <div className="flex h-14 items-center gap-2 border-b border-border px-5">
        <div className="flex size-7 items-center justify-center rounded-md bg-foreground text-primary-foreground">
          <Copy className="size-4" />
        </div>
        <span className="text-sm font-semibold tracking-tight">Clipboard Manager</span>
      </div>
      <div className="flex-1 space-y-7 p-4">
        <NavigationGroup label="工作区" items={primary} />
        <NavigationGroup label="内容类型" items={content} />
        <NavigationGroup label="管理" items={management} />
      </div>
      <div className="border-t border-border p-4">
        <div className="mb-3 rounded-lg border border-border bg-background p-3">
          <div className="flex items-center gap-2 text-xs font-medium text-foreground">
            <span className="size-2 rounded-full bg-emerald-500" />监听器运行中
          </div>
          <p className="mt-1.5 pl-4 text-[11px] leading-relaxed text-muted-foreground">Windows Clipboard API 已连接</p>
        </div>
        <div className="flex items-center gap-2 px-1 text-[11px] text-muted-foreground">
          <Users className="size-3.5" />
          <span>本地运行 · v0.1.0</span>
        </div>
      </div>
    </aside>
  );
}

function NavigationGroup({ label, items }: { label: string; items: NavigationItem[] }) {
  return (
    <div>
      <div className="mb-2 px-2 text-[11px] font-medium text-muted-foreground">{label}</div>
      <nav className="space-y-1" aria-label={label}>
        {items.map((item) => <NavigationButton item={item} key={item.label} />)}
      </nav>
    </div>
  );
}
