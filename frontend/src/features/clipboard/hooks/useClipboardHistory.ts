import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { clipboardApi, subscribeToClipboardItems, subscribeToHistoryCleaned } from "../api";
import { filterRecords, mergeRecords } from "../utils";
import type { ClipboardRecord, DailyActivity, HistoryFilter, MonthActivity, RecordCounts } from "../types";

const SEARCH_DEBOUNCE_MS = 150;
const EMPTY_COUNTS: RecordCounts = { all: 0, text: 0, image: 0, file: 0, favorite: 0 };

type UseClipboardHistoryOptions = {
  query?: string;
  filter?: HistoryFilter;
};

type SearchState = {
  key: string;
  records: ClipboardRecord[];
};

function searchKeyOf(query: string, filter: HistoryFilter) {
  return `${filter}\u0000${query}`;
}

export function useClipboardHistory({ query = "", filter = "all" }: UseClipboardHistoryOptions = {}) {
  const [records, setRecords] = useState<ClipboardRecord[]>([]);
  const [counts, setCounts] = useState<RecordCounts>(EMPTY_COUNTS);
  const [searchState, setSearchState] = useState<SearchState | null>(null);
  const [activity, setActivity] = useState<DailyActivity[]>([]);
  const [months, setMonths] = useState<MonthActivity[]>([]);
  const [loadError, setLoadError] = useState("");
  const [searchError, setSearchError] = useState("");
  const mountedRef = useRef(true);
  const searchSeqRef = useRef(0);
  const countsSeqRef = useRef(0);

  const searchQuery = query.trim();
  const searchKey = searchKeyOf(searchQuery, filter);
  const searchContextRef = useRef({ query: searchQuery, filter, key: searchKey });
  searchContextRef.current = { query: searchQuery, filter, key: searchKey };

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

  const loadCounts = useCallback(async () => {
    const seq = ++countsSeqRef.current;
    try {
      const result = await clipboardApi.getHistoryCounts();
      if (!mountedRef.current || seq !== countsSeqRef.current) return;
      setCounts(result ?? EMPTY_COUNTS);
    } catch (error) {
      console.error("加载历史统计失败", error);
    }
  }, []);

  const runSearch = useCallback(async (queryValue: string, filterValue: HistoryFilter) => {
    const seq = ++searchSeqRef.current;
    try {
      const results = await clipboardApi.searchHistory(queryValue, filterValue);
      if (!mountedRef.current || seq !== searchSeqRef.current) return;
      setSearchState({ key: searchKeyOf(queryValue, filterValue), records: results ?? [] });
      setSearchError("");
    } catch (error) {
      if (!mountedRef.current || seq !== searchSeqRef.current) return;
      console.error("搜索剪切板历史失败", error);
      setSearchError("搜索历史记录失败，请重试");
    }
  }, []);

  const refreshSearch = useCallback(() => {
    const context = searchContextRef.current;
    if (!context.query) return;
    void runSearch(context.query, context.filter);
  }, [runSearch]);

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
    searchSeqRef.current += 1;
    setSearchError("");
    if (!searchQuery) {
      setSearchState(null);
      return;
    }
    const timer = window.setTimeout(() => {
      void runSearch(searchQuery, filter);
    }, SEARCH_DEBOUNCE_MS);
    return () => window.clearTimeout(timer);
  }, [searchQuery, filter, runSearch]);

  useEffect(() => {
    const unsubscribeItems = subscribeToClipboardItems((item) => {
      if (!mountedRef.current) return;
      setRecords((current) => mergeRecords(current, [item]));
      void loadCounts();
      refreshSearch();
    });
    const unsubscribeCleaned = subscribeToHistoryCleaned((payload) => {
      if (!mountedRef.current) return;
      if (payload.removed > 0) void loadCounts();
      const removedIds = payload.removedIds ?? [];
      if (removedIds.length === 0) {
        if (payload.removed > 0) {
          void loadHistory();
          refreshSearch();
        }
        return;
      }
      const removed = new Set(removedIds);
      setRecords((current) => current.filter((item) => !removed.has(item.id)));
      setSearchState((current) => current ? { ...current, records: current.records.filter((item) => !removed.has(item.id)) } : current);
      refreshSearch();
    });

    void loadHistory();
    void loadCounts();
    return () => {
      unsubscribeItems();
      unsubscribeCleaned();
    };
  }, [loadCounts, loadHistory, refreshSearch]);

  useEffect(() => {
    void loadActivity();
    void loadMonths();
  }, [loadActivity, loadMonths, records]);

  const toggleFavorite = useCallback(async (id: string) => {
    const favorite = await clipboardApi.toggleFavorite(id);
    setRecords((current) => current.map((item) => (item.id === id ? { ...item, favorite } : item)));
    setSearchState((current) => {
      if (!current) return current;
      if (current.key === searchContextRef.current.key && searchContextRef.current.filter === "favorites" && !favorite) {
        return { ...current, records: current.records.filter((item) => item.id !== id) };
      }
      return { ...current, records: current.records.map((item) => (item.id === id ? { ...item, favorite } : item)) };
    });
    void loadCounts();
    refreshSearch();
    return favorite;
  }, [loadCounts, refreshSearch]);

  const deleteRecord = useCallback(async (id: string) => {
    await clipboardApi.delete(id);
    setRecords((current) => current.filter((item) => item.id !== id));
    setSearchState((current) => current ? { ...current, records: current.records.filter((item) => item.id !== id) } : current);
    void loadCounts();
    refreshSearch();
  }, [loadCounts, refreshSearch]);

  const clearHistory = useCallback(async () => {
    await clipboardApi.clearHistory();
    searchSeqRef.current += 1;
    setRecords([]);
    setSearchState((current) => current ? { ...current, records: [] } : current);
    setCounts(EMPTY_COUNTS);
    void loadCounts();
  }, [loadCounts]);

  const clearMonth = useCallback(async (year: number, month: number) => {
    const deleted = await clipboardApi.clearHistoryByMonth(year, month);
    try {
      const history = await clipboardApi.getHistory();
      if (mountedRef.current) setRecords(history ?? []);
    } catch (error) {
      console.error("刷新剪切板历史失败", error);
    }
    void loadCounts();
    refreshSearch();
    return deleted ?? 0;
  }, [loadCounts, refreshSearch]);

  const refresh = useCallback(async () => {
    await loadHistory();
    void loadCounts();
    refreshSearch();
  }, [loadCounts, loadHistory, refreshSearch]);

  const clearLoadError = useCallback(() => {
    setLoadError("");
    setSearchError("");
  }, []);

  const listRecords = useMemo(() => {
    if (!searchQuery) return filterRecords(records, filter, "");
    if (searchState && searchState.key === searchKey) return searchState.records;
    return filterRecords(records, filter, searchQuery);
  }, [records, filter, searchQuery, searchKey, searchState]);

  useEffect(() => () => {
    mountedRef.current = false;
  }, []);

  return {
    listRecords,
    counts,
    activity,
    months,
    loadError: loadError || searchError,
    refresh,
    clearLoadError,
    toggleFavorite,
    deleteRecord,
    clearHistory,
    clearMonth,
  };
}
