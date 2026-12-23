import { useCallback, useEffect, useRef, useState } from "react";
import { clipboardApi, subscribeToClipboardItems } from "../api";
import { mergeRecords } from "../utils";
import type { ClipboardRecord, DailyActivity, MonthActivity } from "../types";

export function useClipboardHistory() {
  const [records, setRecords] = useState<ClipboardRecord[]>([]);
  const [activity, setActivity] = useState<DailyActivity[]>([]);
  const [months, setMonths] = useState<MonthActivity[]>([]);
  const [loadError, setLoadError] = useState("");
  const mountedRef = useRef(true);

  const loadHistory = useCallback(async () => {
    try {
      const history = await clipboardApi.getHistory();
      if (!mountedRef.current) return;
      setRecords((current) => mergeRecords(current, history ?? []));
      setLoadError("");
    } catch (error) {
      console.error("加载剪切板历史失败", error);
      if (mountedRef.current) setLoadError("加载历史记录失败，请重试");
    }
  }, []);

  const loadActivity = useCallback(async () => {
    try {
      const days = await clipboardApi.getDailyActivity(7);
      if (mountedRef.current) setActivity(days ?? []);
    } catch (error) {
      console.error("加载复制活动失败", error);
    }
  }, []);

  const loadMonths = useCallback(async () => {
    try {
      const list = await clipboardApi.getHistoryMonths();
      if (mountedRef.current) setMonths(list ?? []);
    } catch (error) {
      console.error("加载历史月份失败", error);
    }
  }, []);

  useEffect(() => {
    const unsubscribe = subscribeToClipboardItems((item) => {
      if (mountedRef.current) setRecords((current) => mergeRecords(current, [item]));
    });

    void loadHistory();
    return unsubscribe;
  }, [loadHistory]);

  useEffect(() => {
    void loadActivity();
    void loadMonths();
  }, [loadActivity, loadMonths, records]);

  const toggleFavorite = useCallback(async (id: string) => {
    const favorite = await clipboardApi.toggleFavorite(id);
    setRecords((current) => current.map((item) => (item.id === id ? { ...item, favorite } : item)));
    return favorite;
  }, []);

  const deleteRecord = useCallback(async (id: string) => {
    await clipboardApi.delete(id);
    setRecords((current) => current.filter((item) => item.id !== id));
  }, []);

  const clearHistory = useCallback(async () => {
    await clipboardApi.clearHistory();
    setRecords([]);
  }, []);

  const clearMonth = useCallback(async (year: number, month: number) => {
    const deleted = await clipboardApi.clearHistoryByMonth(year, month);
    try {
      const history = await clipboardApi.getHistory();
      setRecords(history ?? []);
    } catch (error) {
      console.error("刷新剪切板历史失败", error);
    }
    return deleted ?? 0;
  }, []);

  const clearLoadError = useCallback(() => setLoadError(""), []);

  useEffect(() => () => {
    mountedRef.current = false;
  }, []);

  return { records, activity, months, loadError, refresh: loadHistory, clearLoadError, toggleFavorite, deleteRecord, clearHistory, clearMonth };
}
