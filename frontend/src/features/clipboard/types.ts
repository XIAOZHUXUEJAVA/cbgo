import type { LucideIcon } from "lucide-react";
import type { Item } from "../../../bindings/clipboard-manager/clipboard";
import type { DailyActivity } from "../../../bindings/clipboard-manager/storage/models";

export type ClipboardRecord = Item;
export type { DailyActivity };

export type View = "overview" | "all" | "text" | "image" | "file" | "favorites" | "settings";

export type RecordCounts = {
  all: number;
  text: number;
  image: number;
  file: number;
  favorite: number;
};

export type NavigationItem = {
  label: string;
  icon: LucideIcon;
  count?: number;
  active?: boolean;
  onClick: () => void;
};
