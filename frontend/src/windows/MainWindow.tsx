import { Copy, RotateCcw, Search, Trash2, X } from "lucide-react";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { ActionMenu } from "@/components/ui/action-menu";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { Input } from "@/components/ui/input";
import { ClipboardSidebar } from "@/features/clipboard/components/ClipboardSidebar";
import { OverviewView } from "@/features/clipboard/components/OverviewView";
import { RecordListCard } from "@/features/clipboard/components/RecordListCard";
import { SettingsView } from "@/features/clipboard/components/SettingsView";
import { useClipboardHistory } from "@/features/clipboard/hooks/useClipboardHistory";
import { useRecordActions } from "@/features/clipboard/hooks/useRecordActions";
import { useSearchShortcut } from "@/features/clipboard/hooks/useSearchShortcut";
import { filterRecords, getRecordCounts, getViewTitle } from "@/features/clipboard/utils";
import { cn } from "@/lib/utils";
import type { HistoryFilter, View } from "@/features/clipboard/types";

export function MainWindow() {
  const { records, activity, months, loadError, refresh, clearLoadError, toggleFavorite, deleteRecord, clearHistory, clearMonth } = useClipboardHistory();
  const { confirmState, closeConfirm, notice, clearNotice, handleToggleFavorite, requestDelete, requestClearHistory, requestClearMonth } = useRecordActions({
    toggleFavorite,
    deleteRecord,
    clearHistory,
    clearMonth,
  });
  const [query, setQuery] = useState("");
  const [view, setView] = useState<View>("overview");
  const [historyFilter, setHistoryFilter] = useState<HistoryFilter>("all");
  const searchRef = useRef<HTMLInputElement>(null);
  const contentRef = useRef<HTMLDivElement>(null);
  const lastContentViewRef = useRef<View>("overview");
  const [pendingSearchFocus, setPendingSearchFocus] = useState(false);

  const counts = useMemo(() => getRecordCounts(records), [records]);
  const activeFilter: HistoryFilter = view === "history" ? historyFilter : "all";
  const filteredRecords = useMemo(() => filterRecords(records, activeFilter, query), [records, activeFilter, query]);
  const title = getViewTitle(view);
  const singleTypeView = historyFilter === "text" || historyFilter === "image" || historyFilter === "file";
  const historyTabs: { value: HistoryFilter; label: string; count: number }[] = [
    { value: "all", label: "全部", count: counts.all },
    { value: "text", label: "文本", count: counts.text },
    { value: "image", label: "图片", count: counts.image },
    { value: "file", label: "文件", count: counts.file },
    { value: "favorites", label: "收藏", count: counts.favorite },
  ];
  const visibleNotice = notice || loadError;

  useEffect(() => {
    if (view !== "settings") lastContentViewRef.current = view;
  }, [view]);

  useEffect(() => {
    if (view === "settings" || !pendingSearchFocus) return;
    setPendingSearchFocus(false);
    const input = searchRef.current;
    input?.focus();
    input?.select();
  }, [view, pendingSearchFocus]);

  const focusSearch = useCallback(() => {
    const input = searchRef.current;
    input?.focus();
    input?.select();
  }, []);

  const handleSearchShortcut = useCallback(() => {
    if (view === "settings") {
      setPendingSearchFocus(true);
      setView(lastContentViewRef.current);
      return;
    }
    focusSearch();
  }, [view, focusSearch]);

  useSearchShortcut(handleSearchShortcut);

  const setNavigation = (nextView: View) => {
    setView(nextView);
    if (nextView === "history") setHistoryFilter("all");
    clearNotice();
    window.requestAnimationFrame(() => {
      contentRef.current?.scrollIntoView({ behavior: "smooth", block: "start" });
      window.scrollTo({ top: 0, behavior: "smooth" });
    });
  };

  return (
    <div className="flex min-h-screen bg-transparent text-foreground">
      <ClipboardSidebar view={view} counts={counts} onNavigate={setNavigation} />

      <main className="min-w-0 flex-1">
        {view !== "settings" && (
          <header className="flex h-14 items-center justify-between px-5 md:px-8">
            <div className="flex items-center gap-3">
              <div className="flex size-8 items-center justify-center rounded-lg bg-foreground text-primary-foreground md:hidden">
                <Copy className="size-4" />
              </div>
              <span className="hidden text-xl font-semibold tracking-tight text-foreground md:inline">{title}</span>
            </div>
            <div className="flex items-center gap-2">
              <div className="relative hidden w-56 sm:block">
                <Search className="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
                <Input
                  ref={searchRef}
                  className="h-8 border-border bg-card pl-8 pr-10 text-xs shadow-none"
                  placeholder="搜索剪切板..."
                  aria-label="搜索剪切板"
                  value={query}
                  onChange={(event) => setQuery(event.target.value)}
                />
                <kbd className="absolute right-2 top-1/2 -translate-y-1/2 rounded-md border border-border bg-card px-1 text-[10px] text-muted-foreground">
                  Ctrl K
                </kbd>
              </div>
              <ActionMenu
                items={[
                  { label: "刷新历史", icon: RotateCcw, onSelect: () => { void refresh(); } },
                  { label: "清空搜索", icon: X, onSelect: () => setQuery("") },
                  { label: "清空全部历史", icon: Trash2, destructive: true, onSelect: requestClearHistory },
                ]}
              />
            </div>
          </header>
        )}

        <div ref={contentRef} className={view === "settings" ? "space-y-5 p-6 md:p-8" : "mx-auto max-w-[1440px] space-y-6 p-5 md:p-8"}>
          {visibleNotice && (
            <div className="flex items-center justify-between rounded-xl border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-800">
              <span>{visibleNotice}</span>
              <button type="button" aria-label="关闭提示" onClick={() => { clearNotice(); clearLoadError(); }}>
                <X className="size-4" />
              </button>
            </div>
          )}

          {view === "settings" ? (
            <SettingsView months={months} onClearHistory={requestClearHistory} onClearMonth={requestClearMonth} />
          ) : view === "overview" ? (
            <>
              <OverviewView
                activity={activity}
                counts={counts}
                onOpenRecent={() => { setNavigation("history"); setQuery(""); }}
              />
              <RecordListCard
                records={filteredRecords.slice(0, 10)}
                title="最近记录"
                query={query}
                emptyLabel="还没有剪切板记录"
                showType
                onToggleFavorite={handleToggleFavorite}
                onDelete={requestDelete}
              />
            </>
          ) : (
            <div className="space-y-4">
              <div className="inline-flex items-center gap-0.5 rounded-lg bg-muted/60 p-0.5" role="tablist" aria-label="历史筛选">
                {historyTabs.map((tab) => (
                  <button
                    key={tab.value}
                    type="button"
                    role="tab"
                    aria-selected={historyFilter === tab.value}
                    onClick={() => setHistoryFilter(tab.value)}
                    className={cn(
                      "flex items-center gap-1 rounded-md px-2.5 py-1 text-xs transition-colors",
                      historyFilter === tab.value
                        ? "bg-card text-foreground shadow-sm"
                        : "text-muted-foreground hover:text-foreground",
                    )}
                  >
                    {tab.label}
                    <span className="text-[11px] text-muted-foreground">{tab.count}</span>
                  </button>
                ))}
              </div>
              <RecordListCard
                records={filteredRecords}
                query={query}
                emptyLabel={historyFilter === "favorites" ? "还没有收藏记录" : "还没有剪切板记录"}
                showType={!singleTypeView}
                onToggleFavorite={handleToggleFavorite}
                onDelete={requestDelete}
              />
            </div>
          )}
        </div>
      </main>

      {confirmState && (
        <ConfirmDialog
          title={confirmState.title}
          description={confirmState.description}
          confirmLabel={confirmState.confirmLabel}
          destructive
          onConfirm={confirmState.onConfirm}
          onClose={closeConfirm}
        />
      )}
    </div>
  );
}
