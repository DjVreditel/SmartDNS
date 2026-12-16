import type { Preferences } from 'shared/services/types';
import { setLanguage } from './language';

export function applyPreferences({ language, theme }: Preferences) {
    setLanguage(language);
    document.documentElement.dataset.theme = theme;
}
