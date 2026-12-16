import { useState } from 'react';
import PageHeader from 'shared/components/PageHeader';
import Segments from 'shared/components/Segments';
import Toggle from 'shared/components/Toggle';
import { t } from 'shared/helpers/language';
import { exactClock } from 'shared/helpers/text';
import { usePoll } from 'shared/hooks/usePoll';
import { backend } from 'shared/services/backend';
import { FILTERS, WAYS, type Filter } from './constants/ways';
import { details, searchable } from './helpers/details';

const loadJournal = () => backend.Journal();

interface JournalProps {
    fileLog: boolean;
    onRule: (name: string) => void;
}

export default function Journal({ fileLog, onRule }: JournalProps) {
    const [filter, setFilter] = useState<Filter>('all');
    const [search, setSearch] = useState('');
    const [detailed, setDetailed] = useState(localStorage.getItem('detailed') === 'yes');

    const { data: entries = [], refresh } = usePoll(loadJournal, 1500);

    const query = search.trim().toLowerCase();
    const shown = entries
        .filter(entry => (filter === 'all' || WAYS[entry.via].group === filter) && searchable(entry).includes(query))
        .toReversed();

    const toggleDetails = (on: boolean) => {
        localStorage.setItem('detailed', on ? 'yes' : 'no');
        setDetailed(on);
    };

    const clear = async () => {
        await backend.ClearJournal();
        await refresh();
    };

    return (
        <>
            <PageHeader title={t('Журнал', 'Log')}>
                {t(
                    'Какие адреса запрашивал компьютер и как они открылись.',
                    'Which addresses the computer asked for and how they were opened.',
                )}{' '}
                {fileLog
                    ? t(
                          'Копия пишется в файл, папка указана в настройках.',
                          'A copy goes to a file, the folder is in the settings.',
                      )
                    : t(
                          'Записи не сохраняются на диск и исчезают после перезагрузки.',
                          'Entries are never written to disk and disappear after a restart.',
                      )}
            </PageHeader>
            <div className="filters">
                <Segments
                    label={t('Показать', 'Show')}
                    value={filter}
                    options={FILTERS.map(({ id, title }) => ({ id, title: t(...title) }))}
                    onChange={setFilter}
                />
                <input
                    value={search}
                    aria-label={t('Найти', 'Find')}
                    placeholder={t('Поиск', 'Search')}
                    spellCheck={false}
                    onChange={event => setSearch(event.target.value)}
                />
                <button type="button" className="secondary" disabled={!entries.length} onClick={clear}>
                    {t('Очистить', 'Clear')}
                </button>
            </div>
            <Toggle
                title={t('Показывать программу, правило и ответ', 'Show the program, rule and answer')}
                checked={detailed}
                onChange={toggleDetails}
            />
            <section className={`card journal ${detailed ? 'detailed' : ''}`}>
                {shown.length === 0 && (
                    <p>
                        {entries.length
                            ? t('Ничего не нашлось', 'Nothing found')
                            : t('Пока пусто. Откройте любой сайт', 'Nothing here yet. Open any site')}
                    </p>
                )}
                <ul>
                    {shown.map(entry => {
                        const { id, time, name, via, count, answers, problem, code } = entry;
                        const { icon: Icon, title, group } = WAYS[via];
                        return (
                            <li key={id} className={group}>
                                <time>{exactClock(time)}</time>
                                <button
                                    type="button"
                                    className="site"
                                    title={t('Задать правило', 'Set a rule')}
                                    onClick={() => onRule(name)}
                                >
                                    {name}
                                </button>
                                {count > 1 && <small>×{count}</small>}
                                <span>
                                    <Icon size={16} strokeWidth={1.5} />
                                    {t(...title)}
                                </span>
                                {detailed && (
                                    <p>
                                        {details(entry)}
                                        <br />
                                        {problem || answers.join(', ') || code}
                                    </p>
                                )}
                            </li>
                        );
                    })}
                </ul>
            </section>
        </>
    );
}
