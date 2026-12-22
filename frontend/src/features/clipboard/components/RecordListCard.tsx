import { Archive, Copy, MoreHorizontal } from "lucide-react";
import { useState } from "react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { formatTime, typeLabel } from "../utils";
import type { ClipboardRecord } from "../types";

type RecordListCardProps = {
  records: ClipboardRecord[];
  title?: string;
  query: string;
  emptyLabel: string;
  onToggleFavorite: (record: ClipboardRecord) => void;
  onDelete: (record: ClipboardRecord) => void;
};

export function RecordListCard({
  records,
  title,
  query,
  emptyLabel,
  onToggleFavorite,
  onDelete,
}: RecordListCardProps) {
  const [openActionId, setOpenActionId] = useState<string | null>(null);

  return (
    <Card className="shadow-none">
      <CardHeader className="flex-row items-center justify-between space-y-0">
        {title ? (
          <div>
            <CardTitle className="text-base">{title}</CardTitle>
            <p className="mt-1 text-xs text-muted-foreground">最新复制的内容会显示在这里</p>
          </div>
        ) : (
          <div />
        )}
        <Badge variant="secondary" className="gap-1.5 text-xs">
          <Archive className="size-3.5" />
          共 {records.length} 条
        </Badge>
      </CardHeader>
      <CardContent className="px-0">
        <div className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-y border-border bg-muted/50 text-left text-xs text-muted-foreground">
                <th className="whitespace-nowrap px-5 py-2.5 text-left font-medium">内容</th>
                <th className="whitespace-nowrap px-4 py-2.5 text-left font-medium">类型</th>
                <th className="whitespace-nowrap px-4 py-2.5 text-left font-medium">状态</th>
                <th className="whitespace-nowrap px-4 py-2.5 text-left font-medium">时间</th>
                <th className="w-12 whitespace-nowrap px-4 py-2.5" />
              </tr>
            </thead>
            <tbody>
              {records.length === 0 ? (
                <tr>
                  <td className="px-6 py-10 text-center text-sm text-muted-foreground" colSpan={5}>
                    <div className="flex flex-col items-center gap-2">
                      <div className="flex size-10 items-center justify-center rounded-full bg-muted text-muted-foreground">
                        <Copy className="size-5" />
                      </div>
                      <span>{query ? "没有匹配的记录" : emptyLabel}</span>
                      <span className="text-xs text-muted-foreground">
                        {query ? "换个关键词试试。" : "复制文字、截图或文件后，会自动出现在这里。"}
                      </span>
                    </div>
                  </td>
                </tr>
              ) : (
                records.map((record) => (
                  <tr className="border-b border-border/70 last:border-0" key={record.id}>
                    <td className="max-w-[480px] px-5 py-2.5">
                      <div className="truncate font-medium text-foreground">{record.preview}</div>
                      {record.type === "image" && (
                        <div className="mt-1 text-xs text-muted-foreground">
                          {record.width} × {record.height} · 已保存为 PNG
                        </div>
                      )}
                    </td>
                    <td className="whitespace-nowrap px-4 py-2.5 text-muted-foreground">{typeLabel(record.type)}</td>
                    <td className="whitespace-nowrap px-4 py-2.5">
                      <Badge variant={record.favorite ? "default" : "success"} className="text-[10px]">
                        {record.favorite ? "已收藏" : "已捕获"}
                      </Badge>
                    </td>
                    <td className="whitespace-nowrap px-4 py-2.5 text-xs text-muted-foreground">{formatTime(record.capturedAt)}</td>
                    <td className="relative px-4 py-2.5">
                      <Button
                        variant="ghost"
                        size="icon"
                        className="size-8"
                        aria-label="更多操作"
                        onClick={() => setOpenActionId((current) => (current === record.id ? null : record.id))}
                      >
                        <MoreHorizontal className="size-4" />
                      </Button>
                      {openActionId === record.id && (
                        <div className="absolute right-4 top-11 z-20 w-36 rounded-md border border-border bg-card p-1 text-sm shadow-lg">
                          <button
                            className="w-full rounded px-2 py-1.5 text-left hover:bg-muted"
                            type="button"
                            onClick={() => {
                              onToggleFavorite(record);
                              setOpenActionId(null);
                            }}
                          >
                            {record.favorite ? "取消收藏" : "收藏"}
                          </button>
                          <button
                            className="w-full rounded px-2 py-1.5 text-left text-destructive hover:bg-destructive/10"
                            type="button"
                            onClick={() => {
                              onDelete(record);
                              setOpenActionId(null);
                            }}
                          >
                            删除记录
                          </button>
                        </div>
                      )}
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </CardContent>
    </Card>
  );
}
