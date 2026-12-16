import { useEffect, useState } from 'react';
import { Plus, RotateCcw, X } from 'lucide-react';
import Notice from 'shared/components/Notice';
import PageHeader from 'shared/components/PageHeader';
import Segments from 'shared/components/Segments';
import { t } from 'shared/helpers/language';
import { exactClock, sitesCount } from 'shared/helpers/text';
import { useAction } from 'shared/hooks/useAction';
import { usePoll } from 'shared/hooks/usePoll';
import { backend } from 'shared/services/backend';
import type { Editing } from 'shared/services/types';
import { coveredBy, siteName } from './helpers/search';

const SHOWN = 300;

const loadSites = () => backend.Sites();

interface SitesProps {
    locked: boolean;
    onSite: (name: string) => void;
}

export default function Sites({ locked, onSite }: SitesProps) {
    const [view, setView] = useState<'listed' | 'never'>('listed');
    const [search, setSearch] = useState('');
    const [editing, setEditing] = useState<Editing>();

    const { data: sites, refresh } = usePoll(loadSites, 5000);
    const { run, busy, error } = useAction(refresh);

    const isListed = view === 'listed';
    const names = sites?.names ?? [];
    const rules = editing?.rules ?? [];
    const canEdit = Boolean(editing?.canEdit) && !locked;
    const never = rules.filter(({ kind }) => kind === 'never').map(({ domain }) => domain);
    const own = new Set(rules.filter(({ kind }) => kind === 'via').map(({ domain }) => domain));
    const typed = siteName(search);
    const query = typed || search.trim().toLowerCase();
    const found = (isListed ? names : never).filter(name => name.includes(query));
    const cover = typed && isListed ? coveredBy(typed, new Set(names)) : '';

    const change = (name: string, action: 'add' | 'remove' | 'reset') =>
        run(async () => setEditing(await backend.ChangeSite(name, action)));

    useEffect(() => {
        backend.Editing().then(setEditing, () => undefined);
    }, []);

    return (
        <>
            <PageHeader title={t('Сайты через сервер', 'Sites through the server')}>
                {t(
                    'Эти сайты и их поддомены открываются через ваш сервер и не видят ваш IP. Список общий для всех, кто к нему подключён.',
                    'These sites and their subdomains open through your server and do not see your IP. Everyone connected to it shares the list.',
                )}
            </PageHeader>
            {editing?.supported && !editing.canEdit && (
                <Notice kind="info" title={t('Этому компьютеру нельзя менять список', 'This computer cannot change the list')}>
                    {t(
                        'Владелец сервера включает это в панели Telegram: «Подключения», этот компьютер, «Может менять список сайтов».',
                        'The server owner turns it on in the Telegram panel: «Подключения» (connections), this computer, «Может менять список сайтов» (can change the site list).',
                    )}
                </Notice>
            )}
            <div className="filters">
                {canEdit && (
                    <Segments
                        label={t('Показать', 'Show')}
                        value={view}
                        options={[
                            { id: 'listed', title: t('Через сервер', 'Through the server') },
                            { id: 'never', title: t('Убранные', 'Removed') },
                        ]}
                        onChange={setView}
                    />
                )}
                <input
                    autoFocus
                    value={search}
                    aria-label={t('Найти сайт', 'Find a site')}
                    placeholder={canEdit && isListed ? t('Найти или добавить', 'Find or add') : t('Найти сайт', 'Find a site')}
                    spellCheck={false}
                    onChange={event => setSearch(event.target.value)}
                />
                {canEdit && isListed && (
                    <button
                        type="button"
                        className="primary"
                        disabled={busy || !typed || Boolean(cover)}
                        onClick={() => change(typed, 'add')}
                    >
                        <Plus size={16} strokeWidth={1.5} />
                        {t('Добавить', 'Add')}
                    </button>
                )}
            </div>
            {error && <Notice kind="bad">{error}</Notice>}
            {cover && cover !== typed && (
                <Notice kind="good">
                    {t(
                        `${typed} уже открывается через сервер: в списке есть ${cover}`,
                        `${typed} already opens through the server: the list contains ${cover}`,
                    )}
                </Notice>
            )}
            <section className="card list sites" aria-busy={busy}>
                <header>
                    <h2>{isListed ? sitesCount(found.length) : t('Всегда напрямую', 'Always directly')}</h2>
                    {isListed && sites && sites.checkedAt > 0 && (
                        <small>
                            {t(
                                `Сверен с сервером в ${exactClock(sites.checkedAt)}`,
                                `Checked with the server at ${exactClock(sites.checkedAt)}`,
                            )}
                        </small>
                    )}
                </header>
                {found.length === 0 && (
                    <p>
                        {query && t('Такого сайта здесь нет', 'This site is not here')}
                        {!query && isListed && t('Список ещё не загружен', 'The list has not loaded yet')}
                        {!query && !isListed && t('Вы ничего не убирали', 'You have not removed anything')}
                    </p>
                )}
                <ul>
                    {found.slice(0, SHOWN).map(name => (
                        <li key={name}>
                            <button
                                type="button"
                                className="row"
                                title={t('Как открывается этот сайт', 'How this site opens')}
                                onClick={() => onSite(name)}
                            >
                                <span>{name}</span>
                                {own.has(name) && <small>{t('добавлен вручную', 'added by hand')}</small>}
                            </button>
                            {canEdit && (
                                <button
                                    type="button"
                                    className="icon-button"
                                    disabled={busy}
                                    aria-label={
                                        isListed
                                            ? t(`Убрать ${name} из списка`, `Remove ${name} from the list`)
                                            : t(`Вернуть ${name}`, `Put ${name} back`)
                                    }
                                    onClick={() => change(name, isListed ? 'remove' : 'reset')}
                                >
                                    {isListed ? <X size={16} strokeWidth={1.5} /> : <RotateCcw size={16} strokeWidth={1.5} />}
                                </button>
                            )}
                        </li>
                    ))}
                </ul>
                {found.length > SHOWN && (
                    <p>
                        {t(
                            `Показаны первые ${SHOWN}. Остальные найдёте поиском`,
                            `The first ${SHOWN} are shown. Use the search to find the rest`,
                        )}
                    </p>
                )}
            </section>
        </>
    );
}
