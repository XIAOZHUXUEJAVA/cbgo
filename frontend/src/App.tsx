import { Copy, MoreHorizontal, Search, X } from "lucide-react";
import { useEffect, useMemo, useRef, useState } from "react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { ClipboardSidebar } from "@/features/clipboard/components/ClipboardSidebar";
import { OverviewView } from "@/features/clipboard/components/OverviewView";
import { RecordListCard } from "@/features/clipboard/components/RecordListCard";
import { SettingsView } from "@/features/clipboard/components/SettingsView";
import { useClipboardHistory } from "@/features/clipboard/hooks/useClipboardHistory";
import { filterRecords, getRecordCounts, getViewTitle, typeLabel } from "@/features/clipboard/utils";
import type { ClipboardRecord, View } from "@/features/clipboard/types";
import QuickClipboard from "@/features/clipboard/components/QuickClipboard";
import "./style.css";

function App() {
  const { records, loadError, refresh, clearLoadError, toggleFavorite, deleteRecord, clearHistory } = useClipboardHistory();
  const [query, setQuery] = useState("");
  const [view, setView] = useState<View>("overview");
  const [menuOpen, setMenuOpen] = useState(false);
  const [notice, setNotice] = useState("");
  const searchRef = useRef<HTMLInputElement>(null);
  const contentRef = useRef<HTMLDivElement>(null);

  const counts = useMemo(() => getRecordCounts(records), [records]);
  const filteredRecords = useMemo(() => filterRecords(records, view, query), [records, view, query]);
  const title = getViewTitle(view);
  const subtitle = view === "settings" ? "管理本地存储和历史记录。" : "查看和管理最近复制的内容。";
  const visibleNotice = notice || loadError;

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.ctrlKey && event.key.toLowerCase() === "k") {
        event.preventDefault();
        searchRef.current?.focus();
      }
    };

    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, []);

  const setNavigation = (nextView: View) => {
    setView(nextView);
    setMenuOpen(false);
    setNotice("");
    window.requestAnimationFrame(() => {
      contentRef.current?.scrollIntoView({ behavior: "smooth", block: "start" });
      window.scrollTo({ top: 0, behavior: "smooth" });
    });
  };

  const handleToggleFavorite = async (record: ClipboardRecord) => {
    try {
      await toggleFavorite(record.id);
    } catch {
      setNotice("收藏状态更新失败");
    }
  };

  const handleDelete = async (record: ClipboardRecord) => {
    const label = typeLabel(record.type);
    if (!window.confirm(`确定删除这条${label}记录吗？`)) return;

    try {
      await deleteRecord(record.id);
      setNotice("记录已删除");
    } catch {
      setNotice("删除失败，请重试");
    }
  };

  const handleClearHistory = async () => {
    if (!window.confirm("确定清空全部剪切板历史吗？此操作不可撤销。")) return;

    try {
      await clearHistory();
      setNotice("历史记录已清空");
      setMenuOpen(false);
    } catch {
      setNotice("清空历史失败，请重试");
    }
  };

  return (
    <div className="flex min-h-screen bg-background text-foreground">
      <ClipboardSidebar view={view} counts={counts} onNavigate={setNavigation} />

      <main className="min-w-0 flex-1">
        <header className="flex h-14 items-center justify-between border-b border-border bg-card px-5 md:px-8">
          <div className="flex items-center gap-3">
            <div className="flex size-8 items-center justify-center rounded-md bg-foreground text-primary-foreground md:hidden">
              <Copy className="size-4" />
            </div>
            <span className="hidden text-sm text-muted-foreground md:inline">{title}</span>
          </div>
          <div className="flex items-center gap-2">
            <div className="relative hidden w-56 sm:block">
              <Search className="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
              <Input
                ref={searchRef}
                className="h-8 border-border bg-background pl-8 pr-10 text-xs shadow-none"
                placeholder="搜索剪切板..."
                aria-label="搜索剪切板"
                value={query}
                onChange={(event) => setQuery(event.target.value)}
              />
              <kbd className="absolute right-2 top-1/2 -translate-y-1/2 rounded border border-border bg-card px-1 text-[10px] text-muted-foreground">
                Ctrl K
              </kbd>
            </div>
            <div className="relative">
              <Button
                variant="outline"
                size="icon"
                className="size-8"
                aria-label="更多操作"
                onClick={() => setMenuOpen((current) => !current)}
              >
                <MoreHorizontal className="size-4" />
              </Button>
              {menuOpen && (
                <div className="absolute right-0 z-20 mt-2 w-44 rounded-md border border-border bg-card p-1 text-sm shadow-lg">
                  <button className="w-full rounded px-2 py-1.5 text-left hover:bg-muted" type="button" onClick={() => { void refresh(); setMenuOpen(false); }}>
                    刷新历史
                  </button>
                  <button className="w-full rounded px-2 py-1.5 text-left hover:bg-muted" type="button" onClick={() => { setQuery(""); setMenuOpen(false); }}>
                    清空搜索
                  </button>
                  <button className="w-full rounded px-2 py-1.5 text-left text-destructive hover:bg-destructive/10" type="button" onClick={() => { void handleClearHistory(); }}>
                    清空全部历史
                  </button>
                </div>
              )}
            </div>
          </div>
        </header>

        <div ref={contentRef} className="mx-auto max-w-[1440px] space-y-6 p-5 md:p-8">
          {visibleNotice && (
            <div className="flex items-center justify-between rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-800">
              <span>{visibleNotice}</span>
              <button type="button" aria-label="关闭提示" onClick={() => { setNotice(""); clearLoadError(); }}>
                <X className="size-4" />
              </button>
            </div>
          )}

          <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-end">
            <div>
              <h1 className="text-2xl font-bold tracking-tight">{title}</h1>
              <p className="mt-1 text-sm text-muted-foreground">{subtitle}</p>
            </div>
            <Badge variant="success" className="w-fit gap-1.5 bg-card text-xs font-medium shadow-sm">
              <span className="size-1.5 rounded-full bg-emerald-500" />监听器正常运行
            </Badge>
          </div>

          {view === "settings" ? (
            <SettingsView onClearHistory={() => { void handleClearHistory(); }} />
          ) : view === "overview" ? (
            <>
              <OverviewView
                records={records}
                counts={counts}
                onOpenRecent={() => { setNavigation("all"); setQuery(""); }}
              />
              <RecordListCard
                records={filteredRecords}
                title="最近记录"
                query={query}
                emptyLabel="还没有剪切板记录"
                onToggleFavorite={handleToggleFavorite}
                onDelete={handleDelete}
              />
            </>
          ) : (
            <RecordListCard
              records={filteredRecords}
              query={query}
              emptyLabel={view === "favorites" ? "还没有收藏记录" : "还没有剪切板记录"}
              onToggleFavorite={handleToggleFavorite}
              onDelete={handleDelete}
            />
          )}
        </div>
      </main>
    </div>
  );
}

function Root() {
  return window.location.hash === "#/quick" ? <QuickClipboard /> : <App />;
}

export default Root;
