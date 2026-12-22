import { Clipboard, Image, Star, Type } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { ActivityChart } from "./ActivityChart";
import { MetricCard } from "./MetricCard";
import type { DailyActivity, RecordCounts } from "../types";

type OverviewViewProps = {
  activity: DailyActivity[];
  counts: RecordCounts;
  onOpenRecent: () => void;
};

export function OverviewView({ activity, counts, onOpenRecent }: OverviewViewProps) {
  return (
    <div className="space-y-6">
      <section aria-label="统计概览" className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
        <MetricCard title="全部记录" value={`${counts.all}`} description="本地历史" icon={Clipboard} />
        <MetricCard title="文本内容" value={`${counts.text}`} description={`${percentage(counts.text, counts.all)} 占全部记录`} icon={Type} />
        <MetricCard title="图片内容" value={`${counts.image}`} description={`${percentage(counts.image, counts.all)} 占全部记录`} icon={Image} />
        <MetricCard title="已收藏" value={`${counts.favorite}`} description="快速访问重要内容" icon={Star} />
      </section>

      <section aria-label="复制活动">
        <div className="mb-2 flex items-center justify-between gap-2 px-1">
          <h2 className="text-sm font-semibold">复制活动</h2>
          <Button variant="outline" size="sm" className="h-8 shrink-0 text-xs" onClick={onOpenRecent}>查看全部记录</Button>
        </div>
        <Card className="py-5 shadow-none">
          <CardContent className="px-5"><ActivityChart activity={activity} /></CardContent>
        </Card>
      </section>
    </div>
  );
}

function percentage(value: number, total: number) {
  return total ? `${Math.round((value / total) * 100)}%` : "0%";
}
