import { Events } from "@wailsio/runtime";
import { ClipboardService } from "../../../bindings/cbgo/platform/windows";
import type { Item as ClipboardItem } from "../../../bindings/cbgo/clipboard";
import { HistoryService } from "../../../bindings/cbgo/storage";

export const clipboardApi = {
  getHistory: () => HistoryService.GetHistory(),
  getDailyActivity: (days: number) => HistoryService.GetDailyActivity(days),
  getHistoryMonths: () => HistoryService.GetHistoryMonths(),
  toggleFavorite: (id: string) => HistoryService.ToggleFavorite(id),
  delete: (id: string) => HistoryService.Delete(id),
  clearHistory: () => HistoryService.ClearHistory(),
  clearHistoryByMonth: (year: number, month: number) => HistoryService.ClearHistoryByMonth(year, month),
  paste: (item: ClipboardItem) => ClipboardService.Paste(item),
};

export function subscribeToClipboardItems(handler: (item: ClipboardItem) => void) {
  return Events.On("clipboard:item-added", (event: { data: ClipboardItem }) => handler(event.data));
}
