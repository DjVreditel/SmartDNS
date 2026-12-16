import { Globe, ListTree, ScrollText, Server, Settings, ShieldCheck } from 'lucide-react';
import type { Preferences } from 'shared/services/types';
import { t } from 'shared/helpers/language';
import PreferencesBar from './PreferencesBar';

const PAGES = [
    { id: 'protection', title: ['Защита', 'Protection'], icon: ShieldCheck },
    { id: 'sites', title: ['Сайты', 'Sites'], icon: Globe },
    { id: 'rules', title: ['Правила', 'Rules'], icon: ListTree },
    { id: 'servers', title: ['Серверы', 'Servers'], icon: Server },
    { id: 'journal', title: ['Журнал', 'Log'], icon: ScrollText },
    { id: 'settings', title: ['Настройки', 'Settings'], icon: Settings },
] as const;

export type PageId = (typeof PAGES)[number]['id'];

interface RailProps {
    page: PageId;
    version: string;
    linked: boolean;
    preferences: Preferences;
    onPreferences: (next: Partial<Preferences>) => void;
    onSelect: (page: PageId) => void;
}

export default function Rail({ page, version, linked, preferences, onPreferences, onSelect }: RailProps) {
    return (
        <nav className="rail" aria-label={t('Разделы', 'Sections')}>
            <div className="brand">Smart DNS</div>
            {PAGES.filter(({ id }) => linked || id !== 'sites').map(({ id, title, icon: Icon }) => (
                <button key={id} type="button" aria-current={id === page ? 'page' : undefined} onClick={() => onSelect(id)}>
                    <Icon size={18} strokeWidth={1.5} />
                    {t(title[0], title[1])}
                </button>
            ))}
            <PreferencesBar value={preferences} onChange={onPreferences} />
            <small>{t(`Версия ${version}`, `Version ${version}`)}</small>
        </nav>
    );
}
