import { Monitor, Moon, Sun } from 'lucide-react';
import Segments from 'shared/components/Segments';
import { t } from 'shared/helpers/language';
import type { Preferences } from 'shared/services/types';

interface PreferencesBarProps {
    value: Preferences;
    onChange: (next: Partial<Preferences>) => void;
}

export default function PreferencesBar({ value: { language, theme }, onChange }: PreferencesBarProps) {
    return (
        <div className="preferences">
            <Segments
                label={t('Язык', 'Language')}
                value={language}
                options={[
                    { id: 'ru', title: 'RU' },
                    { id: 'en', title: 'EN' },
                ]}
                onChange={next => onChange({ language: next })}
            />
            <Segments
                label={t('Тема', 'Theme')}
                value={theme}
                options={[
                    { id: 'system', title: t('Как в Windows', 'Same as Windows'), icon: Monitor },
                    { id: 'light', title: t('Светлая', 'Light'), icon: Sun },
                    { id: 'dark', title: t('Тёмная', 'Dark'), icon: Moon },
                ]}
                onChange={next => onChange({ theme: next })}
            />
        </div>
    );
}
