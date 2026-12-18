import { useState } from 'react';
import PageHeader from 'shared/components/PageHeader';
import Segments from 'shared/components/Segments';
import Toggle from 'shared/components/Toggle';
import { t } from 'shared/helpers/language';
import { siteName } from 'shared/helpers/siteName';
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

    const query = siteName(search) || search.trim().toLowerCase();
    const shown = entries
        .filter(entry => (filter === 'all' || WAYS[entry.via].group === filter) && searchable(entry, detailed).includes(query))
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
                    'Здесь видно, к каким сайтам обращался компьютер и как они открылись. Нажмите на сайт, чтобы проверить его или запретить.',
                    'This shows which sites the computer contacted and how they opened. Click a site to check or block it.',
                )}{' '}
                {fileLog
                    ? t(
                          'Копия сохраняется в файл, папка указана в настройках',
                          'A copy is saved to a file, the folder is in the settings',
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
                    aria-label={
                        detailed ? t('Найти сайт или программу', 'Find a site or a program') : t('Найти сайт', 'Find a site')
                    }
                    placeholder={t('Поиск', 'Search')}
                    spellCheck={false}
                    onChange={event => setSearch(event.target.value)}
                />
                <button type="button" className="secondary" disabled={!entries.length} onClick={clear}>
                    {t('Очистить', 'Clear')}
                </button>
            </div>
            <Toggle title={t('Показывать подробности', 'Show details')} checked={detailed} onChange={toggleDetails}>
                {t(
                    'Какая программа обратилась к сайту, какое правило сработало и что ответил DNS',
                    'Which program contacted the site, which rule applied and what DNS answered',
                )}
            </Toggle>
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
                                    title={t(
                                        'Проверить сайт или задать для него правило',
                                        'Check the site or set a rule for it',
                                    )}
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
