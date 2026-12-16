import { useEffect, useState } from 'react';
import { backend } from 'shared/services/backend';
import type { Preset } from 'shared/services/types';

export function usePresets() {
    const [presets, setPresets] = useState<Preset[]>([]);

    useEffect(() => {
        backend.Presets().then(setPresets, () => undefined);
    }, []);

    return presets;
}
