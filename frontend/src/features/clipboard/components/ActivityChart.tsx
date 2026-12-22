import type { DailyActivity } from "../types";

function niceScale(maxValue: number) {
  if (maxValue <= 0) return { max: 4, ticks: [0, 1, 2, 3, 4] };
  const rawStep = maxValue / 4;
  const magnitude = 10 ** Math.floor(Math.log10(rawStep));
  let step = 1;
  if (magnitude >= 1) {
    const normalized = rawStep / magnitude;
    const factor = normalized <= 1 ? 1 : normalized <= 2 ? 2 : normalized <= 5 ? 5 : 10;
    step = Math.max(1, Math.round(factor * magnitude));
  }
  const max = Math.ceil(maxValue / step) * step;
  const ticks: number[] = [];
  for (let value = 0; value <= max; value += step) ticks.push(value);
  return { max, ticks };
}

function dayLabel(date: string) {
  const [, month, day] = date.split("-");
  return `${Number(month)}/${Number(day)}`;
}

export function ActivityChart({ activity }: { activity: DailyActivity[] }) {
  const scale = niceScale(Math.max(...activity.map((day) => day.count), 0));
  const columns = `repeat(${Math.max(activity.length, 1)}, minmax(0, 1fr))`;
  const hasData = activity.some((day) => day.count > 0);

  return (
    <div className="mt-2" role="img" aria-label="最近 7 天复制活动">
      <div className="flex gap-3">
        <div className="relative h-52 w-7 shrink-0" aria-hidden="true">
          {scale.ticks.map((tick) => (
            <span
              key={tick}
              className="absolute right-0 translate-y-1/2 text-[11px] leading-none tabular-nums text-muted-foreground"
              style={{ bottom: `${(tick / scale.max) * 100}%` }}
            >
              {tick}
            </span>
          ))}
        </div>
        <div className="min-w-0 flex-1">
          <div className="relative h-52 border-b border-border">
            {scale.ticks.slice(1).map((tick) => (
              <div
                key={tick}
                className="pointer-events-none absolute inset-x-0 border-t border-border/60"
                style={{ bottom: `${(tick / scale.max) * 100}%` }}
              />
            ))}
            <div className="absolute inset-0 grid items-end" style={{ gridTemplateColumns: columns }}>
              {activity.map((day) => (
                <div key={day.date} className="flex h-full items-end justify-center px-1.5">
                  <div
                    className="w-full max-w-14 rounded-t-md bg-foreground/80 transition-[height]"
                    style={{ height: `${day.count ? Math.max((day.count / scale.max) * 100, 1.5) : 0}%` }}
                    title={`${dayLabel(day.date)}：${day.count} 条记录`}
                  />
                </div>
              ))}
            </div>
          </div>
          <div className="mt-2 grid text-center text-[11px] text-muted-foreground" style={{ gridTemplateColumns: columns }}>
            {activity.map((day) => (
              <span key={day.date} className="whitespace-nowrap">{dayLabel(day.date)}</span>
            ))}
          </div>
        </div>
      </div>
      {activity.length > 0 && !hasData && <p className="mt-3 text-center text-xs text-muted-foreground">复制内容后，这里会显示活动趋势。</p>}
    </div>
  );
}
