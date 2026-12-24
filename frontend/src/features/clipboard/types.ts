import type { LucideIcon } from "lucide-react";
import type { Item } from "../../../bindings/cbgo/clipboard";
import type { DailyActivity, HistoryCounts, MonthActivity } from "../../../bindings/cbgo/storage/models";

export type ClipboardRecord = Item;
export type { DailyActivity, HistoryCounts, MonthActivity };

export type View = "overview" | "history" | "settings";

export type HistoryFilter = "all" | "text" | "image" | "file" | "favorites";

export type RecordCounts = HistoryCounts;

export type NavigationItem = {
  label: string;
  icon: LucideIcon;
  count?: number;
  active?: boolean;
  onClick: () => void;
};
