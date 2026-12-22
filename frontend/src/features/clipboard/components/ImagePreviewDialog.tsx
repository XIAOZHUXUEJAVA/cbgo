import { useEffect, useState } from "react";
import { createPortal } from "react-dom";
import { X } from "lucide-react";
import type { ClipboardRecord } from "../types";

export function ImagePreviewDialog({ record, onClose }: { record: ClipboardRecord; onClose: () => void }) {
  const [error, setError] = useState(false);

  useEffect(() => {
    const previous = document.activeElement as HTMLElement | null;
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key !== "Escape") return;
      event.preventDefault();
      onClose();
    };
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("keydown", onKeyDown);
      previous?.focus();
    };
  }, [onClose]);

  return createPortal(
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/70 p-8"
      onMouseDown={(event) => {
        if (event.target === event.currentTarget) onClose();
      }}
    >
      <button
        type="button"
        aria-label="关闭预览"
        onClick={onClose}
        className="absolute right-4 top-4 flex size-9 items-center justify-center rounded-lg bg-white/10 text-white transition-colors hover:bg-white/20"
      >
        <X className="size-5" />
      </button>
      {error ? (
        <p className="rounded-lg bg-card px-4 py-3 text-sm text-muted-foreground">图片文件不存在或无法读取</p>
      ) : (
        <img
          src={`/clipboard-image/${encodeURIComponent(record.id)}`}
          alt={record.preview}
          onError={() => setError(true)}
          className="max-h-[85vh] max-w-[90vw] rounded-lg bg-card object-contain shadow-2xl"
        />
      )}
    </div>,
    document.body,
  );
}
