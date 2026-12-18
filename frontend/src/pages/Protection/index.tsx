import { useCallback, useEffect, useState } from 'react';
import { LoaderCircle } from 'lucide-react';
import Notice from 'shared/components/Notice';
import { locale, t } from 'shared/helpers/language';
import { useAction } from 'shared/hooks/useAction';
import { backend } from 'shared/services/backend';
import type { Update } from 'shared/hooks/useUpdate';
import type { Settings, State } from 'shared/services/types';
import AdsCard from './components/AdsCard';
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
    simple: boolean;
    onLists?: () => void;
}

export default function Protection({ state, settings, update, onSave, onChanged, onRelink, simple, onLists }: ProtectionProps) {
    const [browsers, setBrowsers] = useState<string[]>([]);

    const { run, busy, error } = useAction(onChanged);

    const { tone, title, text } = describe(state, settings.apps.length > 0);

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
                    {text && <p>{text}</p>}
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
                            {update.busy && <LoaderCircle className="spin" size={16} strokeWidth={1.5} />}
                            {update.busy ? t('Обновляю', 'Updating') : t('Обновить', 'Update')}
                        </button>
                    }
                />
            )}
            {!simple && state.linked && settings.default.action !== 'smart' && (
                <Notice kind="warn" title={t('Сайты из списка идут мимо сервера', 'Listed sites bypass your server')}>
                    {t(
                        'На странице «Правила» для всех остальных сайтов выбран не ваш сервер. Откройте там «Все остальные сайты» и выберите «По списку сервера».',
                        'On the Rules page, all other sites do not use your server. Open "All other sites" there and choose "By the server list".',
                    )}
                </Notice>
            )}
            {!simple && <Route tone={tone} state={state} />}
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
                    <small>
                        {t(
                            'На паузе сайты открываются без сервера. Потом Smart DNS включится сам',
                            'While paused, sites open without the server. Then Smart DNS turns on by itself',
                        )}
                    </small>
                </div>
            )}
            {!state.on && (
                <div className="actions">
                    <button
                        type="button"
                        className="primary"
                        disabled={busy}
                        onClick={() => run(() => backend.SetPower(true, 0))}
                    >
                        {state.resumeAt ? t('Включить сейчас', 'Turn on now') : t('Включить Smart DNS', 'Turn on Smart DNS')}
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
                            {t('Исправить', 'Fix')}
                        </button>
                    }
                >
                    {t(
                        'В браузере включён «Безопасный DNS», поэтому сайты из списка открываются мимо вашего сервера. Нажмите «Исправить» и перезапустите браузер. Он напишет, что им управляет организация, так и должно быть.',
                        'Secure DNS is on in the browser, so listed sites open past your server. Click "Fix" and restart the browser. It will say that your organization manages it. That is expected.',
                    )}
                </Notice>
            )}
            {!simple && (state.linked || state.main) && (
                <fieldset className="card modes">
                    <legend>
                        {t('Что делать, если сервер перестанет отвечать', 'What to do if the server stops answering')}
                    </legend>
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
                    closed={!state.on || state.health !== 'up'}
                    onSave={apps => onSave({ ...settings, apps })}
                />
            )}
            {onLists && <AdsCard settings={settings} onSave={onSave} onMore={onLists} />}
            <section className="card server">
                <div>
                    <strong>{state.host || t('Сервер Smart DNS', 'Smart DNS server')}</strong>
                    <small>{linkedText(state)}</small>
                </div>
                <button type="button" className="secondary" onClick={onRelink}>
                    {state.linked ? t('Сменить или отключить', 'Change or disconnect') : t('Подключить', 'Connect')}
                </button>
            </section>
        </>
    );
}
