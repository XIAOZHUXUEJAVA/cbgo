import type { LucideIcon } from "lucide-react";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";

type MetricCardProps = {
  title: string;
  value: string;
  description: string;
  icon: LucideIcon;
};

export function MetricCard({ title, value, description, icon: Icon }: MetricCardProps) {
  return (
    <Card className="gap-3 py-4 shadow-none">
      <CardHeader className="flex-row items-center justify-between gap-2 px-4 pb-0">
        <CardTitle className="text-sm font-medium text-muted-foreground">{title}</CardTitle>
        <Icon className="size-4 text-muted-foreground" />
      </CardHeader>
      <CardContent className="px-4">
        <div className="flex items-baseline justify-between gap-3">
          <div className="text-2xl font-bold tracking-tight">{value} 条</div>
          <div className="truncate text-xs text-muted-foreground">{description}</div>
        </div>
      </CardContent>
    </Card>
  );
}
