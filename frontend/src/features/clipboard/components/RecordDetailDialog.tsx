import { useEffect } from "react";
import { createPortal } from "react-dom";
import { Button } from "@/components/ui/button";
import { typeLabel } from "../utils";
import type { ClipboardRecord } from "../types";

function formatDateTime(value: string) {
  return new Date(value).toLocaleString("zh-CN", { hour12: false });
}

export function RecordDetailDialog({ record, onClose }: { record: ClipboardRecord; onClose: () => void }) {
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

  const filePaths = record.paths ?? (record.path ? [record.path] : []);
  const rows: Array<[string, string]> =
    record.type === "file"
      ? [
          ["文件", record.preview],
          ["数量", `${filePaths.length} 个文件`],
          ["位置", filePaths.join("\n") || "—"],
          ["捕获时间", formatDateTime(record.capturedAt)],
        ]
      : [
          ["文件名", record.preview],
          ["类型", typeLabel(record.type)],
          ["尺寸", record.width && record.height ? `${record.width} × ${record.height}` : "—"],
          ["捕获时间", formatDateTime(record.capturedAt)],
        ];

  return createPortal(
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/25 p-6"
      onMouseDown={(event) => {
        if (event.target === event.currentTarget) onClose();
      }}
    >
      <div role="dialog" aria-modal="true" aria-label="记录详情" className="w-full max-w-sm rounded-xl border border-border/60 bg-card p-5 shadow-xl backdrop-blur-xl">
        <h2 className="text-base font-semibold">记录详情</h2>
        <dl className="mt-4 max-h-[60vh] space-y-2.5 overflow-y-auto text-sm">
          {rows.map(([label, value]) => (
            <div className="flex justify-between gap-4" key={label}>
              <dt className="shrink-0 text-muted-foreground">{label}</dt>
              <dd className="min-w-0 whitespace-pre-line break-all text-right">{value}</dd>
            </div>
          ))}
        </dl>
        <div className="mt-5 flex justify-end">
          <Button variant="outline" size="sm" autoFocus onClick={onClose}>关闭</Button>
        </div>
      </div>
    </div>,
    document.body,
  );
}
