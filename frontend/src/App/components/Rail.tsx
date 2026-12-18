import { Fragment } from 'react';
import {
    CircleArrowUp,
    Globe,
    Layers,
    ListTree,
    LoaderCircle,
    Minimize2,
    ScrollText,
    Server,
    Settings,
    ShieldCheck,
} from 'lucide-react';
import type { Preferences } from 'shared/services/types';
import type { Update } from 'shared/hooks/useUpdate';
import { t } from 'shared/helpers/language';
import PreferencesBar from './PreferencesBar';

const PAGES = [
    { id: 'protection', title: ['Главная', 'Home'], icon: ShieldCheck },
    { id: 'sites', title: ['Сайты', 'Sites'], icon: Globe },
    { id: 'lists', title: ['Списки', 'Lists'], icon: Layers },
    { id: 'journal', title: ['Журнал', 'Log'], icon: ScrollText },
    { id: 'rules', title: ['Правила', 'Rules'], icon: ListTree },
    { id: 'servers', title: ['Другие DNS', 'Other DNS'], icon: Server },
    { id: 'settings', title: ['Настройки', 'Settings'], icon: Settings },
] as const;

export type PageId = (typeof PAGES)[number]['id'];

interface RailProps {
    page: PageId;
    version: string;
    linked: boolean;
    update: Update;
    preferences: Preferences;
    onPreferences: (next: Partial<Preferences>) => void;
    onSelect: (page: PageId) => void;
}

export default function Rail({ page, version, linked, update, preferences, onPreferences, onSelect }: RailProps) {
    return (
        <nav className="rail" aria-label={t('Разделы', 'Sections')}>
            <div className="brand">Smart DNS</div>
            {PAGES.filter(({ id }) => linked || id !== 'sites').map(({ id, title, icon: Icon }) => (
                <Fragment key={id}>
                    {id === 'rules' && <h2>{t('Для опытных', 'Advanced')}</h2>}
                    <button
                        type="button"
                        className={id === 'settings' ? 'last' : undefined}
                        aria-current={id === page ? 'page' : undefined}
                        onClick={() => onSelect(id)}
                    >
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
            <div className="version">
                <small>{t(`Версия ${version}`, `Version ${version}`)}</small>
                {update.found && (
                    <button
                        type="button"
                        disabled={update.busy}
                        title={
                            update.busy
                                ? t('Обновляю', 'Updating')
                                : t(`Обновить до ${update.found}`, `Update to ${update.found}`)
                        }
                        aria-label={
                            update.busy
                                ? t('Обновляю', 'Updating')
                                : t(`Обновить до ${update.found}`, `Update to ${update.found}`)
                        }
                        aria-busy={update.busy}
                        onClick={update.install}
                    >
                        {update.busy ? (
                            <LoaderCircle className="spin" size={18} strokeWidth={1.5} />
                        ) : (
                            <CircleArrowUp size={18} strokeWidth={1.5} />
                        )}
                    </button>
                )}
            </div>
        </nav>
    );
}
