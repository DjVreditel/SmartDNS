import { useCallback, useEffect, useRef, useState } from 'react';

export function usePoll<T>(load: () => Promise<T>, every: number) {
    const [data, setData] = useState<T>();

    const asked = useRef(0);
    const shown = useRef(0);

    const refresh = useCallback(async () => {
        asked.current += 1;
        const turn = asked.current;
        try {
            const fresh = await load();
            if (turn < shown.current) return;
            shown.current = turn;
            setData(fresh);
        } catch {
            return;
        }
    }, [load]);

    useEffect(() => {
        let timer = 0;
        let stopped = false;
        const tick = async () => {
            await refresh();
            if (!stopped) timer = window.setTimeout(tick, every);
        };
        void tick();
        return () => {
            stopped = true;
            clearTimeout(timer);
        };
    }, [refresh, every]);

    return { data, refresh };
}
