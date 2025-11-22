import { useState, useCallback } from "react";

/**
 * useApi - simple hook for calling an async API function
 * Provides: data, loading, error, execute(), reset()
 *
 * apiFunction should be an async function that returns data or throws.
 */
export function useApi(apiFunction) {
  const [data, setData] = useState(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);

  const execute = useCallback(
    async (...args) => {
      setLoading(true);
      setError(null);
      try {
        const result = await apiFunction(...args);
        setData(result);
        return result;
      } catch (err) {
        const message = (err && err.message) || "An error occurred";
        setError(message);
        throw err;
      } finally {
        setLoading(false);
      }
    },
    [apiFunction]
  );

  const reset = useCallback(() => {
    setData(null);
    setError(null);
    setLoading(false);
  }, []);

  return { data, loading, error, execute, reset };
}

/**
 * useFetch - convenience hook that runs an async fetch function automatically on mount
 * immediate=true will trigger fetch() on first render.
 */
export function useFetch(apiFunction, immediate = true) {
  const { data, loading, error, execute, reset } = useApi(apiFunction);
  const [fetched, setFetched] = useState(false);

  const fetch = useCallback(
    async (...args) => {
      const res = await execute(...args);
      setFetched(true);
      return res;
    },
    [execute]
  );

  // Auto-run once if requested
  if (immediate && !fetched && !loading) {
    // Note: intentionally not awaiting here so React render isn't blocked
    fetch().catch(() => {});
  }

  return { data, loading, error, refetch: fetch, reset };
}

export default useApi;
