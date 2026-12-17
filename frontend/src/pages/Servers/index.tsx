import { useState } from 'react';
import { Globe, Plus } from 'lucide-react';
import Notice from 'shared/components/Notice';
import PageHeader from 'shared/components/PageHeader';
import { t } from 'shared/helpers/language';
import { newServer } from 'shared/helpers/servers';
import { useAction } from 'shared/hooks/useAction';
import type { Pool, Server, Settings } from 'shared/services/types';
import PoolEditor from './components/PoolEditor';
import Rtt from './components/Rtt';
import ServerEditor from './components/ServerEditor';
import WebImport from './components/WebImport';
import { about, isSame, poolAbout, replace, usedIn, without } from './helpers/servers';
import { useMeasure } from './hooks/useMeasure';

interface ServersProps {
    settings: Settings;
    onSave: (next: Settings) => Promise<void>;
}

export default function Servers({ settings, onSave }: ServersProps) {
    const [server, setServer] = useState<Server>();
    const [pool, setPool] = useState<Pool>();
    const [importing, setImporting] = useState(false);

    const { run, busy, error } = useAction();
    const { results, left, measure } = useMeasure();

    const { servers, pools } = settings;

    const save = (next: Partial<Settings>) => onSave({ ...settings, ...next });

    const add = (list: Server[]) =>
        save({ servers: [...servers, ...list.filter(item => !servers.some(old => isSame(old, item)))] });

    const makeMain = (id: string) =>
        save({ default: { ...settings.default, action: 'server', server: id, interface: '', signed: false, validate: false } });

    if (importing) return <WebImport onAdd={add} onClose={() => setImporting(false)} />;

    return (
        <>
            <PageHeader title={t('Другие DNS', 'Other DNS')}>
                {t(
                    'Обычно этот раздел не нужен. Добавьте сюда, например, рабочий DNS или NextDNS и выберите его в правиле для нужных сайтов. Если сделать другой DNS основным, через него пойдут все сайты без своего правила, и сервер Smart DNS перестанет их открывать.',
                    'Most people do not need this page. Add your work DNS or NextDNS here and choose it in a rule for the sites you want. If you make another DNS the main one, it handles every site without its own rule, and the Smart DNS server stops opening them.',
                )}
            </PageHeader>
            {error && <Notice kind="bad">{error}</Notice>}
            <div className="actions wrap">
                <button type="button" className="secondary" onClick={() => setServer(newServer())}>
                    <Plus size={16} strokeWidth={1.5} />
                    {t('Добавить сервер', 'Add a server')}
                </button>
                <button type="button" className="secondary" onClick={() => setImporting(true)}>
                    <Globe size={16} strokeWidth={1.5} />
                    {t('Выбрать из списка', 'Choose from a list')}
                </button>
                {servers.length > 1 && (
                    <button
                        type="button"
                        className="secondary"
                        disabled={left > 0}
                        onClick={() => measure(servers.map(item => ({ key: item.id, server: item })))}
                    >
                        {t('Проверить скорость всех', 'Check the speed of all')}
                    </button>
                )}
            </div>
            {servers.length > 0 && (
                <section className="card list">
                    <ul>
                        {servers.map(item => (
                            <li key={item.id}>
                                <button type="button" className="row" onClick={() => setServer(item)}>
                                    <span>
                                        <strong>{item.name}</strong>
                                        <small>{about(item)}</small>
                                    </span>
                                    {settings.default.server === item.id && <small>{t('Основной', 'Main')}</small>}
                                </button>
                                <Rtt result={results[item.id]} />
                                {item.protocol !== 'relay' && settings.default.server !== item.id && (
                                    <button
                                        type="button"
                                        className="link"
                                        disabled={busy}
                                        onClick={() => run(() => makeMain(item.id))}
                                    >
                                        {t('Сделать основным', 'Make main')}
                                    </button>
                                )}
                                <button
                                    type="button"
                                    className="link"
                                    onClick={() => measure([{ key: item.id, server: item }])}
                                >
                                    {t('Проверить скорость', 'Check the speed')}
                                </button>
                            </li>
                        ))}
                    </ul>
                </section>
            )}
            <section className="card list">
                <header>
                    <h2>{t('Группы серверов', 'Server groups')}</h2>
                    <button
                        type="button"
                        className="secondary"
                        disabled={!servers.length}
                        onClick={() => setPool({ id: crypto.randomUUID(), name: '', servers: [] })}
                    >
                        <Plus size={16} strokeWidth={1.5} />
                        {t('Создать группу', 'Create a group')}
                    </button>
                </header>
                {pools.length === 0 && (
                    <p>
                        {t(
                            'Объедините несколько серверов: если один не ответит, ответит другой. Ретранслятор в группе скроет ваш IP-адрес от сервера DNSCrypt.',
                            'Join several servers: if one does not answer, another will. A relay in the group hides your IP address from a DNSCrypt server.',
                        )}
                    </p>
                )}
                <ul>
                    {pools.map(item => (
                        <li key={item.id}>
                            <button type="button" className="row" onClick={() => setPool(item)}>
                                <span>
                                    <strong>{item.name}</strong>
                                    <small>{poolAbout(item, servers)}</small>
                                </span>
                                {settings.default.server === item.id && <small>{t('Основной', 'Main')}</small>}
                            </button>
                            {settings.default.server !== item.id && (
                                <button
                                    type="button"
                                    className="link"
                                    disabled={busy}
                                    onClick={() => run(() => makeMain(item.id))}
                                >
                                    {t('Сделать основным', 'Make main')}
                                </button>
                            )}
                        </li>
                    ))}
                </ul>
            </section>
            {server && (
                <ServerEditor
                    initial={server}
                    isNew={!servers.some(({ id }) => id === server.id)}
                    usedIn={usedIn(settings, server.id)}
                    onSave={item => save({ servers: replace(servers, item) })}
                    onDelete={() => save(without(settings, server.id))}
                    onClose={() => setServer(undefined)}
                />
            )}
            {pool && (
                <PoolEditor
                    initial={pool}
                    isNew={!pools.some(({ id }) => id === pool.id)}
                    usedIn={usedIn(settings, pool.id)}
                    servers={servers}
                    onSave={item => save({ pools: replace(pools, item) })}
                    onDelete={() => save(without(settings, pool.id))}
                    onClose={() => setPool(undefined)}
                />
            )}
        </>
    );
}
