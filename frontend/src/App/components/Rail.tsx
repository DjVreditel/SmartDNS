import { Fragment } from 'react';
import { Globe, Layers, ListTree, Minimize2, ScrollText, Server, Settings, ShieldCheck } from 'lucide-react';
import type { Preferences } from 'shared/services/types';
import { t } from 'shared/helpers/language';
import PreferencesBar from './PreferencesBar';

const PAGES = [
    { id: 'protection', title: ['Главная', 'Home'], icon: ShieldCheck },
    { id: 'sites', title: ['Сайты', 'Sites'], icon: Globe },
    { id: 'lists', title: ['Списки', 'Lists'], icon: Layers },
    { id: 'journal', title: ['Журнал', 'Log'], icon: ScrollText },
    { id: 'settings', title: ['Настройки', 'Settings'], icon: Settings },
    { id: 'rules', title: ['Правила', 'Rules'], icon: ListTree },
    { id: 'servers', title: ['Другие DNS', 'Other DNS'], icon: Server },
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
                <Fragment key={id}>
                    {id === 'rules' && <h2>{t('Для опытных', 'Advanced')}</h2>}
                    <button type="button" aria-current={id === page ? 'page' : undefined} onClick={() => onSelect(id)}>
                        <Icon size={18} strokeWidth={1.5} />
                        {t(title[0], title[1])}
                    </button>
                </Fragment>
            ))}
            <PreferencesBar value={preferences} onChange={onPreferences} />
            <button type="button" onClick={() => onPreferences({ advanced: false })}>
                <Minimize2 size={18} strokeWidth={1.5} />
                {t('Простой вид', 'Simple view')}
            </button>
            <small>{t(`Версия ${version}`, `Version ${version}`)}</small>
        </nav>
    );
}
