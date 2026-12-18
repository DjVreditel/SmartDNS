import { useState } from 'react';
import { ArrowLeft } from 'lucide-react';
import Field from 'shared/components/Field';
import Notice from 'shared/components/Notice';
import PageHeader from 'shared/components/PageHeader';
import Select from 'shared/components/Select';
import { t } from 'shared/helpers/language';
import { useAction } from 'shared/hooks/useAction';
import { backend } from 'shared/services/backend';
import type { Server } from 'shared/services/types';
import { LISTS, PARALLEL } from '../constants/lists';
import { about, type Row, sortRows } from '../helpers/servers';
import { useMeasure } from '../hooks/useMeasure';
import Rtt from './Rtt';

interface WebImportProps {
    onAdd: (servers: Server[]) => Promise<void>;
    onClose: () => void;
}

export default function WebImport({ onAdd, onClose }: WebImportProps) {
    const [url, setUrl] = useState(localStorage.getItem('serverList') ?? LISTS[0]);
    const [rows, setRows] = useState<Row[]>([]);
    const [marked, setMarked] = useState<string[]>([]);
    const [search, setSearch] = useState('');
    const [domain, setDomain] = useState('example.com');
    const [parallel, setParallel] = useState('20');
    const [byTime, setByTime] = useState(false);

    const { run, busy, error } = useAction();
    const { results, left, measure, stop } = useMeasure();

    const query = search.trim().toLowerCase();
    const found = rows.filter(
        row => !query || `${row.server.name} ${about(row.server)} ${row.about}`.toLowerCase().includes(query),
    );
    const shown = sortRows(found, results, byTime);
    const chosen = rows.filter(({ key }) => marked.includes(key));
    const allMarked = shown.length > 0 && shown.every(({ key }) => marked.includes(key));

    const load = async () => {
        stop();
        const list = await backend.FetchServers(url.trim());
        localStorage.setItem('serverList', url.trim());
        setMarked([]);
        setRows(list.map((item, index) => ({ ...item, key: String(index) })));
    };

    const mark = (key: string, on: boolean) => setMarked(on ? [...marked, key] : marked.filter(old => old !== key));

    const markAll = (on: boolean) => {
        const keys = shown.map(({ key }) => key);
        setMarked(on ? [...new Set([...marked, ...keys])] : marked.filter(key => !keys.includes(key)));
    };

    const removeMarked = () => {
        setRows(rows.filter(({ key }) => !marked.includes(key)));
        setMarked([]);
    };

    const add = async () => {
        if (await run(() => onAdd(chosen.map(({ server }) => ({ ...server, id: crypto.randomUUID() }))))) onClose();
    };

    return (
        <>
            <button type="button" className="link back" onClick={onClose}>
                <ArrowLeft size={16} strokeWidth={1.5} />
                {t('Другие DNS', 'Other DNS')}
            </button>
            <PageHeader title={t('Готовый список серверов', 'Public list of servers')}>
                {t(
                    'Нажмите «Скачать», проверьте, какие серверы отвечают быстрее, отметьте нужные и добавьте их себе.',
                    'Click "Download", check which servers answer faster, mark the ones you need and add them.',
                )}
            </PageHeader>
            <form
                className="check"
                onSubmit={event => {
                    event.preventDefault();
                    run(load);
                }}
            >
                <input
                    list="server-lists"
                    value={url}
                    spellCheck={false}
                    aria-label={t('Адрес списка', 'List address')}
                    onChange={event => setUrl(event.target.value)}
                />
                <datalist id="server-lists">
                    {LISTS.map(item => (
                        <option key={item} value={item} />
                    ))}
                </datalist>
                <button type="submit" className={rows.length ? 'secondary tall' : 'primary'} disabled={busy || !url.trim()}>
                    {rows.length ? t('Скачать заново', 'Download again') : t('Скачать', 'Download')}
                </button>
            </form>
            {error && <Notice kind="bad">{error}</Notice>}
            {rows.length > 0 && (
                <>
                    <div className="pair">
                        <Field label={t('На каком сайте проверять', 'Site to test with')}>
                            <input value={domain} spellCheck={false} onChange={event => setDomain(event.target.value)} />
                        </Field>
                        <Field label={t('Сколько проверять сразу', 'How many to check at once')}>
                            <Select value={parallel} options={PARALLEL.map(id => ({ id, title: id }))} onChange={setParallel} />
                        </Field>
                    </div>
                    <div className="actions wrap">
                        {left > 0 ? (
                            <button type="button" className="secondary" onClick={stop}>
                                {t(`Остановить, осталось ${left}`, `Stop, ${left} left`)}
                            </button>
                        ) : (
                            <button
                                type="button"
                                className="secondary"
                                onClick={() => measure(chosen.length ? chosen : shown, domain, Number(parallel))}
                            >
                                {chosen.length
                                    ? t(`Проверить отмеченные: ${chosen.length}`, `Check marked: ${chosen.length}`)
                                    : t(`Проверить все: ${shown.length}`, `Check all: ${shown.length}`)}
                            </button>
                        )}
                        <button type="button" className="secondary" disabled={!chosen.length} onClick={removeMarked}>
                            {t('Убрать из списка', 'Remove from the list')}
                        </button>
                        <button type="button" className="primary" disabled={busy || !chosen.length} onClick={add}>
                            {t(`Добавить себе: ${chosen.length}`, `Add: ${chosen.length}`)}
                        </button>
                    </div>
                    <section className="card list web">
                        <header>
                            <input
                                type="checkbox"
                                aria-label={t('Отметить все', 'Mark all')}
                                checked={allMarked}
                                onChange={event => markAll(event.target.checked)}
                            />
                            <input
                                value={search}
                                spellCheck={false}
                                aria-label={t('Найти сервер', 'Find a server')}
                                placeholder={t('Название, страна, DNSCrypt', 'Name, country, DNSCrypt')}
                                onChange={event => setSearch(event.target.value)}
                            />
                            <button
                                type="button"
                                className="secondary"
                                aria-pressed={byTime}
                                onClick={() => setByTime(!byTime)}
                            >
                                {byTime ? t('По порядку', 'In list order') : t('Сначала быстрые', 'Fastest first')}
                            </button>
                        </header>
                        <ul>
                            {shown.map(({ key, server, about: text }) => (
                                <li key={key}>
                                    <label className="toggle">
                                        <input
                                            type="checkbox"
                                            checked={marked.includes(key)}
                                            onChange={event => mark(key, event.target.checked)}
                                        />
                                        <span title={text}>
                                            {server.name}
                                            <small>{about(server)}</small>
                                        </span>
                                    </label>
                                    <Rtt result={results[key]} />
                                </li>
                            ))}
                        </ul>
                    </section>
                </>
            )}
        </>
    );
}
