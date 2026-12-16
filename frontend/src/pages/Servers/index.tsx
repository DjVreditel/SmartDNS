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
            <PageHeader title={t('Серверы DNS', 'DNS servers')}>
                {t(
                    'Запасные и особые DNS: для рабочих сайтов, отдельных правил или вместо DNS Windows.',
                    'Extra DNS servers: for work sites, separate rules or instead of Windows DNS.',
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
                    {t('Найти в интернете', 'Find on the web')}
                </button>
                {servers.length > 1 && (
                    <button
                        type="button"
                        className="secondary"
                        disabled={left > 0}
                        onClick={() => measure(servers.map(item => ({ key: item.id, server: item })))}
                    >
                        {t('Проверить все', 'Check all')}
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
                                    {t('Проверить', 'Check')}
                                </button>
                            </li>
                        ))}
                    </ul>
                </section>
            )}
            <section className="card list">
                <header>
                    <h2>{t('Пулы', 'Pools')}</h2>
                    <button
                        type="button"
                        className="secondary"
                        disabled={!servers.length}
                        onClick={() => setPool({ id: crypto.randomUUID(), name: '', servers: [] })}
                    >
                        <Plus size={16} strokeWidth={1.5} />
                        {t('Собрать пул', 'Make a pool')}
                    </button>
                </header>
                {pools.length === 0 && (
                    <p>
                        {t(
                            'Несколько серверов под одним именем: если один молчит, ответит другой. Здесь же прячут свой IP от сервера DNSCrypt за ретранслятором.',
                            'Several servers under one name: when one is silent, another answers. A pool can also hide your IP from a DNSCrypt server behind a relay.',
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
