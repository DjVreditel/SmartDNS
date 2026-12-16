import { useCallback, useEffect, useState } from 'react';
import Notice from 'shared/components/Notice';
import { locale, t } from 'shared/helpers/language';
import { useAction } from 'shared/hooks/useAction';
import { backend } from 'shared/services/backend';
import type { Update } from 'shared/hooks/useUpdate';
import type { Settings, State } from 'shared/services/types';
import Programs from './components/Programs';
import Route from './components/Route';
import { ALONE_MODES, MODES } from './constants/modes';
import { describe, linkedText } from './helpers/describe';

interface ProtectionProps {
    state: State;
    settings: Settings;
    update: Update;
    onSave: (settings: Settings) => Promise<void>;
    onChanged: () => Promise<void>;
    onRelink: () => void;
}

export default function Protection({ state, settings, update, onSave, onChanged, onRelink }: ProtectionProps) {
    const [browsers, setBrowsers] = useState<string[]>([]);

    const { run, busy, error } = useAction(onChanged);

    const { tone, title, text } = describe(state);

    const names = new Intl.ListFormat(locale()).format(browsers);

    const check = useCallback(() => backend.Browsers().then(setBrowsers, () => undefined), []);

    const fixBrowsers = async () => {
        await backend.SetBrowsers(true);
        await check();
    };

    useEffect(() => {
        check();
        window.addEventListener('focus', check);
        return () => window.removeEventListener('focus', check);
    }, [check]);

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
            {state.health === 'portal' && state.on && (
                <div className="actions">
                    <button type="button" className="primary" disabled={busy} onClick={() => run(() => backend.OpenPortal())}>
                        {t('Открыть страницу входа', 'Open the sign-in page')}
                    </button>
                </div>
            )}
            {update.error && <Notice kind="bad">{update.error}</Notice>}
            {update.found && (
                <Notice
                    kind="info"
                    title={t(`Вышла версия ${update.found}`, `Version ${update.found} is out`)}
                    action={
                        <button type="button" className="secondary" disabled={update.busy} onClick={update.install}>
                            {update.busy ? t('Обновляю', 'Updating') : t('Обновить', 'Update')}
                        </button>
                    }
                >
                    {t('Настройки сохранятся, окно откроется снова само.', 'Your settings stay, the window reopens by itself.')}
                </Notice>
            )}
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
            {browsers.length > 0 && (
                <Notice
                    kind="warn"
                    title={t(
                        `${names} ${browsers.length > 1 ? 'обходят' : 'обходит'} Smart DNS`,
                        `${names} ${browsers.length > 1 ? 'bypass' : 'bypasses'} Smart DNS`,
                    )}
                    action={
                        <button type="button" className="secondary" disabled={busy} onClick={() => run(fixBrowsers)}>
                            {t('Выключить', 'Turn off')}
                        </button>
                    }
                >
                    {t(
                        'Там включён «Безопасный DNS», запросы идут мимо сервера. Выключите его и перезапустите браузер. В браузере появится надпись, что им управляет организация: так он отмечает системные настройки.',
                        'Secure DNS is on there, so queries go past the server. Turn it off and restart the browser. The browser will say your organization manages it: that is how it marks system settings.',
                    )}
                </Notice>
            )}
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
            {(state.linked || state.main) && (
                <Programs
                    programs={settings.apps}
                    closed={state.on && state.health !== 'up'}
                    onSave={apps => onSave({ ...settings, apps })}
                />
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
