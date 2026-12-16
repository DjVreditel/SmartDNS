import { useState } from 'react';
import PageHeader from 'shared/components/PageHeader';
import Segments from 'shared/components/Segments';
import { exactClock } from 'shared/helpers/text';
import { usePoll } from 'shared/hooks/usePoll';
import { backend } from 'shared/services/backend';
import { FILTERS, WAYS, type Filter } from './constants/ways';

const loadJournal = () => backend.Journal();

export default function Journal({ onRule }: { onRule: (name: string) => void }) {
    const [filter, setFilter] = useState<Filter>('all');
    const [search, setSearch] = useState('');

    const { data: entries = [], refresh } = usePoll(loadJournal, 1500);

    const query = search.trim().toLowerCase();
    const shown = entries
        .filter(({ via, name }) => (filter === 'all' || WAYS[via].group === filter) && name.includes(query))
        .toReversed();

    const clear = async () => {
        await backend.ClearJournal();
        await refresh();
    };

    return (
        <>
            <PageHeader title="Журнал">
                Какие адреса запрашивал компьютер и как они открылись. Записи не сохраняются на диск и исчезают после
                перезагрузки.
            </PageHeader>
            <div className="filters">
                <Segments label="Показать" value={filter} options={FILTERS} onChange={setFilter} />
                <input
                    value={search}
                    aria-label="Найти адрес"
                    placeholder="Найти адрес"
                    spellCheck={false}
                    onChange={event => setSearch(event.target.value)}
                />
                <button type="button" className="secondary" disabled={!entries.length} onClick={clear}>
                    Очистить
                </button>
            </div>
            <section className="card journal">
                {shown.length === 0 && <p>{entries.length ? 'Ничего не нашлось' : 'Пока пусто. Откройте любой сайт'}</p>}
                <ul>
                    {shown.map(({ id, time, name, via, count }) => {
                        const { icon: Icon, title, group } = WAYS[via];
                        return (
                            <li key={id} className={group}>
                                <time>{exactClock(time)}</time>
                                <button type="button" className="site" title="Задать правило" onClick={() => onRule(name)}>
                                    {name}
                                </button>
                                {count > 1 && <small>×{count}</small>}
                                <span>
                                    <Icon size={16} strokeWidth={1.5} />
                                    {title}
                                </span>
                            </li>
                        );
                    })}
                </ul>
            </section>
        </>
    );
}
