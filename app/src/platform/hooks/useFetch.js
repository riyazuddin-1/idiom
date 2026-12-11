import { useCallback, useEffect, useState } from "react";
import { send } from "@/platform/api/client";

export default function useFetch(url, options) {
  const [state, setState] = useState({
    data: null,
    error: null,
    loading: Boolean(url),
  });
  const [trigger, setTrigger] = useState(0);

  useEffect(() => {
    if (!url) return;

    let cancelled = false;

    send(url, options)
      .then((result) => {
        if (!cancelled) {
          setState({ data: result, error: null, loading: false });
        }
      })
      .catch((err) => {
        if (!cancelled) {
          setState({ data: null, error: err, loading: false });
        }
      });

    return () => {
      cancelled = true;
    };
  }, [url, options, trigger]);

  const refetch = useCallback(() => {
    setState((prev) => ({ ...prev, loading: Boolean(url), error: null }));
    setTrigger((t) => t + 1);
  }, [url]);

  return {
    data: url ? state.data : null,
    error: url ? state.error : null,
    loading: url ? state.loading : false,
    refetch,
  };
}
