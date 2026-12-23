import { useState } from "react";
import { X } from "lucide-react";
import { Dialog } from "@/components/ui/dialog";
import type { ClipboardRecord } from "../types";

export function ImagePreviewDialog({ record, onClose }: { record: ClipboardRecord; onClose: () => void }) {
  const [error, setError] = useState(false);

  return (
    <Dialog onClose={onClose} backdropClassName="bg-black/70 p-8">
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
    </Dialog>
  );
}
