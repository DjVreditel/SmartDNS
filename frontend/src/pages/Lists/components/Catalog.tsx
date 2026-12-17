import { useEffect, useState } from 'react';
import { LoaderCircle } from 'lucide-react';
import Dialog from 'shared/components/Dialog';
import Field from 'shared/components/Field';
import Segments from 'shared/components/Segments';
import { t } from 'shared/helpers/language';
import { backend } from 'shared/services/backend';
import type { CatalogList } from 'shared/services/types';
import { TAGS } from '../constants/catalog';

const PAGE = 50;

interface CatalogProps {
    failure: string;
    connected: (url: string) => boolean;
    onConnect: (name: string, url: string) => Promise<boolean>;
    onClose: () => void;
}

export default function Catalog({ failure, connected, onConnect, onClose }: CatalogProps) {
    const [lists, setLists] = useState<CatalogList[] | null>(null);
    const [search, setSearch] = useState('');
    const [tag, setTag] = useState('');
    const [shown, setShown] = useState(PAGE);
    const [link, setLink] = useState('');
    const [adding, setAdding] = useState('');
    const [error, setError] = useState('');

    const query = search.trim().toLowerCase();
    const found = (lists ?? []).filter(
        list =>
            (!tag || list.tags.includes(tag)) && (!query || `${list.name} ${list.description}`.toLowerCase().includes(query)),
    );

    const connect = async (name: string, url: string) => {
        setAdding(url);
        if (await onConnect(name, url)) setLink('');
        setAdding('');
    };

    useEffect(() => {
        backend
            .FilterLists()
            .then(setLists, (reason: unknown) => setError(reason instanceof Error ? reason.message : String(reason)));
    }, []);

    return (
        <Dialog
            title={t('Другие списки', 'More lists')}
            error={error || failure}
            actions={
                <button type="submit" className="primary" disabled={!link.trim() || !!adding}>
                    {t('Подключить ссылку', 'Add the link')}
                </button>
            }
            onSubmit={() => connect(link.trim(), link.trim())}
            onClose={onClose}
        >
            <Field
                label={t('Своя ссылка на список', 'Your own link to a list')}
                hint={t(
                    'Ссылка https:// на файл со списком адресов, например на GitHub. Подойдут hosts, просто адреса и правила AdGuard вида ||адрес^',
                    'An https:// link to a file with addresses, for example on GitHub. Hosts files, plain addresses and AdGuard rules like ||address^ work',
                )}
            >
                <input
                    value={link}
                    spellCheck={false}
                    autoComplete="off"
                    placeholder="https://raw.githubusercontent.com/…"
                    onChange={event => setLink(event.target.value)}
                />
            </Field>
            <h3>{t('Каталог FilterLists', 'FilterLists catalog')}</h3>
            <Segments
                label={t('Что закрывает', 'What it blocks')}
                value={tag}
                options={TAGS.map(({ id, title }) => ({ id, title: t(...title) }))}
                onChange={next => {
                    setTag(next);
                    setShown(PAGE);
                }}
            />
            <input
                type="search"
                value={search}
                placeholder={t('Поиск по названию', 'Search by name')}
                aria-label={t('Поиск по названию', 'Search by name')}
                onChange={event => {
                    setSearch(event.target.value);
                    setShown(PAGE);
                }}
            />
            {!lists && !error && (
                <p className="loading">
                    <LoaderCircle className="spin" size={18} strokeWidth={1.5} />
                    {t('Загружаю каталог', 'Loading the catalog')}
                </p>
            )}
            {lists && !found.length && <p>{t('Ничего не нашлось', 'Nothing found')}</p>}
            <ul className="catalog">
                {found.slice(0, shown).map(list => {
                    const isAdded = connected(list.url);
                    return (
                        <li key={list.id}>
                            <span>
                                <strong>{list.name}</strong>
                                {list.description && <small>{list.description}</small>}
                                {list.huge && (
                                    <small className="warn">
                                        {t(
                                            'Очень большой: больше 250 тысяч адресов, программа будет занимать больше памяти',
                                            'Very large: over 250 thousand addresses, the program will use more memory',
                                        )}
                                    </small>
                                )}
                            </span>
                            <button
                                type="button"
                                className="secondary"
                                disabled={isAdded || !!adding}
                                onClick={() => connect(list.name, list.url)}
                            >
                                {adding === list.url && <LoaderCircle className="spin" size={16} strokeWidth={1.5} />}
                                {isAdded ? t('Подключён', 'Added') : t('Подключить', 'Add')}
                            </button>
                        </li>
                    );
                })}
            </ul>
            {found.length > shown && (
                <button type="button" className="link" onClick={() => setShown(shown + PAGE)}>
                    {t(`Показать ещё (осталось ${found.length - shown})`, `Show more (${found.length - shown} left)`)}
                </button>
            )}
        </Dialog>
    );
}
