import { useState } from 'react';
import { LoaderCircle, Plus, RotateCcw, X } from 'lucide-react';
import Notice from 'shared/components/Notice';
import PageHeader from 'shared/components/PageHeader';
import Segments from 'shared/components/Segments';
import { t } from 'shared/helpers/language';
import { coveredBy, siteName } from 'shared/helpers/siteName';
import { exactClock, sitesCount } from 'shared/helpers/text';
import { useAction } from 'shared/hooks/useAction';
import { usePoll } from 'shared/hooks/usePoll';
import { backend } from 'shared/services/backend';

const SHOWN = 300;

const loadSites = () => backend.Sites();

const loadEditing = () => backend.Editing();

interface SitesProps {
    locked: boolean;
    onSite: (name: string) => void;
}

export default function Sites({ locked, onSite }: SitesProps) {
    const [view, setView] = useState<'listed' | 'never'>('listed');
    const [search, setSearch] = useState('');
    const [changing, setChanging] = useState('');
    const [added, setAdded] = useState('');

    const { data: sites, refresh: refreshSites } = usePoll(loadSites, 5000);
    const { data: editing, refresh: refreshEditing } = usePoll(loadEditing, 15000);
    const { run, busy, error } = useAction(async () => {
        const editingRefreshed = refreshEditing();
        await (isListed ? refreshSites() : editingRefreshed);
    });

    const isListed = view === 'listed';
    const names = sites?.names ?? [];
    const rules = editing?.rules ?? [];
    const canEdit = (!editing || editing.canEdit) && !locked;
    const never = rules.filter(({ kind }) => kind === 'never').map(({ domain }) => domain);
    const own = new Set(rules.filter(({ kind }) => kind === 'via').map(({ domain }) => domain));
    const typed = siteName(search);
    const query = typed || search.trim().toLowerCase();
    const found = (isListed ? names : never).filter(name => name.includes(query));
    const cover = typed && isListed ? coveredBy(typed, new Set(names)) : '';

    const change = async (name: string, action: 'add' | 'remove' | 'reset') => {
        setChanging(name);
        setAdded('');
        const done = await run(async () => {
            await backend.ChangeSite(name, action);
        });
        setChanging('');
        if (!done || action !== 'add') return;
        setAdded(name);
        setSearch('');
    };

    const type = (text: string) => {
        setSearch(text);
        setAdded('');
    };

    return (
        <>
            <PageHeader title={t('Сайты через сервер', 'Sites through the server')}>
                {t(
                    'Эти сайты открываются через ваш сервер и не видят ваш IP-адрес. Все остальные открываются как обычно. Список общий: ваши изменения подействуют у всех, кто подключён к этому серверу.',
                    'These sites open through your server and do not see your IP address. All others open as usual. The list is shared: your changes apply to everyone connected to this server.',
                )}
            </PageHeader>
            {editing?.supported && !editing.canEdit && (
                <Notice kind="info" title={t('Этому компьютеру нельзя менять список', 'This computer cannot change the list')}>
                    {t(
                        'Это разрешает владелец сервера в панели Telegram: «Подключения», этот компьютер, «Менять список сайтов из программы».',
                        'The server owner allows it in the Telegram panel: «Подключения» (connections), this computer, «Менять список сайтов из программы» (change the site list from the program).',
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
                            { id: 'never', title: t('Убранные из списка', 'Removed from the list') },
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
                    disabled={busy && changing === typed}
                    onChange={event => type(event.target.value)}
                />
                {canEdit && isListed && (
                    <button
                        type="button"
                        className="primary"
                        disabled={busy || !typed || Boolean(cover)}
                        onClick={() => change(typed, 'add')}
                    >
                        {busy && changing === typed ? (
                            <LoaderCircle className="spin" size={16} strokeWidth={1.5} />
                        ) : (
                            <Plus size={16} strokeWidth={1.5} />
                        )}
                        {busy && changing === typed ? t('Добавляю', 'Adding') : t('Добавить', 'Add')}
                    </button>
                )}
            </div>
            {error && <Notice kind="bad">{error}</Notice>}
            {added && (
                <Notice kind="good">
                    {t(`${added} теперь открывается через сервер`, `${added} now opens through the server`)}
                </Notice>
            )}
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
                    <h2>{isListed ? sitesCount(found.length) : t('Открываются без сервера', 'Open without the server')}</h2>
                    {isListed && sites && sites.checkedAt > 0 && (
                        <small>
                            {t(`Обновлён в ${exactClock(sites.checkedAt)}`, `Updated at ${exactClock(sites.checkedAt)}`)}
                        </small>
                    )}
                </header>
                {found.length === 0 && (
                    <p>
                        {query && changing === typed && t('Сервер добавляет сайт', 'The server is adding the site')}
                        {query && changing !== typed && t('Такого сайта в списке нет.', 'No such site in the list.')}
                        {query &&
                            !typed &&
                            canEdit &&
                            isListed &&
                            t(
                                ' Чтобы добавить, введите адрес целиком, например claude.ai',
                                ' To add it, type the full address, for example claude.ai',
                            )}
                        {!query && isListed && t('Список ещё не загружен', 'The list has not loaded yet')}
                        {!query &&
                            !isListed &&
                            t(
                                'Пусто. Здесь появятся сайты, которые вы уберёте из списка',
                                'Empty. Sites you remove from the list will appear here',
                            )}
                    </p>
                )}
                <ul>
                    {found.slice(0, SHOWN).map(name => (
                        <li key={name}>
                            <button
                                type="button"
                                className="row"
                                title={t('Проверить сайт или задать для него правило', 'Check the site or set a rule for it')}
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
                                    title={
                                        isListed
                                            ? t(
                                                  'Убрать: сайт будет открываться без сервера',
                                                  'Remove: the site will open without the server',
                                              )
                                            : t('Вернуть в список', 'Put back on the list')
                                    }
                                    onClick={() => change(name, isListed ? 'remove' : 'reset')}
                                >
                                    {busy && changing === name && <LoaderCircle className="spin" size={16} strokeWidth={1.5} />}
                                    {changing !== name && isListed && <X size={16} strokeWidth={1.5} />}
                                    {changing !== name && !isListed && <RotateCcw size={16} strokeWidth={1.5} />}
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
