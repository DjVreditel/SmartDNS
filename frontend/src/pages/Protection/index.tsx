import { useEffect, useState } from 'react';
import Notice from 'shared/components/Notice';
import { sitesCount } from 'shared/helpers/text';
import { useAction } from 'shared/hooks/useAction';
import { backend } from 'shared/services/backend';
import type { Browser, State } from 'shared/services/types';
import Route from './components/Route';
import { MODES } from './constants/modes';
import { describe } from './helpers/describe';

interface ProtectionProps {
    state: State;
    onChanged: () => Promise<void>;
    onRelink: () => void;
}

export default function Protection({ state, onChanged, onRelink }: ProtectionProps) {
    const [browsers, setBrowsers] = useState<Browser[]>([]);
    const [copied, setCopied] = useState('');

    const { run, busy, error } = useAction(onChanged);

    const { tone, title, text } = describe(state);

    const copy = async (page: string) => {
        await backend.Copy(page);
        setCopied(page);
    };

    useEffect(() => {
        const check = () => backend.Browsers().then(setBrowsers, () => undefined);
        check();
        window.addEventListener('focus', check);
        return () => window.removeEventListener('focus', check);
    }, []);

    return (
        <>
            <header className="status">
                <div role="status">
                    <h1>{title}</h1>
                    <p>{text}</p>
                </div>
                <input
                    type="checkbox"
                    role="switch"
                    className="switch"
                    aria-label="Smart DNS"
                    checked={state.on}
                    disabled={busy}
                    onChange={event => run(() => backend.SetPower(event.target.checked, 0))}
                />
            </header>
            {(error || state.problem) && <Notice kind="bad">{error || state.problem}</Notice>}
            <Route tone={tone} state={state} />
            {state.on && (
                <div className="actions">
                    <button
                        type="button"
                        className="secondary"
                        disabled={busy}
                        onClick={() => run(() => backend.SetPower(false, 15))}
                    >
                        Пауза на 15 минут
                    </button>
                    <button
                        type="button"
                        className="secondary"
                        disabled={busy}
                        onClick={() => run(() => backend.SetPower(false, 60))}
                    >
                        Пауза на час
                    </button>
                </div>
            )}
            {browsers.map(({ name, page }) => (
                <Notice
                    key={name}
                    kind="warn"
                    title={`${name} обходит Smart DNS`}
                    action={
                        <button type="button" className="secondary" onClick={() => copy(page)}>
                            {copied === page ? 'Скопировано' : 'Скопировать адрес'}
                        </button>
                    }
                >
                    В нём включён «Безопасный DNS». Откройте <code>{page}</code>, выключите эту настройку и перезапустите
                    браузер
                </Notice>
            ))}
            <fieldset className="card modes">
                <legend>Если сервер не отвечает</legend>
                {MODES.map(mode => (
                    <label key={mode.id} className="choice">
                        <input
                            type="radio"
                            name="mode"
                            checked={mode.id === state.mode}
                            disabled={busy}
                            onChange={() => run(() => backend.SetMode(mode.id))}
                        />
                        <span>
                            <strong>{mode.title}</strong>
                            <small>{mode.text}</small>
                        </span>
                    </label>
                ))}
            </fieldset>
            <section className="card server">
                <div>
                    <strong>{state.host}</strong>
                    <small>
                        {state.routeCount
                            ? `В списке сервера ${sitesCount(state.routeCount)}`
                            : 'Список сайтов пока не загружен. Без ответа сервера закроются все сайты'}
                    </small>
                </div>
                <button type="button" className="secondary" onClick={onRelink}>
                    Сменить ссылку
                </button>
            </section>
        </>
    );
}
