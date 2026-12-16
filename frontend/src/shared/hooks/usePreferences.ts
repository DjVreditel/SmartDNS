import { useState } from 'react';
import { applyPreferences } from 'shared/helpers/preferences';
import { backend } from 'shared/services/backend';
import type { Preferences } from 'shared/services/types';

export function usePreferences(initial: Preferences) {
    const [preferences, setPreferences] = useState(initial);

    const change = (next: Partial<Preferences>) => {
        const changed = { ...preferences, ...next };
        applyPreferences(changed);
        setPreferences(changed);
        if (next.language) void backend.SetLanguage(next.language);
        if (next.theme) void backend.SetTheme(next.theme);
        if (next.hideTray !== undefined) void backend.SetTray(!next.hideTray);
    };

    return { preferences, change };
}
