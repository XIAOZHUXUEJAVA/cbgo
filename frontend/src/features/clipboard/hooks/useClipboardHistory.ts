import { useCallback, useEffect, useRef, useState } from "react";
import { clipboardApi, subscribeToClipboardItems } from "../api";
import { mergeRecords } from "../utils";
import type { ClipboardRecord } from "../types";

export function useClipboardHistory() {
  const [records, setRecords] = useState<ClipboardRecord[]>([]);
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

  useEffect(() => {
    const unsubscribe = subscribeToClipboardItems((item) => {
      if (mountedRef.current) setRecords((current) => mergeRecords(current, [item]));
    });

    void loadHistory();
    return unsubscribe;
  }, [loadHistory]);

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

  const clearLoadError = useCallback(() => setLoadError(""), []);

  useEffect(() => () => {
    mountedRef.current = false;
  }, []);

  return { records, loadError, refresh: loadHistory, clearLoadError, toggleFavorite, deleteRecord, clearHistory };
}
