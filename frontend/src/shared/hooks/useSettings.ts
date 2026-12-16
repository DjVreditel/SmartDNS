import { useCallback, useEffect, useState } from 'react';
import { backend } from 'shared/services/backend';
import type { Settings } from 'shared/services/types';

export function useSettings(revision: number) {
    const [settings, setSettings] = useState<Settings>();

    const load = useCallback(() => backend.Settings().then(setSettings), []);

    const save = async (next: Settings) => {
        await backend.SaveSettings(next);
        await load();
    };

    useEffect(() => {
        load().catch(() => undefined);
    }, [load, revision]);

    return { settings, save };
}
