import type { ClipboardRecord, RecordCounts, View } from "./types";

export const MAX_HISTORY_RECORDS = 100;

export function mergeRecords(current: ClipboardRecord[], incoming: ClipboardRecord[]) {
  const byId = new Map<string, ClipboardRecord>();

  for (const item of incoming) byId.set(item.id, item);
  for (const item of current) byId.set(item.id, item);

  return Array.from(byId.values())
    .sort((a, b) => Date.parse(b.capturedAt) - Date.parse(a.capturedAt))
    .slice(0, MAX_HISTORY_RECORDS);
}

export function getRecordCounts(records: ClipboardRecord[]): RecordCounts {
  return records.reduce<RecordCounts>(
    (counts, record) => {
      counts.all += 1;
      if (record.type === "text") counts.text += 1;
      if (record.type === "image") counts.image += 1;
      if (record.type === "file") counts.file += 1;
      if (record.favorite) counts.favorite += 1;
      return counts;
    },
    { all: 0, text: 0, image: 0, file: 0, favorite: 0 },
  );
}

export function filterRecords(records: ClipboardRecord[], view: View, query: string) {
  const visibleRecords =
    view === "text" || view === "image" || view === "file"
      ? records.filter((record) => record.type === view)
      : view === "favorites"
        ? records.filter((record) => record.favorite)
        : records;
  const normalizedQuery = query.trim().toLowerCase();

  if (!normalizedQuery) return visibleRecords;
  return visibleRecords.filter((record) => `${record.preview} ${record.type} ${record.paths?.join(" ") ?? ""}`.toLowerCase().includes(normalizedQuery));
}

export function typeLabel(type: string) {
  return type === "text" ? "文本" : type === "image" ? "图片" : "文件";
}

export function formatMonthLabel(month: string) {
  const [year, monthPart] = month.split("-");
  const monthNumber = Number(monthPart);
  if (!year || Number.isNaN(monthNumber)) return month;
  return `${year}年${monthNumber}月`;
}

export function formatTime(value: string) {
  return new Date(value).toLocaleTimeString("zh-CN", { hour: "2-digit", minute: "2-digit" });
}

export function formatDateTime(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  const pad = (part: number) => String(part).padStart(2, "0");
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

export function errorMessage(error: unknown): string {
  const message = error instanceof Error ? error.message : String(error);
  return message.replace(/^Error:\s*/i, "");
}

export function getViewTitle(view: View) {
  if (view === "settings") return "设置";
  if (view === "overview") return "剪切板概览";
  if (view === "all") return "全部记录";
  if (view === "favorites") return "收藏";
  return `${typeLabel(view)}记录`;
}
