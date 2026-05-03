/**
 * Dashboard Data Hooks
 * 提供性能优化的数据获取hooks，支持缓存、自动刷新、错误处理
 */

import { useState, useEffect, useCallback, useRef } from 'react';
import { message } from 'antd';

// ============================================================================
// 通用数据获取Hook with 缓存和自动刷新
// ============================================================================

interface UseDataOptions<T> {
  initialData?: T;
  refreshInterval?: number; // 自动刷新间隔（毫秒），0表示不自动刷新
  cacheKey?: string; // 缓存key
  cacheDuration?: number; // 缓存有效期（毫秒），默认5分钟
  onSuccess?: (data: T) => void;
  onError?: (error: Error) => void;
  enabled?: boolean; // 是否启用数据获取，默认true
}

interface UseDataResult<T> {
  data: T | undefined;
  loading: boolean;
  error: Error | null;
  refresh: () => Promise<void>;
  setData: (data: T) => void;
}

// 简单的内存缓存
const cache = new Map<string, { data: any; timestamp: number }>();

export function useData<T>(
  fetcher: () => Promise<T>,
  options: UseDataOptions<T> = {}
): UseDataResult<T> {
  const {
    initialData,
    refreshInterval = 0,
    cacheKey,
    cacheDuration = 5 * 60 * 1000, // 默认5分钟
    onSuccess,
    onError,
    enabled = true,
  } = options;

  const [data, setData] = useState<T | undefined>(initialData);
  const [loading, setLoading] = useState<boolean>(!initialData);
  const [error, setError] = useState<Error | null>(null);
  const isMounted = useRef(true);
  const refreshIntervalRef = useRef<NodeJS.Timeout | null>(null);

  // 从缓存获取数据
  const getCachedData = useCallback((): T | null => {
    if (!cacheKey) return null;
    const cached = cache.get(cacheKey);
    if (!cached) return null;
    const isValid = Date.now() - cached.timestamp < cacheDuration;
    return isValid ? cached.data : null;
  }, [cacheKey, cacheDuration]);

  // 设置缓存
  const setCachedData = useCallback(
    (newData: T) => {
      if (cacheKey) {
        cache.set(cacheKey, { data: newData, timestamp: Date.now() });
      }
    },
    [cacheKey]
  );

  // 获取数据
  const fetchData = useCallback(async () => {
    if (!enabled) return;

    // 尝试从缓存获取
    const cachedData = getCachedData();
    if (cachedData && !loading) {
      setData(cachedData);
      return;
    }

    setLoading(true);
    setError(null);

    try {
      const result = await fetcher();
      if (isMounted.current) {
        setData(result);
        setCachedData(result);
        setError(null);
        onSuccess?.(result);
      }
    } catch (err) {
      const error = err instanceof Error ? err : new Error(String(err));
      if (isMounted.current) {
        setError(error);
        onError?.(error);
        message.error(`数据加载失败: ${error.message}`);
      }
    } finally {
      if (isMounted.current) {
        setLoading(false);
      }
    }
  }, [enabled, fetcher, getCachedData, setCachedData, onSuccess, onError, loading]);

  // 手动刷新
  const refresh = useCallback(async () => {
    // 清除缓存后重新获取
    if (cacheKey) {
      cache.delete(cacheKey);
    }
    await fetchData();
  }, [cacheKey, fetchData]);

  // 初始加载和自动刷新
  useEffect(() => {
    fetchData();

    // 设置自动刷新
    if (refreshInterval > 0) {
      refreshIntervalRef.current = setInterval(fetchData, refreshInterval);
    }

    return () => {
      if (refreshIntervalRef.current) {
        clearInterval(refreshIntervalRef.current);
      }
    };
  }, [fetchData, refreshInterval]);

  // 组件卸载时清理
  useEffect(() => {
    return () => {
      isMounted.current = false;
    };
  }, []);

  return { data, loading, error, refresh, setData };
}

// ============================================================================
// 分页数据Hook
// ============================================================================

interface UsePaginationOptions<T> {
  pageSize?: number;
  initialPage?: number;
  cacheKey?: string;
  onSuccess?: (data: T[]) => void;
  onError?: (error: Error) => void;
}

interface UsePaginationResult<T> {
  data: T[];
  loading: boolean;
  error: Error | null;
  page: number;
  pageSize: number;
  total: number;
  hasMore: boolean;
  loadMore: () => Promise<void>;
  refresh: () => Promise<void>;
  setPage: (page: number) => void;
}

