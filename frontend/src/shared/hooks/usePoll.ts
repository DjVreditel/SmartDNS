import { useCallback, useEffect, useState } from 'react';

export function usePoll<T>(load: () => Promise<T>, every: number) {
    const [data, setData] = useState<T>();

    const refresh = useCallback(() => load().then(setData, () => undefined), [load]);

    useEffect(() => {
        refresh();
        const timer = setInterval(refresh, every);
        return () => clearInterval(timer);
    }, [refresh, every]);

    return { data, refresh };
}
