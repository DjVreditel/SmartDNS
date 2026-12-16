import { type SubmitEvent, useEffect, useState } from 'react';
import { Trash2 } from 'lucide-react';
import Notice from 'shared/components/Notice';
import PageHeader from 'shared/components/PageHeader';
import { RULES } from 'shared/constants/rules';
import { useAction } from 'shared/hooks/useAction';
import { backend } from 'shared/services/backend';
import type { State, Verdict } from 'shared/services/types';
import SiteCard from './components/SiteCard';

interface SitesProps {
    state: State;
    initial: string;
    onChanged: () => Promise<void>;
}

export default function Sites({ state, initial, onChanged }: SitesProps) {
    const [text, setText] = useState(initial);
    const [verdict, setVerdict] = useState<Verdict>();

    const { run, busy, error } = useAction(onChanged);

    const rules = Object.entries(state.rules).sort(([a], [b]) => a.localeCompare(b));

    const check = (name: string) => run(async () => setVerdict(await backend.Explain(name)));

    const submit = (event: SubmitEvent<HTMLFormElement>) => {
        event.preventDefault();
        check(text);
    };

    useEffect(() => {
        if (initial) check(initial);
    }, []);

    return (
        <>
            <PageHeader title="Сайты">
                Узнайте, как открывается сайт, и задайте для него своё правило. Оно действует и на все его поддомены.
            </PageHeader>
            <form className="check" onSubmit={submit}>
                <input
                    autoFocus
                    value={text}
                    spellCheck={false}
                    aria-label="Адрес сайта"
                    placeholder="chatgpt.com"
                    onChange={event => setText(event.target.value)}
                />
                <button type="submit" className="primary" disabled={busy || !text.trim()}>
                    Проверить
                </button>
            </form>
            {error && <Notice kind="bad">{error}</Notice>}
            {verdict && (
                <SiteCard
                    verdict={verdict}
                    rule={state.rules[verdict.name] ?? ''}
                    mode={state.mode}
                    onRule={action => run(() => backend.SetRule(verdict.name, action))}
                />
            )}
            <section className="card rules">
                <h2>Ваши правила</h2>
                {rules.length === 0 && <p>Правил пока нет. Список сервера меняет только его владелец, через бота.</p>}
                <ul>
                    {rules.map(([name, action]) => (
                        <li key={name}>
                            <button type="button" className="site" onClick={() => check(name)}>
                                {name}
                            </button>
                            <span>{RULES.find(({ id }) => id === action)?.title}</span>
                            <button
                                type="button"
                                className="icon-button"
                                aria-label={`Удалить правило для ${name}`}
                                disabled={busy}
                                onClick={() => run(() => backend.SetRule(name, ''))}
                            >
                                <Trash2 size={16} strokeWidth={1.5} />
                            </button>
                        </li>
                    ))}
                </ul>
            </section>
        </>
    );
}
