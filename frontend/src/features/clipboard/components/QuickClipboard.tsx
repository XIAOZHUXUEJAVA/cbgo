import { Clipboard, File, Image, Search, Star, Type } from "lucide-react";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { ShortcutService } from "../../../../bindings/clipboard-manager/app";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import { ScrollArea } from "@/components/ui/scroll-area";
import { Separator } from "@/components/ui/separator";
import { cn } from "@/lib/utils";
import { clipboardApi } from "../api";
import { useClipboardHistory } from "../hooks/useClipboardHistory";
import { filterRecords, typeLabel } from "../utils";
import type { ClipboardRecord } from "../types";

function QuickClipboard() {
  const { records, loadError } = useClipboardHistory();
  const [query, setQuery] = useState("");
  const [selectedIndex, setSelectedIndex] = useState(0);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [error, setError] = useState("");
  const [shortcut, setShortcut] = useState("Ctrl+Shift+M");
  const searchRef = useRef<HTMLInputElement>(null);

  const filteredRecords = useMemo(() => filterRecords(records, "all", query), [records, query]);

  useEffect(() => {
    searchRef.current?.focus();
    void ShortcutService.GetShortcut().then((value) => {
      if (value) setShortcut(value);
    });
  }, []);

  useEffect(() => {
    setSelectedIndex((index) => Math.min(index, Math.max(filteredRecords.length - 1, 0)));
  }, [filteredRecords.length]);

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
      if (event.ctrlKey && event.key.toLowerCase() === "k") {
        event.preventDefault();
        searchRef.current?.focus();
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

    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [filteredRecords, selectedIndex, pasteRecord]);

  return (
    <div className="flex h-screen flex-col overflow-hidden bg-background text-foreground">
      <div className="border-b border-border bg-card px-4 pb-3 pt-4">
        <div className="relative">
          <Search className="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
          <Input ref={searchRef} value={query} onChange={(event) => setQuery(event.target.value)} placeholder="搜索剪切板..." className="h-9 border-border bg-background pl-8 pr-14 text-xs shadow-none" />
          <kbd className="absolute right-2 top-1/2 -translate-y-1/2 rounded border border-border bg-card px-1.5 py-0.5 text-[10px] text-muted-foreground">Ctrl K</kbd>
        </div>
      </div>

      <div className="flex items-center justify-between px-4 py-2.5 text-xs text-muted-foreground"><span>最近记录</span><Badge variant="secondary">{filteredRecords.length}</Badge></div>
      <Separator />
      <ScrollArea className="min-h-0 flex-1 px-3">
        <div className="space-y-2 py-3">
          {filteredRecords.length === 0 ? (
            <div className="flex flex-col items-center gap-2 py-16 text-center text-muted-foreground">
              <Clipboard className="size-8 text-muted-foreground/60" />
              <span className="text-sm">{query ? "没有匹配的记录" : "还没有剪切板记录"}</span>
              <span className="text-xs text-muted-foreground">复制文字或图片后，会出现在这里。</span>
            </div>
          ) : (
            filteredRecords.map((record, index) => (
              <button
                key={record.id}
                type="button"
                onClick={() => { void pasteRecord(record); }}
                className={cn(
                  "group w-full rounded-lg border bg-card p-3 text-left shadow-sm transition-colors",
                  index === selectedIndex ? "border-foreground ring-1 ring-ring/20" : "border-border hover:border-ring",
                  busyId === record.id && "cursor-wait opacity-60",
                )}
              >
                <div className="flex items-start gap-3">
                  <div className={cn("mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-md", record.type === "text" ? "bg-muted text-muted-foreground" : record.type === "image" ? "bg-muted text-muted-foreground" : "bg-muted text-muted-foreground")}>
                    {record.type === "text" ? <Type className="size-4" /> : record.type === "image" ? <Image className="size-4" /> : <File className="size-4" />}
                  </div>
                  <div className="min-w-0 flex-1">
                    <div className="line-clamp-3 break-words text-sm text-foreground">{record.preview}</div>
                    <div className="mt-2 flex items-center gap-2 text-[11px] text-muted-foreground">
                      <span>{typeLabel(record.type)}</span>
                      {record.type === "image" && record.width && record.height && <><span>·</span><span>{record.width} × {record.height}</span></>}
                      {record.favorite && <><span>·</span><Star className="size-3 fill-amber-400 text-amber-400" /></>}
                    </div>
                  </div>
                </div>
              </button>
            ))
          )}
        </div>
      </ScrollArea>
      {(error || loadError) && <div className="border-t border-destructive/20 bg-destructive/10 px-4 py-2 text-xs text-destructive">{error || loadError}</div>}
      <div className="flex items-center justify-between border-t border-border bg-card px-4 py-2 text-[11px] text-muted-foreground"><span>↑↓ 选择 · Enter 粘贴 · Esc 关闭</span><span>{shortcut.split("+").map((part) => part === "Super" ? "Meta" : part).join(" + ")}</span></div>
    </div>
  );
}

export default QuickClipboard;
