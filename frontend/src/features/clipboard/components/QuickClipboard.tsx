import { Clipboard, Search, Star, X } from "lucide-react";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Window } from "@wailsio/runtime";
import { ShortcutService } from "../../../../bindings/cbgo/app";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import { cn } from "@/lib/utils";
import { clipboardApi } from "../api";
import { useClipboardHistory } from "../hooks/useClipboardHistory";
import { useElementVirtualRange } from "../hooks/useVirtualRange";
import { filterRecords, formatTime, typeLabel } from "../utils";
import type { CSSProperties } from "react";
import type { ClipboardRecord } from "../types";
import { RecordThumbnail } from "./RecordThumbnail";

const ROW_HEIGHT = 80;
const ROW_GAP = 8;
const ROW_PITCH = ROW_HEIGHT + ROW_GAP;
const LIST_PADDING_TOP = 4;

function QuickClipboard() {
  const { records, loadError } = useClipboardHistory();
  const [query, setQuery] = useState("");
  const [listMode, setListMode] = useState<"all" | "favorites">("all");
  const [selectedIndex, setSelectedIndex] = useState(0);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [error, setError] = useState("");
  const [shortcut, setShortcut] = useState("Ctrl+Shift+M");
  const searchRef = useRef<HTMLInputElement>(null);
  const listRef = useRef<HTMLDivElement>(null);

  const filteredRecords = useMemo(() => filterRecords(records, listMode, query), [records, listMode, query]);
  const range = useElementVirtualRange(listRef, filteredRecords.length, ROW_HEIGHT, ROW_GAP, LIST_PADDING_TOP);
  const start = Math.min(range.start, filteredRecords.length);
  const end = Math.min(range.end, filteredRecords.length);
  const visibleRecords = filteredRecords.slice(start, end);
  const focusSearch = useCallback(() => {
    const input = searchRef.current;
    if (!input) return;
    input.focus();
    input.select();
  }, []);

  useEffect(() => {
    document.body.classList.add("mica-window");
    focusSearch();
    window.addEventListener("focus", focusSearch);
    void ShortcutService.GetShortcut().then((value) => {
      if (value) setShortcut(value);
    });
    return () => {
      document.body.classList.remove("mica-window");
      window.removeEventListener("focus", focusSearch);
    };
  }, [focusSearch]);

  useEffect(() => {
    setSelectedIndex((index) => Math.min(index, Math.max(filteredRecords.length - 1, 0)));
  }, [filteredRecords.length]);

  useEffect(() => {
    const container = listRef.current;
    if (!container || filteredRecords.length === 0) return;
    const rowTop = LIST_PADDING_TOP + selectedIndex * ROW_PITCH;
    const rowBottom = rowTop + ROW_HEIGHT;
    const viewTop = container.scrollTop;
    const viewBottom = viewTop + container.clientHeight;
    if (rowTop < viewTop) {
      container.scrollTop = rowTop - LIST_PADDING_TOP;
    } else if (rowBottom > viewBottom) {
      container.scrollTop = rowBottom - container.clientHeight;
    }
  }, [selectedIndex, filteredRecords.length]);

  const pasteRecord = useCallback(async (record: ClipboardRecord) => {
    if (busyId) return;

    setBusyId(record.id);
    setError("");
    try {
      await clipboardApi.paste(record);
    } catch {
      setError("写入剪切板失败，请重试");
    } finally {
      setBusyId(null);
    }
  }, [busyId]);

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.ctrlKey && !event.altKey && !event.shiftKey && (event.code === "KeyK" || event.key.toLowerCase() === "k")) {
        event.preventDefault();
        event.stopPropagation();
        focusSearch();
        return;
      }
      if (event.key === "ArrowDown") {
        event.preventDefault();
        setSelectedIndex((index) => Math.min(index + 1, Math.max(filteredRecords.length - 1, 0)));
      } else if (event.key === "ArrowUp") {
        event.preventDefault();
        setSelectedIndex((index) => Math.max(index - 1, 0));
      } else if (event.key === "Enter" && filteredRecords[selectedIndex]) {
        event.preventDefault();
        void pasteRecord(filteredRecords[selectedIndex]);
      }
    };

    window.addEventListener("keydown", onKeyDown, true);
    return () => window.removeEventListener("keydown", onKeyDown, true);
  }, [filteredRecords, selectedIndex, pasteRecord, focusSearch]);

  return (
    <div className="flex h-screen flex-col overflow-hidden bg-transparent text-foreground">
      <div
        className="flex h-8 shrink-0 items-center justify-end px-2 pt-1"
        style={{ "--wails-draggable": "drag" } as CSSProperties}
      >
        <button
          type="button"
          aria-label="关闭"
          className="flex size-6 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
          style={{ "--wails-draggable": "no-drag" } as CSSProperties}
          onClick={() => { void Window.Hide(); }}
        >
          <X className="size-3.5" />
        </button>
      </div>

      <div className="px-4 pb-3 pt-0">
        <div className="relative">
          <Search className="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
          <Input ref={searchRef} value={query} onChange={(event) => setQuery(event.target.value)} placeholder="搜索剪切板..." className="h-9 border-border/60 bg-card pl-8 pr-14 text-xs shadow-none" />
          <kbd className="absolute right-2 top-1/2 -translate-y-1/2 rounded-md border border-border/70 bg-transparent px-1.5 py-0.5 text-[10px] text-muted-foreground">Ctrl K</kbd>
        </div>
      </div>

      <div className="flex items-center justify-between px-4 py-2 text-xs">
        <div className="flex items-center gap-0.5 rounded-lg bg-muted/60 p-0.5">
          <button
            type="button"
            onClick={() => { setListMode("all"); setSelectedIndex(0); }}
            className={cn(
              "rounded-md px-2 py-1 text-xs transition-colors",
              listMode === "all" ? "bg-card text-foreground shadow-sm" : "text-muted-foreground hover:text-foreground",
            )}
          >
            最近记录
          </button>
          <button
            type="button"
            onClick={() => { setListMode("favorites"); setSelectedIndex(0); }}
            className={cn(
              "flex items-center gap-1 rounded-md px-2 py-1 text-xs transition-colors",
              listMode === "favorites" ? "bg-card text-foreground shadow-sm" : "text-muted-foreground hover:text-foreground",
            )}
          >
            <Star className={cn("size-3", listMode === "favorites" && "fill-amber-400 text-amber-400")} />
            收藏
          </button>
        </div>
        <Badge variant="secondary">{filteredRecords.length}</Badge>
      </div>
      <div ref={listRef} className="min-h-0 flex-1 overflow-y-auto">
        <div className="px-3 pb-3 pt-1">
          {filteredRecords.length === 0 ? (
            <div className="flex flex-col items-center gap-2 rounded-xl border border-border/60 bg-card py-12 text-center text-muted-foreground">
              <Clipboard className="size-8 text-muted-foreground/60" />
              <span className="text-sm">{query ? "没有匹配的记录" : listMode === "favorites" ? "还没有收藏记录" : "还没有剪切板记录"}</span>
              <span className="text-xs text-muted-foreground">
                {listMode === "favorites" ? "在主窗口收藏常用记录后，会出现在这里。" : "复制文字、图片或文件后，会出现在这里。"}
              </span>
            </div>
          ) : (
            <>
              {start > 0 && <div aria-hidden style={{ height: start * ROW_PITCH }} />}
              <div className="flex flex-col gap-2">
                {visibleRecords.map((record, offset) => {
                  const index = start + offset;
                  return (
                    <button
                      key={record.id}
                      type="button"
                      onClick={() => { void pasteRecord(record); }}
                      className={cn(
                        "group relative flex h-20 w-full items-center gap-3 overflow-hidden rounded-xl border border-border/60 bg-card px-3 text-left transition-colors",
                        index === selectedIndex
                          ? "border-primary/30 bg-muted before:absolute before:inset-y-2 before:left-0 before:w-[3px] before:rounded-r-full before:bg-primary"
                          : "hover:bg-muted/60",
                        busyId === record.id && "cursor-wait opacity-60",
                      )}
                    >
                      <RecordThumbnail record={record} compact showIcon />
                      {record.type !== "image" ? (
                        <div className="min-w-0 flex-1">
                          <div className="line-clamp-2 break-words text-sm text-foreground">{record.preview}</div>
                          <div className="mt-0.5 flex items-center gap-2 text-[11px] text-muted-foreground">
                            <span>{typeLabel(record.type)}</span>
                            {record.favorite && <><span>·</span><Star className="size-3 fill-amber-400 text-amber-400" /></>}
                          </div>
                        </div>
                      ) : (
                        <div className="min-w-0 flex-1" />
                      )}
                      <span className="shrink-0 text-xs text-muted-foreground">{formatTime(record.capturedAt)}</span>
                    </button>
                  );
                })}
              </div>
              {end < filteredRecords.length && <div aria-hidden style={{ height: (filteredRecords.length - end) * ROW_PITCH }} />}
            </>
          )}
        </div>
      </div>
      {(error || loadError) && <div className="border-t border-destructive/20 bg-destructive/10 px-4 py-2 text-xs text-destructive">{error || loadError}</div>}
      <div className="flex items-center justify-between border-t border-border/60 px-4 py-2 text-[11px] text-muted-foreground"><span>↑↓ 选择 · Enter 粘贴 · Esc 关闭</span><span>{shortcut.split("+").map((part) => part === "Super" ? "Meta" : part).join(" + ")}</span></div>
    </div>
  );
}

export default QuickClipboard;
