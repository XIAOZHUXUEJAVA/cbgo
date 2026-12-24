import { useState } from "react";
import { Image, Type } from "lucide-react";
import type { LucideIcon } from "lucide-react";
import { cn } from "@/lib/utils";
import type { ClipboardRecord } from "../types";
import { FileTypeIcon } from "./FileTypeIcon";

const typeIcons: Record<string, LucideIcon> = { text: Type, image: Image };

type RecordThumbnailProps = {
  record: ClipboardRecord;
  compact?: boolean;
  showIcon?: boolean;
  onClick?: () => void;
  className?: string;
};

export function RecordThumbnail({ record, compact = false, showIcon = false, onClick, className }: RecordThumbnailProps) {
  const [failed, setFailed] = useState(false);
  const isFileRecord = record.type === "file";
  const Icon = typeIcons[record.type] ?? Type;
  const iconSize = compact ? "size-9" : "size-10";

  if (record.type === "image" && record.path && !failed) {
    const naturalWidth = record.width || 4;
    const naturalHeight = record.height || 3;
    const maxWidth = compact ? 152 : 208;
    const maxHeight = compact ? 40 : 52;
    const scale = Math.min(maxWidth / naturalWidth, maxHeight / naturalHeight);
    const width = Math.max(1, Math.round(naturalWidth * scale));
    const height = Math.max(1, Math.round(naturalHeight * scale));

    const image = (
      <img
        src={`/clipboard-thumbnail/${encodeURIComponent(record.id)}`}
        alt=""
        loading="lazy"
        decoding="async"
        width={width}
        height={height}
        className="h-full w-full object-contain"
        onError={() => setFailed(true)}
      />
    );

    const iconElement = showIcon ? (
      <div className={cn("flex shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground", iconSize)}>
        <Icon className="size-4" />
      </div>
    ) : null;

    const thumbnail = onClick ? (
      <button
        type="button"
        aria-label="查看原图"
        title="点击查看原图"
        onClick={onClick}
        style={{ width, height }}
        className={cn(
          "flex shrink-0 items-center justify-center overflow-hidden rounded-lg bg-muted outline-none transition-opacity hover:opacity-80 focus-visible:ring-2 focus-visible:ring-ring/50",
          className,
        )}
      >
        {image}
      </button>
    ) : (
      <div
        style={{ width, height }}
        className={cn("flex shrink-0 items-center justify-center overflow-hidden rounded-lg bg-muted", className)}
      >
        {image}
      </div>
    );

    if (!showIcon) return thumbnail;

    return (
      <>
        {iconElement}
        {thumbnail}
      </>
    );
  }

  if (isFileRecord) {
    return <FileTypeIcon record={record} compact={compact} className={className} />;
  }

  return (
    <div className={cn("flex shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground", iconSize, className)}>
      <Icon className="size-4" />
    </div>
  );
}
