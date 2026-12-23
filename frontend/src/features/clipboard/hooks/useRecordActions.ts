import { useState } from "react";
import { formatMonthLabel, typeLabel } from "../utils";
import type { ClipboardRecord } from "../types";

type PendingConfirm = {
  title: string;
  description: string;
  confirmLabel: string;
  onConfirm: () => Promise<void>;
};

type RecordActionsOptions = {
  toggleFavorite: (id: string) => Promise<unknown>;
  deleteRecord: (id: string) => Promise<void>;
  clearHistory: () => Promise<void>;
  clearMonth: (year: number, month: number) => Promise<number>;
};

export function useRecordActions({ toggleFavorite, deleteRecord, clearHistory, clearMonth }: RecordActionsOptions) {
  const [confirmState, setConfirmState] = useState<PendingConfirm | null>(null);
  const [notice, setNotice] = useState("");

  const handleToggleFavorite = async (record: ClipboardRecord) => {
    try {
      await toggleFavorite(record.id);
    } catch {
      setNotice("收藏状态更新失败");
    }
  };

  const requestDelete = (record: ClipboardRecord) => {
    const label = typeLabel(record.type);
    setConfirmState({
      title: `删除这条${label}记录？`,
      description: "删除后无法恢复。",
      confirmLabel: "删除",
      onConfirm: async () => {
        try {
          await deleteRecord(record.id);
          setNotice("记录已删除");
        } catch {
          setNotice("删除失败，请重试");
        }
      },
    });
  };

  const requestClearHistory = () => {
    setConfirmState({
      title: "清空全部历史？",
      description: "仅清空本软件记录，不影响系统剪切板历史，此操作不可撤销。",
      confirmLabel: "清空全部",
      onConfirm: async () => {
        try {
          await clearHistory();
          setNotice("历史记录已清空");
        } catch {
          setNotice("清空历史失败，请重试");
        }
      },
    });
  };

  const requestClearMonth = (month: string, count: number) => {
    const [yearPart, monthPart] = month.split("-");
    const year = Number(yearPart);
    const monthNumber = Number(monthPart);
    const label = formatMonthLabel(month);
    setConfirmState({
      title: `清空 ${label} 的历史？`,
      description: `将删除本软件中 ${label} 保存的 ${count} 条记录，不影响系统剪切板历史，此操作不可撤销。`,
      confirmLabel: "清空该月",
      onConfirm: async () => {
        try {
          const deleted = await clearMonth(year, monthNumber);
          setNotice(`已清空 ${label} 的 ${deleted} 条历史记录`);
        } catch {
          setNotice("清空历史失败，请重试");
        }
      },
    });
  };

  return {
    confirmState,
    closeConfirm: () => setConfirmState(null),
    notice,
    clearNotice: () => setNotice(""),
    handleToggleFavorite,
    requestDelete,
    requestClearHistory,
    requestClearMonth,
  };
}
