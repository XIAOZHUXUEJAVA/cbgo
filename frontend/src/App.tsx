import { Copy, RotateCcw, Search, Trash2, X } from "lucide-react";
import { useEffect, useMemo, useRef, useState } from "react";
import { ActionMenu } from "@/components/ui/action-menu";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { Input } from "@/components/ui/input";
import { ClipboardSidebar } from "@/features/clipboard/components/ClipboardSidebar";
import { OverviewView } from "@/features/clipboard/components/OverviewView";
import { RecordListCard } from "@/features/clipboard/components/RecordListCard";
import { SettingsView } from "@/features/clipboard/components/SettingsView";
import { useClipboardHistory } from "@/features/clipboard/hooks/useClipboardHistory";
import { filterRecords, formatMonthLabel, getRecordCounts, getViewTitle, typeLabel } from "@/features/clipboard/utils";
import type { ClipboardRecord, View } from "@/features/clipboard/types";
import QuickClipboard from "@/features/clipboard/components/QuickClipboard";
import "./style.css";

type PendingConfirm = {
  title: string;
  description: string;
  confirmLabel: string;
  onConfirm: () => Promise<void>;
};

function App() {
  const { records, activity, months, loadError, refresh, clearLoadError, toggleFavorite, deleteRecord, clearHistory, clearMonth } = useClipboardHistory();
  const [query, setQuery] = useState("");
  const [view, setView] = useState<View>("overview");
  const [confirmState, setConfirmState] = useState<PendingConfirm | null>(null);
  const [notice, setNotice] = useState("");
  const searchRef = useRef<HTMLInputElement>(null);
  const contentRef = useRef<HTMLDivElement>(null);
  const lastContentViewRef = useRef<View>("overview");
  const [pendingSearchFocus, setPendingSearchFocus] = useState(false);

  const counts = useMemo(() => getRecordCounts(records), [records]);
  const filteredRecords = useMemo(() => filterRecords(records, view, query), [records, view, query]);
  const title = getViewTitle(view);
  const singleTypeView = view === "text" || view === "image" || view === "file";
  const visibleNotice = notice || loadError;

  useEffect(() => {
    document.body.classList.add("mica-window");
    return () => { document.body.classList.remove("mica-window"); };
  }, []);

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

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (!event.ctrlKey || event.altKey || event.shiftKey) return;
      if (event.code !== "KeyK" && event.key.toLowerCase() !== "k") return;
      event.preventDefault();
      if (view === "settings") {
        setPendingSearchFocus(true);
        setView(lastContentViewRef.current);
        return;
      }
      const input = searchRef.current;
      input?.focus();
      input?.select();
    };

    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [view]);

  const setNavigation = (nextView: View) => {
    setView(nextView);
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

  const requestDelete = (record: ClipboardRecord) => {
    const label = typeLabel(record.type);
    setConfirmState({
      title: `删除这条${label}记录？`,
      description: "删除后无法恢复。",
      confirmLabel: "删除",
      onConfirm: async () => {
        try {
          await deleteRecord(record.id);
          setNotice("记录已删除");
        } catch {
          setNotice("删除失败，请重试");
        }
      },
    });
  };

  const requestClearHistory = () => {
    setConfirmState({
      title: "清空全部历史？",
      description: "仅清空本软件记录，不影响系统剪切板历史，此操作不可撤销。",
      confirmLabel: "清空全部",
      onConfirm: async () => {
        try {
          await clearHistory();
          setNotice("历史记录已清空");
        } catch {
          setNotice("清空历史失败，请重试");
        }
      },
    });
  };

  const requestClearMonth = (month: string, count: number) => {
    const [yearPart, monthPart] = month.split("-");
    const year = Number(yearPart);
    const monthNumber = Number(monthPart);
    const label = formatMonthLabel(month);
    setConfirmState({
      title: `清空 ${label} 的历史？`,
      description: `将删除本软件中 ${label} 保存的 ${count} 条记录，不影响系统剪切板历史，此操作不可撤销。`,
      confirmLabel: "清空该月",
      onConfirm: async () => {
        try {
          const deleted = await clearMonth(year, monthNumber);
          setNotice(`已清空 ${label} 的 ${deleted} 条历史记录`);
        } catch {
          setNotice("清空历史失败，请重试");
        }
      },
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
              <button type="button" aria-label="关闭提示" onClick={() => { setNotice(""); clearLoadError(); }}>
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
                onOpenRecent={() => { setNavigation("all"); setQuery(""); }}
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
            <RecordListCard
              records={filteredRecords}
              query={query}
              emptyLabel={view === "favorites" ? "还没有收藏记录" : "还没有剪切板记录"}
              showType={!singleTypeView}
              onToggleFavorite={handleToggleFavorite}
              onDelete={requestDelete}
            />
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
          onClose={() => setConfirmState(null)}
        />
      )}
    </div>
  );
}

function Root() {
  return window.location.hash === "#/quick" ? <QuickClipboard /> : <App />;
}

export default Root;
