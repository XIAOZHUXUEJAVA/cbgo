import { useRef, useState } from "react";
import { Copy, Info, Star, Trash2 } from "lucide-react";
import { ActionMenu } from "@/components/ui/action-menu";
import type { ActionMenuItem } from "@/components/ui/action-menu";
import { ImagePreviewDialog } from "./ImagePreviewDialog";
import { RecordDetailDialog } from "./RecordDetailDialog";
import { RecordThumbnail } from "./RecordThumbnail";
import { useWindowVirtualRange } from "../hooks/useVirtualRange";
import { formatDateTime, formatFileSize, typeLabel } from "../utils";
import type { ClipboardRecord } from "../types";

const ROW_HEIGHT = 72;

function imageMeta(record: ClipboardRecord) {
  const extension = record.path?.split(".").pop()?.toUpperCase();
  const parts: string[] = [];
  if (extension) parts.push(extension);
  if (record.width && record.height) parts.push(`${record.width} × ${record.height}`);
  const size = formatFileSize(record.size ?? 0);
  if (size) parts.push(size);
  return parts.join(" · ") || "图片";
}

type RecordListCardProps = {
  records: ClipboardRecord[];
  title?: string;
  query: string;
  emptyLabel: string;
  showType?: boolean;
  onToggleFavorite: (record: ClipboardRecord) => void;
  onDelete: (record: ClipboardRecord) => void;
};

export function RecordListCard({
  records,
  title,
  query,
  emptyLabel,
  showType = true,
  onToggleFavorite,
  onDelete,
}: RecordListCardProps) {
  const [previewRecord, setPreviewRecord] = useState<ClipboardRecord | null>(null);
  const [detailRecord, setDetailRecord] = useState<ClipboardRecord | null>(null);
  const listRef = useRef<HTMLDivElement>(null);
  const range = useWindowVirtualRange(listRef, records.length, ROW_HEIGHT);
  const start = Math.min(range.start, records.length);
  const end = Math.min(range.end, records.length);
  const visibleRecords = records.slice(start, end);

  return (
    <div>
      {title && (
        <h2 className="mb-2 px-1 text-sm font-semibold">{title}</h2>
      )}

      <div ref={listRef} className="overflow-hidden rounded-2xl border border-border/60 bg-card shadow-card">
        {records.length === 0 ? (
          <div className="flex flex-col items-center gap-2 px-6 py-12 text-center">
            <div className="flex size-10 items-center justify-center rounded-lg bg-muted text-muted-foreground">
              <Copy className="size-5" />
            </div>
            <span className="text-sm text-muted-foreground">{query ? "没有匹配的记录" : emptyLabel}</span>
            <span className="text-xs text-muted-foreground">
              {query ? "换个关键词试试。" : "复制文字、截图或文件后，会自动出现在这里。"}
            </span>
          </div>
        ) : (
          <>
            {start > 0 && <div aria-hidden style={{ height: start * ROW_HEIGHT }} />}
            <div className="divide-y divide-border/60">
              {visibleRecords.map((record) => {
                const isImage = record.type === "image";
                const isFile = record.type === "file";
                const fileSize = isFile ? formatFileSize(record.size ?? 0) : "";
                const showMeta = !isImage && (showType || record.favorite || fileSize !== "");
                const items: ActionMenuItem[] = [
                  {
                    label: record.favorite ? "取消收藏" : "收藏",
                    icon: Star,
                    onSelect: () => onToggleFavorite(record),
                  },
                  ...(isImage || isFile
                    ? [{ label: "详情", icon: Info, onSelect: () => setDetailRecord(record) }]
                    : []),
                  {
                    label: "删除记录",
                    icon: Trash2,
                    destructive: true,
                    onSelect: () => onDelete(record),
                  },
                ];

                return (
                  <div className="flex h-[72px] items-center gap-3 px-4 transition-colors hover:bg-foreground/[0.03]" key={record.id}>
                    <RecordThumbnail record={record} showIcon onClick={isImage ? () => setPreviewRecord(record) : undefined} />
                    <div className="min-w-0 flex-1">
                      {isImage ? (
                        <div className="flex items-center gap-1.5">
                          <span className="truncate text-xs text-muted-foreground">{imageMeta(record)}</span>
                          {record.favorite && <Star className="size-3 shrink-0 fill-amber-400 text-amber-400" />}
                        </div>
                      ) : (
                        <>
                          <div className="truncate text-sm font-medium text-foreground">{record.preview}</div>
                          {showMeta && (
                            <div className="mt-1 flex items-center gap-1.5">
                              {showType && (
                                <span className="rounded-md bg-muted px-1.5 py-0.5 text-[11px] font-medium leading-none text-muted-foreground">
                                  {typeLabel(record.type)}
                                </span>
                              )}
                              {fileSize && <span className="truncate text-xs text-muted-foreground">{fileSize}</span>}
                              {record.favorite && <Star className="size-3 fill-amber-400 text-amber-400" />}
                            </div>
                          )}
                        </>
                      )}
                    </div>
                    <span className="shrink-0 text-xs text-muted-foreground">{formatDateTime(record.capturedAt)}</span>
                    <ActionMenu items={items} />
                  </div>
                );
              })}
            </div>
            {end < records.length && <div aria-hidden style={{ height: (records.length - end) * ROW_HEIGHT }} />}
          </>
        )}
      </div>

      {previewRecord && <ImagePreviewDialog record={previewRecord} onClose={() => setPreviewRecord(null)} />}
      {detailRecord && <RecordDetailDialog record={detailRecord} onClose={() => setDetailRecord(null)} />}
    </div>
  );
}
