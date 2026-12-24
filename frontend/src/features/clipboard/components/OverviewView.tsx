import { Clipboard, Image, Star, Type } from "lucide-react";
import type { LucideIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { ActivityChart } from "./ActivityChart";
import type { DailyActivity, RecordCounts } from "../types";

type OverviewViewProps = {
  activity: DailyActivity[];
  counts: RecordCounts;
  onOpenRecent: () => void;
};

export function OverviewView({ activity, counts, onOpenRecent }: OverviewViewProps) {
  return (
    <div className="space-y-6">
      <section aria-label="统计概览">
        <Card className="py-0">
          <CardContent className="flex flex-col divide-y divide-border/60 p-0 sm:flex-row sm:divide-x sm:divide-y-0">
            <StatItem title="全部记录" value={counts.all} icon={Clipboard} />
            <StatItem title="文本内容" value={counts.text} icon={Type} />
            <StatItem title="图片内容" value={counts.image} icon={Image} />
            <StatItem title="已收藏" value={counts.favorite} icon={Star} />
          </CardContent>
        </Card>
      </section>

      <section aria-label="复制活动">
        <div className="mb-2 flex items-center justify-between gap-2 px-1">
          <h2 className="text-sm font-semibold">复制活动</h2>
          <Button variant="outline" size="sm" className="h-8 shrink-0 text-xs" onClick={onOpenRecent}>查看全部记录</Button>
        </div>
        <Card className="py-5">
          <CardContent className="px-5"><ActivityChart activity={activity} /></CardContent>
        </Card>
      </section>
    </div>
  );
}

function StatItem({ title, value, icon: Icon }: { title: string; value: number; icon: LucideIcon }) {
  return (
    <div className="flex min-w-0 flex-1 items-center gap-3 px-5 py-4">
      <Icon className="size-4 shrink-0 text-muted-foreground" />
      <div className="min-w-0">
        <div className="truncate text-xs text-muted-foreground">{title}</div>
        <div className="mt-0.5 flex items-baseline gap-1">
          <span className="text-xl font-semibold tabular-nums tracking-tight">{value}</span>
          <span className="text-xs text-muted-foreground">条</span>
        </div>
      </div>
    </div>
  );
}
