import { useCallback, useEffect, useState } from 'react';
import { LoaderCircle } from 'lucide-react';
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
                    'Окно можно закрыть: Smart DNS продолжит работать в фоне',
                    'You can close this window: Smart DNS keeps working in the background',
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
                    {t(
                        'Если выключить, после перезагрузки Smart DNS придётся запускать из этого окна',
                        'If you turn this off, start Smart DNS from this window after each restart',
                    )}
                </Toggle>
                <Toggle
                    title={t('Значок возле часов', 'Icon next to the clock')}
                    checked={!preferences.hideTray}
                    onChange={visible => onPreferences({ hideTray: !visible })}
                >
                    {t(
                        'Из него можно поставить паузу. Если скрыть значок, Smart DNS продолжит работать, но не предупредит, что сервер перестал отвечать',
                        'Use it to pause. If you hide it, Smart DNS keeps working but will not warn you when the server stops answering',
                    )}
                </Toggle>
                <Toggle
                    title={t('Не давать браузерам обходить Smart DNS', 'Keep browsers from bypassing Smart DNS')}
                    checked={options?.browsers ?? false}
                    disabled={busy || !options}
                    onChange={on => run(() => backend.SetBrowsers(on))}
                >
                    {t(
                        'Выключает в них «Безопасный DNS». Действует в Chrome, Edge, Яндекс Браузере, Brave, Vivaldi и Firefox. Браузер напишет, что им управляет организация: так и должно быть',
                        'Turns off their secure DNS. Works in Chrome, Edge, Yandex Browser, Brave, Vivaldi and Firefox. The browser will say that your organization manages it, that is expected',
                    )}
                </Toggle>
                <Toggle
                    title={t('Настройки меняет только администратор', 'Only an administrator changes the settings')}
                    checked={state.adminOnly}
                    disabled={busy}
                    onChange={on => run(() => backend.SetAdminOnly(on))}
                >
                    {t(
                        'Другие пользователи этого компьютера увидят состояние и журнал, но не смогут ничего изменить',
                        'Other users of this computer see the status and the log but cannot change anything',
                    )}
                </Toggle>
            </section>
            <section className="card stack">
                <h2>{t('Сохранять журнал на диск', 'Save the log to disk')}</h2>
                <Field
                    label={t('Что сохранять', 'What to save')}
                    hint={t('Файлы хранятся 30 дней', 'Files are kept for 30 days')}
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
                        {update.found === '' && t('У вас последняя версия', 'You have the latest version')}
                    </small>
                    <button type="button" className="link" onClick={() => backend.OpenGitHub()}>
                        {t('Страница программы на GitHub', 'Program page on GitHub')}
                    </button>
                </div>
                <button
                    type="button"
                    className={update.found ? 'primary' : 'secondary'}
                    disabled={update.busy}
                    onClick={update.found ? update.install : update.check}
                >
                    {update.busy && <LoaderCircle className="spin" size={18} strokeWidth={1.5} />}
                    {update.busy
                        ? update.found
                            ? t('Обновляю', 'Updating')
                            : t('Проверяю', 'Checking')
                        : update.found
                          ? t('Обновить', 'Update')
                          : t('Проверить обновления', 'Check for updates')}
                </button>
            </section>
            <section className="card server">
                <div>
                    <strong>{t('Полностью остановить Smart DNS', 'Stop Smart DNS completely')}</strong>
                    <small>
                        {t(
                            'Интернет станет таким, как до установки, и все запреты снимутся. Программы из списка «Не пускать в интернет без Smart DNS» тоже выйдут в сеть. Запустить снова можно из этого окна',
                            'The internet works as it did before the installation, all blocks are lifted. Programs on the "Keep offline without Smart DNS" list go online too. You can start it again from this window',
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
