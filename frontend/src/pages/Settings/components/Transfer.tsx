import { useState } from 'react';
import Dialog from 'shared/components/Dialog';
import Notice from 'shared/components/Notice';
import { t } from 'shared/helpers/language';
import { useAction } from 'shared/hooks/useAction';
import { backend } from 'shared/services/backend';
import type { PickedBackup, Settings } from 'shared/services/types';

interface TransferProps {
    linked: boolean;
    onSave: (next: Settings) => Promise<void>;
    onImported: () => void;
}

export default function Transfer({ linked, onSave, onImported }: TransferProps) {
    const [saved, setSaved] = useState('');
    const [picked, setPicked] = useState<PickedBackup>();
    const [resetting, setResetting] = useState(false);

    const { run, busy, error } = useAction();

    const pick = async () => {
        const found = await backend.PickBackup();
        if (found.path) setPicked(found);
    };

    const load = async (path: string) => {
        if (await run(() => backend.Import(path))) onImported();
    };

    const reset = async () => {
        const last = {
            name: '',
            off: false,
            hosts: [],
            file: '',
            fileCount: 0,
            server: '',
            interface: '',
            signed: false,
            validate: false,
        };
        const done = await run(() =>
            onSave({
                servers: [],
                pools: [],
                rules: [],
                apps: [],
                default: { ...last, id: 'default', action: 'smart' },
                skipDown: false,
                fileLog: 'off',
            }),
        );
        if (done) setResetting(false);
    };

    return (
        <section className="card stack">
            <h2>{t('Копия настроек', 'Settings backup')}</h2>
            <p>
                {linked
                    ? t(
                          'В файле будет всё: ссылка на сервер, серверы DNS, правила, списки и программы. Храните его как пароль: по ссылке из файла можно пользоваться вашим сервером.',
                          'The file holds everything: the server link, DNS servers, rules, lists and programs. Keep it like a password: the link inside gives access to your server.',
                      )
                    : t(
                          'В файле будет всё: серверы DNS, правила, списки и программы. Его можно открыть на новом компьютере.',
                          'The file holds everything: DNS servers, rules, lists and programs. You can open it on a new computer.',
                      )}
            </p>
            {error && !picked && !resetting && <Notice kind="bad">{error}</Notice>}
            {saved && <Notice kind="good">{saved}</Notice>}
            <div className="actions wrap">
                <button
                    type="button"
                    className="secondary"
                    disabled={busy}
                    onClick={() => run(async () => setSaved(await backend.Export()))}
                >
                    {t('Сохранить в файл', 'Save to a file')}
                </button>
                <button type="button" className="secondary" disabled={busy} onClick={() => run(pick)}>
                    {t('Загрузить из файла', 'Load from a file')}
                </button>
                <button type="button" className="secondary danger" disabled={busy} onClick={() => setResetting(true)}>
                    {t('Сбросить', 'Reset')}
                </button>
            </div>
            {picked && (
                <Dialog
                    title={t('Загрузить настройки?', 'Load the settings?')}
                    error={error}
                    onSubmit={() => load(picked.path)}
                    onClose={() => setPicked(undefined)}
                    actions={
                        <button type="submit" className="primary" disabled={busy}>
                            {busy ? t('Загружаю', 'Loading') : t('Загрузить', 'Load')}
                        </button>
                    }
                >
                    <p>
                        {t(
                            `Они заменят нынешние. В файле серверов: ${picked.servers}, правил: ${picked.rules}.`,
                            `They replace the current ones. Servers in the file: ${picked.servers}, rules: ${picked.rules}.`,
                        )}
                    </p>
                    {picked.host && <p>{t(`Подключение к ${picked.host}`, `Connection to ${picked.host}`)}</p>}
                </Dialog>
            )}
            {resetting && (
                <Dialog
                    title={t('Сбросить настройки?', 'Reset the settings?')}
                    error={error}
                    onSubmit={reset}
                    onClose={() => setResetting(false)}
                    actions={
                        <button type="submit" className="primary" disabled={busy}>
                            {t('Сбросить', 'Reset')}
                        </button>
                    }
                >
                    <p>
                        {t(
                            'Серверы DNS, пулы, правила, списки и выбранные программы удалятся. Связь с сервером Smart DNS останется.',
                            'DNS servers, pools, rules, lists and chosen programs are deleted. The Smart DNS connection stays.',
                        )}
                    </p>
                </Dialog>
            )}
        </section>
    );
}
