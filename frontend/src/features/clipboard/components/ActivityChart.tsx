import type { ClipboardRecord } from "../types";

export function ActivityChart({ records }: { records: ClipboardRecord[] }) {
  const days = Array.from({ length: 7 }, (_, offset) => {
    const date = new Date();
    date.setHours(0, 0, 0, 0);
    date.setDate(date.getDate() - (6 - offset));
    return date;
  });
  const counts = days.map((day) => {
    const nextDay = new Date(day);
    nextDay.setDate(nextDay.getDate() + 1);
    return records.filter((record) => {
      const capturedAt = new Date(record.capturedAt).getTime();
      return Number.isFinite(capturedAt) && capturedAt >= day.getTime() && capturedAt < nextDay.getTime();
    }).length;
  });
  const max = Math.max(...counts, 1);

  return (
    <div className="mt-2">
      <div className="relative h-52 border-b border-l border-border bg-[linear-gradient(to_bottom,transparent_24%,var(--border)_25%,transparent_26%,transparent_49%,var(--border)_50%,transparent_51%,transparent_74%,var(--border)_75%,transparent_76%)]">
        <div className="absolute inset-x-4 bottom-0 top-3 flex items-end justify-around gap-3 sm:gap-8">
          {counts.map((count, index) => (
            <div className="flex h-full flex-1 items-end justify-center" key={days[index].toISOString()}>
              <div className="w-full max-w-16 rounded-t-md bg-foreground/80 transition-[height]" style={{ height: `${count ? Math.max((count / max) * 88, 5) : 0}%` }} title={`${count} 条记录`} />
            </div>
          ))}
        </div>
      </div>
      <div className="mt-2 flex justify-around gap-3 text-[11px] text-muted-foreground sm:gap-8">
        {days.map((day) => <span key={day.toISOString()}>{new Intl.DateTimeFormat("zh-CN", { month: "numeric", day: "numeric" }).format(day)}</span>)}
      </div>
      {records.length === 0 && <p className="mt-3 text-center text-xs text-muted-foreground">复制内容后，这里会显示活动趋势。</p>}
    </div>
  );
}
