import { Events } from "@wailsio/runtime";
import { ClipboardService } from "../../../bindings/clipboard-manager/platform/windows";
import type { Item as ClipboardItem } from "../../../bindings/clipboard-manager/clipboard";
import { HistoryService } from "../../../bindings/clipboard-manager/storage";

export const clipboardApi = {
  getHistory: () => HistoryService.GetHistory(),
  getDailyActivity: (days: number) => HistoryService.GetDailyActivity(days),
  toggleFavorite: (id: string) => HistoryService.ToggleFavorite(id),
  delete: (id: string) => HistoryService.Delete(id),
  clearHistory: () => HistoryService.ClearHistory(),
  paste: (item: ClipboardItem) => ClipboardService.Paste(item),
};

export function subscribeToClipboardItems(handler: (item: ClipboardItem) => void) {
  return Events.On("clipboard:item-added", (event: { data: ClipboardItem }) => handler(event.data));
}
