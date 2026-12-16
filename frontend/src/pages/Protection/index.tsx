import { useEffect, useState } from 'react';
import Notice from 'shared/components/Notice';
import { t } from 'shared/helpers/language';
import { useAction } from 'shared/hooks/useAction';
import { backend } from 'shared/services/backend';
import type { Browser, Settings, State } from 'shared/services/types';
import Route from './components/Route';
import { ALONE_MODES, MODES } from './constants/modes';
import { describe, linkedText } from './helpers/describe';

interface ProtectionProps {
    state: State;
    settings: Settings;
    onChanged: () => Promise<void>;
    onRelink: () => void;
}

export default function Protection({ state, settings, onChanged, onRelink }: ProtectionProps) {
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
            {state.linked && settings.default.action !== 'smart' && (
                <Notice kind="warn" title={t('Сайты из списка идут мимо сервера', 'Listed sites bypass your server')}>
                    {t(
                        'В правиле «Все остальные сайты» выбран другой DNS. Верните в нём «Как решит Smart DNS».',
                        'The "All other sites" rule uses another DNS. Set it back to "As Smart DNS decides".',
                    )}
                </Notice>
            )}
            <Route tone={tone} state={state} />
            {state.on && (
                <div className="actions">
                    <button
                        type="button"
                        className="secondary"
                        disabled={busy}
                        onClick={() => run(() => backend.SetPower(false, 15))}
                    >
                        {t('Пауза на 15 минут', 'Pause for 15 minutes')}
                    </button>
                    <button
                        type="button"
                        className="secondary"
                        disabled={busy}
                        onClick={() => run(() => backend.SetPower(false, 60))}
                    >
                        {t('Пауза на час', 'Pause for an hour')}
                    </button>
                </div>
            )}
            {browsers.map(({ name, page }) => (
                <Notice
                    key={name}
                    kind="warn"
                    title={t(`${name} обходит Smart DNS`, `${name} bypasses Smart DNS`)}
                    action={
                        <button type="button" className="secondary" onClick={() => copy(page)}>
                            {copied === page ? t('Скопировано', 'Copied') : t('Скопировать адрес', 'Copy address')}
                        </button>
                    }
                >
                    {t('В нём включён «Безопасный DNS». Откройте ', 'It has secure DNS turned on. Open ')}
                    <code>{page}</code>
                    {t(', выключите эту настройку и перезапустите браузер', ', turn this setting off and restart the browser')}
                </Notice>
            ))}
            {(state.linked || state.main) && (
                <fieldset className="card modes">
                    <legend>{t('Если сервер не отвечает', "If the server doesn't answer")}</legend>
                    {(state.linked ? MODES : ALONE_MODES).map(mode => (
                        <label key={mode.id} className="choice">
                            <input
                                type="radio"
                                name="mode"
                                checked={mode.id === state.mode}
                                disabled={busy}
                                onChange={() => run(() => backend.SetMode(mode.id))}
                            />
                            <span>
                                <strong>{t(...mode.title)}</strong>
                                <small>{t(...mode.text)}</small>
                            </span>
                        </label>
                    ))}
                </fieldset>
            )}
            <section className="card server">
                <div>
                    <strong>{state.host || t('Сервер Smart DNS', 'Smart DNS server')}</strong>
                    <small>{linkedText(state)}</small>
                </div>
                <button type="button" className="secondary" onClick={onRelink}>
                    {state.linked ? t('Сменить ссылку', 'Change link') : t('Подключить', 'Connect')}
                </button>
            </section>
        </>
    );
}
