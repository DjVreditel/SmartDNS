import { useCallback, useEffect, useState } from 'react';
import Field from 'shared/components/Field';
import Notice from 'shared/components/Notice';
import PageHeader from 'shared/components/PageHeader';
import Select from 'shared/components/Select';
import Toggle from 'shared/components/Toggle';
import { t } from 'shared/helpers/language';
import { useAction } from 'shared/hooks/useAction';
import { backend } from 'shared/services/backend';
import type { Update } from 'shared/hooks/useUpdate';
import type { Options, Preferences, Settings as Saved, State } from 'shared/services/types';
import Transfer from './components/Transfer';
import { LEVELS } from './constants/levels';

interface SettingsProps {
    state: State;
    settings: Saved;
    preferences: Preferences;
    version: string;
    update: Update;
    onPreferences: (next: Partial<Preferences>) => void;
    onSave: (next: Saved) => Promise<void>;
    onChanged: () => Promise<void>;
}

export default function Settings({
    state,
    settings,
    preferences,
    version,
    update,
    onPreferences,
    onSave,
    onChanged,
}: SettingsProps) {
    const [options, setOptions] = useState<Options>();

    const load = useCallback(() => backend.Options().then(setOptions), []);

    const { run, busy, error } = useAction(async () => {
        await Promise.all([load(), onChanged()]);
    });

    useEffect(() => {
        load().catch(() => undefined);
    }, [load]);

    return (
        <>
            <PageHeader title={t('Настройки', 'Settings')}>
                {t(
                    'Окно можно закрыть: защита, правила и серверы работают в службе Windows и без него.',
                    'You can close the window: protection, rules and servers run in a Windows service without it.',
                )}
            </PageHeader>
            {error && <Notice kind="bad">{error}</Notice>}
            <section className="card stack">
                <Toggle
                    title={t('Запускать вместе с Windows', 'Start with Windows')}
                    checked={options?.autostart ?? true}
                    disabled={busy || !options}
                    onChange={on => run(() => backend.SetAutostart(on))}
                >
                    {t('Служба работает ещё до входа в систему', 'The service works even before you sign in')}
                </Toggle>
                <Toggle
                    title={t('Значок возле часов', 'Icon next to the clock')}
                    checked={!preferences.hideTray}
                    onChange={visible => onPreferences({ hideTray: !visible })}
                >
                    {t(
                        'Без значка всё работает, но уведомлений о сбоях сервера не будет',
                        'Everything works without it, but there are no notifications about server failures',
                    )}
                </Toggle>
                <Toggle
                    title={t('Выключать «Безопасный DNS» в браузерах', 'Turn off secure DNS in browsers')}
                    checked={options?.browsers ?? false}
                    disabled={busy || !options}
                    onChange={on => run(() => backend.SetBrowsers(on))}
                >
                    {t(
                        'С ним браузер спрашивает адреса мимо сервера. Действует на Chrome, Edge, Яндекс Браузер, Brave, Vivaldi и Firefox',
                        'With it a browser asks for addresses past the server. Works for Chrome, Edge, Yandex Browser, Brave, Vivaldi and Firefox',
                    )}
                </Toggle>
                <Toggle
                    title={t('Настройки меняет только администратор', 'Only an administrator changes the settings')}
                    checked={state.adminOnly}
                    disabled={busy}
                    onChange={on => run(() => backend.SetAdminOnly(on))}
                >
                    {t(
                        'Остальные увидят состояние и журнал, но ничего не переключат',
                        'Others see the status and the log but cannot switch anything',
                    )}
                </Toggle>
            </section>
            <section className="card stack">
                <h2>{t('Журнал в файле', 'Log file')}</h2>
                <Field
                    label={t('Что записывать', 'What to write')}
                    hint={t('Файл за каждый день, хранится 30 дней', 'One file a day, kept for 30 days')}
                >
                    <Select
                        value={settings.fileLog}
                        options={LEVELS.map(({ id, title }) => ({ id, title: t(...title) }))}
                        disabled={busy}
                        onChange={fileLog => run(() => onSave({ ...settings, fileLog }))}
                    />
                </Field>
                <div className="measure">
                    <code>{options?.logDir}</code>
                    <button type="button" className="link" disabled={busy} onClick={() => run(() => backend.OpenLogDir())}>
                        {t('Открыть папку', 'Open the folder')}
                    </button>
                    <button type="button" className="link" disabled={busy} onClick={() => run(() => backend.PickLogDir())}>
                        {t('Выбрать другую', 'Choose another')}
                    </button>
                </div>
            </section>
            <Transfer linked={state.linked} onSave={onSave} onImported={() => location.reload()} />
            {update.error && <Notice kind="bad">{update.error}</Notice>}
            <section className="card server">
                <div>
                    <strong>{t(`Версия ${version}`, `Version ${version}`)}</strong>
                    <small role="status">
                        {update.found && t(`Можно обновить до ${update.found}`, `You can update to ${update.found}`)}
                        {update.found === '' && t('Новее пока нет', 'There is nothing newer yet')}
                        {update.found === undefined && t('Новые версии выходят на GitHub', 'New versions come out on GitHub')}
                    </small>
                </div>
                <button
                    type="button"
                    className={update.found ? 'primary' : 'secondary'}
                    disabled={update.busy}
                    onClick={update.found ? update.install : update.check}
                >
                    {update.found ? t('Обновить', 'Update') : t('Проверить', 'Check')}
                </button>
            </section>
            <section className="card server">
                <div>
                    <strong>{t('Остановить службу', 'Stop the service')}</strong>
                    <small>
                        {t(
                            'Прежние настройки DNS вернутся, правила и запреты перестанут действовать',
                            'Your previous DNS settings come back, rules and blocks stop working',
                        )}
                    </small>
                </div>
                <button type="button" className="secondary" disabled={busy} onClick={() => run(() => backend.StopService())}>
                    {t('Остановить', 'Stop')}
                </button>
            </section>
        </>
    );
}
