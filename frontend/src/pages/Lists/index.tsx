import { useState } from 'react';
import { Search, X } from 'lucide-react';
import Field from 'shared/components/Field';
import Notice from 'shared/components/Notice';
import PageHeader from 'shared/components/PageHeader';
import Select from 'shared/components/Select';
import Toggle from 'shared/components/Toggle';
import { t } from 'shared/helpers/language';
import { useAction } from 'shared/hooks/useAction';
import { usePoll } from 'shared/hooks/usePoll';
import { backend } from 'shared/services/backend';
import type { Settings } from 'shared/services/types';
import Catalog from './components/Catalog';
import { BLOCK_LISTS, type ReadyList, SERVER_LISTS, UPDATES } from './constants/catalog';
import { listState } from './helpers/listState';
import { useBlockLists } from './hooks/useBlockLists';

const loadEditing = () => backend.Editing();

interface ListsProps {
    settings: Settings;
    linked: boolean;
    locked: boolean;
    onSave: (settings: Settings) => Promise<void>;
}

export default function Lists({ settings, linked, locked, onSave }: ListsProps) {
    const [searching, setSearching] = useState(false);

    const { data: editing, refresh } = usePoll(loadEditing, 15000);
    const blocks = useBlockLists(settings, onSave);
    const { run, busy, error } = useAction(refresh);

    const sources = editing?.sources ?? [];
    const canEdit = !!editing?.canEdit && !!editing.sources && !locked;
    const ownRules = settings.rules.filter(rule => rule.url && !BLOCK_LISTS.some(list => list.url === rule.url));
    const otherSources = sources.filter(url => !SERVER_LISTS.some(list => list.url === url));

    const toggleBlock = (list: ReadyList, on: boolean) =>
        on ? blocks.connect(t(...list.title), list.url) : blocks.disconnect(list.url);

    const toggleSource = (url: string, on: boolean) =>
        run(async () => {
            await backend.ChangeSource(url, on);
        });

    return (
        <>
            <PageHeader title={t('Списки сайтов', 'Site lists')}>
                {t(
                    'Готовые списки, которые собирают и обновляют другие люди. Включите нужный, и программа будет сама скачивать свежую версию.',
                    'Ready-made lists that other people collect and keep up to date. Turn one on, and the program downloads new versions by itself.',
                )}
            </PageHeader>
            <section className="card list">
                <header>
                    <h2>{t('Закрывать на этом компьютере', 'Block on this computer')}</h2>
                    <button type="button" className="secondary" disabled={locked} onClick={() => setSearching(true)}>
                        <Search size={16} strokeWidth={1.5} />
                        {t('Найти другие', 'Find more')}
                    </button>
                </header>
                <p>
                    {t(
                        'Сайты из включённых списков не откроются ни в браузере, ни в программах.',
                        'Sites from the lists you turn on will not open in browsers or in programs.',
                    )}
                </p>
                {blocks.error && (
                    <p className="field-error" role="alert">
                        {blocks.error}
                    </p>
                )}
                <ul>
                    {BLOCK_LISTS.map(list => {
                        const rule = blocks.ruleOf(list.url);
                        return (
                            <li key={list.id}>
                                <Toggle
                                    title={t(...list.title)}
                                    checked={!!rule}
                                    disabled={blocks.busy || locked}
                                    onChange={on => toggleBlock(list, on)}
                                >
                                    {rule ? listState(rule) : t(...list.text)}
                                </Toggle>
                            </li>
                        );
                    })}
                    {ownRules.map(rule => (
                        <li key={rule.id}>
                            <div className="row" title={rule.url}>
                                <span>
                                    <strong>{rule.name}</strong>
                                    <small>{listState(rule)}</small>
                                </span>
                            </div>
                            <button
                                type="button"
                                className="icon-button"
                                disabled={blocks.busy || locked}
                                aria-label={t(`Отключить ${rule.name}`, `Turn off ${rule.name}`)}
                                onClick={() => blocks.disconnect(rule.url)}
                            >
                                <X size={18} strokeWidth={1.5} />
                            </button>
                        </li>
                    ))}
                </ul>
                <Field
                    label={t('Когда обновлять списки', 'When to update the lists')}
                    hint={t(
                        'Для списков на этом компьютере. Если выбрать открытие программы, обновление будет не чаще раза в час',
                        'For the lists on this computer. When set to opening the program, updates happen at most once an hour',
                    )}
                >
                    <Select
                        value={settings.listUpdate}
                        options={UPDATES.map(({ id, title }) => ({ id, title: t(...title) }))}
                        disabled={busy || locked}
                        onChange={listUpdate => run(() => onSave({ ...settings, listUpdate }))}
                    />
                </Field>
            </section>
            {linked && (
                <section className="card list">
                    <header>
                        <h2>{t('Открывать через ваш сервер', 'Open through your server')}</h2>
                    </header>
                    <p>
                        {t(
                            'Сайты из этих списков откроются через ваш сервер на всех устройствах, которые к нему подключены. Сервер скачивает список за минуту-две, потом обновляет его сам. Если список не нужен или не работает, выключите его здесь.',
                            'Sites from these lists open through your server on every device connected to it. The server downloads a list in a minute or two, then keeps it up to date. If you do not need a list or it does not work, turn it off here.',
                        )}
                    </p>
                    {editing?.supported && !editing.canEdit && (
                        <Notice
                            kind="info"
                            title={t(
                                'Этому компьютеру нельзя менять списки сервера',
                                'This computer cannot change the server lists',
                            )}
                        >
                            {t(
                                'Это разрешает владелец сервера в панели Telegram: «Подключения», этот компьютер, «Менять список сайтов из программы».',
                                'The server owner allows it in the Telegram panel: «Подключения» (connections), this computer, «Менять список сайтов из программы» (change the site list from the program).',
                            )}
                        </Notice>
                    )}
                    {editing?.canEdit && !editing.sources && (
                        <Notice
                            kind="info"
                            title={t('Сервер пока не умеет подключать списки', 'The server cannot add lists yet')}
                        >
                            {t(
                                'Владельцу сервера нужно обновить Smart DNS на сервере.',
                                'The server owner needs to update Smart DNS on the server.',
                            )}
                        </Notice>
                    )}
                    {error && (
                        <p className="field-error" role="alert">
                            {error}
                        </p>
                    )}
                    <ul>
                        {SERVER_LISTS.map(list => (
                            <li key={list.id}>
                                <Toggle
                                    title={t(...list.title)}
                                    checked={sources.includes(list.url)}
                                    disabled={busy || !canEdit}
                                    onChange={on => toggleSource(list.url, on)}
                                >
                                    {t(...list.text)}
                                </Toggle>
                            </li>
                        ))}
                        {otherSources.map(url => (
                            <li key={url}>
                                <div className="row" title={url}>
                                    <span>
                                        <strong>{url.split('/').pop()}</strong>
                                        <small>{url}</small>
                                    </span>
                                </div>
                                <button
                                    type="button"
                                    className="icon-button"
                                    disabled={busy || !canEdit}
                                    aria-label={t('Убрать с сервера', 'Remove from the server')}
                                    title={t('Убрать с сервера', 'Remove from the server')}
                                    onClick={() => toggleSource(url, false)}
                                >
                                    <X size={18} strokeWidth={1.5} />
                                </button>
                            </li>
                        ))}
                    </ul>
                </section>
            )}
            {searching && (
                <Catalog
                    failure={blocks.error}
                    connected={url => !!blocks.ruleOf(url)}
                    onConnect={blocks.connect}
                    onClose={() => setSearching(false)}
                />
            )}
        </>
    );
}
