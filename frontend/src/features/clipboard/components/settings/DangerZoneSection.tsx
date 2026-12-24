import { useEffect, useState } from "react";
import { CalendarDays, Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Select } from "@/components/ui/select";
import { formatMonthLabel } from "../../utils";
import type { MonthActivity } from "../../types";
import { SettingRow } from "./SettingLayout";

type DangerZoneSectionProps = {
  months: MonthActivity[];
  onClearHistory: () => void;
  onClearMonth: (month: string, count: number) => void;
};

export function DangerZoneSection({ months, onClearHistory, onClearMonth }: DangerZoneSectionProps) {
  const [selectedMonth, setSelectedMonth] = useState("");

  useEffect(() => {
    setSelectedMonth((current) => (months.some((item) => item.month === current) ? current : months[0]?.month ?? ""));
  }, [months]);

  const selectedMonthInfo = months.find((item) => item.month === selectedMonth);
  const monthOptions = months.map((item) => ({
    value: item.month,
    label: `${formatMonthLabel(item.month)}（${item.count} 条）`,
  }));

  return (
    <>
      <SettingRow label="按月份清空" description="仅删除所选月份的本软件记录，不影响系统剪切板历史" icon={CalendarDays}>
        <div className="flex shrink-0 items-center gap-2">
          <Select
            ariaLabel="选择要清空的月份"
            className="w-44"
            value={selectedMonth}
            options={monthOptions}
            placeholder="暂无可清空月份"
            onChange={setSelectedMonth}
            disabled={months.length === 0}
          />
          <Button
            variant="outline"
            size="sm"
            className="min-w-28 shrink-0 text-destructive hover:bg-destructive/10 hover:text-destructive"
            disabled={!selectedMonthInfo}
            onClick={() => {
              if (selectedMonthInfo) onClearMonth(selectedMonthInfo.month, selectedMonthInfo.count);
            }}
          >
            <Trash2 className="size-3.5" />清空该月
          </Button>
        </div>
      </SettingRow>
      <SettingRow label="清空全部历史" description="删除全部本软件记录和受管图片，无法恢复" icon={Trash2}>
        <Button
          variant="outline"
          size="sm"
          className="min-w-28 shrink-0 text-destructive hover:bg-destructive/10 hover:text-destructive"
          onClick={onClearHistory}
        >
          <Trash2 className="size-3.5" />清空历史
        </Button>
      </SettingRow>
    </>
  );
}
