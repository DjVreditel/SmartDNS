import { useCallback, useEffect, useState } from 'react';
import { backend } from 'shared/services/backend';
import { useAction } from './useAction';

export function useUpdate() {
    const [found, setFound] = useState<string>();

    const { run, busy, error } = useAction();

    const look = useCallback(() => backend.NewVersion().then(setFound), []);

    useEffect(() => {
        look().catch(() => undefined);
    }, [look]);

    return { found, busy, error, check: () => run(look), install: () => run(() => backend.Update()) };
}

export type Update = ReturnType<typeof useUpdate>;