export function usePagination<T>(
  fetcher: (page: number, pageSize: number) => Promise<{ data: T[]; total: number }>,
  options: UsePaginationOptions<T> = {}
): UsePaginationResult<T> {
  const {
    pageSize = 20,
    initialPage = 1,
    cacheKey,
    onSuccess,
    onError,
  } = options;

  const [data, setData] = useState<T[]>([]);
  const [loading, setLoading] = useState<boolean>(false);
  const [error, setError] = useState<Error | null>(null);
  const [page, setPage] = useState<number>(initialPage);
  const [total, setTotal] = useState<number>(0);
  const isMounted = useRef(true);

  const fetchPage = useCallback(
    async (currentPage: number) => {
      setLoading(true);
      setError(null);

      try {
        const result = await fetcher(currentPage, pageSize);
        if (isMounted.current) {
          if (currentPage === 1) {
            setData(result.data);
          } else {
            // 加载更多时追加数据
            setData((prev) => [...prev, ...result.data]);
          }
          setTotal(result.total);
          onSuccess?.(result.data);
        }
      } catch (err) {
        const error = err instanceof Error ? err : new Error(String(err));
        if (isMounted.current) {
          setError(error);
          onError?.(error);
          message.error(`数据加载失败: ${error.message}`);
        }
      } finally {
        if (isMounted.current) {
          setLoading(false);
        }
      }
    },
    [fetcher, pageSize, onSuccess, onError]
  );

  const loadMore = useCallback(async () => {
    const nextPage = page + 1;
    setPage(nextPage);
    await fetchPage(nextPage);
  }, [page, fetchPage]);

  const refresh = useCallback(async () => {
    setPage(1);
    await fetchPage(1);
  }, [fetchPage]);

  useEffect(() => {
    fetchPage(page);
  }, [fetchPage, page]);

  useEffect(() => {
    return () => {
      isMounted.current = false;
    };
  }, []);

  const hasMore = data.length < total;

  return {
    data,
    loading,
    error,
    page,
    pageSize,
    total,
    hasMore,
    loadMore,
    refresh,
    setPage,
  };
}

// ============================================================================
// 虚拟滚动Hook（大数据量优化）
// ============================================================================

interface UseVirtualScrollOptions {
  itemHeight: number;
  containerHeight: number;
  overscan?: number; // 额外渲染的行数，默认5
}

interface UseVirtualScrollResult {
  visibleRange: { start: number; end: number };
  totalHeight: number;
  offsetY: number;
  handleScroll: (e: React.UIEvent<HTMLDivElement>) => void;
}

export function useVirtualScroll(
  totalItems: number,
  options: UseVirtualScrollOptions
): UseVirtualScrollResult {
  const { itemHeight, containerHeight, overscan = 5 } = options;
  const [scrollTop, setScrollTop] = useState(0);

  const visibleCount = Math.ceil(containerHeight / itemHeight);
  const start = Math.max(0, Math.floor(scrollTop / itemHeight) - overscan);
  const end = Math.min(totalItems, start + visibleCount + overscan * 2);

  const totalHeight = totalItems * itemHeight;
  const offsetY = start * itemHeight;

  const handleScroll = useCallback((e: React.UIEvent<HTMLDivElement>) => {
    setScrollTop(e.currentTarget.scrollTop);
  }, []);

  return {
    visibleRange: { start, end },
    totalHeight,
    offsetY,
    handleScroll,
  };
}

// ============================================================================
// 防抖Hook
// ============================================================================

export function useDebounce<T>(value: T, delay: number = 500): T {
  const [debouncedValue, setDebouncedValue] = useState<T>(value);

  useEffect(() => {
    const handler = setTimeout(() => {
      setDebouncedValue(value);
    }, delay);

    return () => {
      clearTimeout(handler);
    };
  }, [value, delay]);

  return debouncedValue;
}

// ============================================================================
// 节流Hook
// ============================================================================

export function useThrottle<T extends (...args: any[]) => any>(
  fn: T,
  delay: number = 500
): T {
  const lastRun = useRef(Date.now());

  return useCallback(
    ((...args) => {
      const now = Date.now();
      if (now - lastRun.current >= delay) {
        fn(...args);
        lastRun.current = now;
      }
    }) as T,
    [fn, delay]
  );
}

// ============================================================================
// 局部状态管理Hook（替代Redux for small state）
// ============================================================================

type SetStateAction<T> = T | ((prevState: T) => T);

export function useLocalStorage<T>(
  key: string,
  initialValue: T
): [T, (value: SetStateAction<T>) => void] {
  const [storedValue, setStoredValue] = useState<T>(() => {
    if (typeof window === 'undefined') {
      return initialValue;
    }
    try {
      const item = window.localStorage.getItem(key);
      return item ? JSON.parse(item) : initialValue;
    } catch (error) {
      console.error(`Error loading ${key} from localStorage:`, error);
      return initialValue;
    }
  });

  const setValue = useCallback(
    (value: SetStateAction<T>) => {
      try {
        const valueToStore = value instanceof Function ? value(storedValue) : value;
        setStoredValue(valueToStore);
        if (typeof window !== 'undefined') {
          window.localStorage.setItem(key, JSON.stringify(valueToStore));
        }
      } catch (error) {
        console.error(`Error saving ${key} to localStorage:`, error);
      }
    },
    [key, storedValue]
  );

  return [storedValue, setValue];
}
