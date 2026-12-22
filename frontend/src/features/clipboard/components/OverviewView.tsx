import { Clipboard, Image, Star, Type } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { ActivityChart } from "./ActivityChart";
import { MetricCard } from "./MetricCard";
import type { ClipboardRecord, RecordCounts } from "../types";

type OverviewViewProps = {
  records: ClipboardRecord[];
  counts: RecordCounts;
  onOpenRecent: () => void;
};

export function OverviewView({ records, counts, onOpenRecent }: OverviewViewProps) {
  return (
    <div className="space-y-5">
      <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
        <MetricCard title="全部记录" value={`${counts.all}`} description="本地历史" trend={counts.all ? "+" : "—"} icon={Clipboard} />
        <MetricCard title="文本内容" value={`${counts.text}`} description={`${percentage(counts.text, counts.all)} 占全部记录`} trend="" icon={Type} />
        <MetricCard title="图片内容" value={`${counts.image}`} description={`${percentage(counts.image, counts.all)} 占全部记录`} trend="" icon={Image} />
        <MetricCard title="已收藏" value={`${counts.favorite}`} description="快速访问重要内容" trend="" icon={Star} />
      </div>

      <Card className="gap-4 py-5 shadow-none">
        <CardHeader className="flex-row items-start justify-between gap-4 space-y-0 px-5">
          <div>
            <CardTitle className="text-base">复制活动</CardTitle>
            <p className="mt-1 text-sm text-muted-foreground">最近 7 天的剪切板使用情况</p>
          </div>
          <Button variant="outline" size="sm" className="h-8 shrink-0 text-xs" onClick={onOpenRecent}>查看全部记录</Button>
        </CardHeader>
        <CardContent className="px-5"><ActivityChart records={records} /></CardContent>
      </Card>
    </div>
  );
}

function percentage(value: number, total: number) {
  return total ? `${Math.round((value / total) * 100)}%` : "0%";
}
