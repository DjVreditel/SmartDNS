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
            url: '',
            updated: 0,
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
                listUpdate: '24h',
            }),
        );
        if (done) setResetting(false);
    };

    return (
        <section className="card stack">
            <h2>{t('Сохранить или перенести настройки', 'Save or move your settings')}</h2>
            <p>
                {linked
                    ? t(
                          'В файле будет всё: ссылка на сервер, серверы DNS, правила, списки и программы. Храните его как пароль: по ссылке из файла можно пользоваться вашим сервером.',
                          'The file holds everything: the server link, DNS servers, rules, lists and programs. Store it like a password: anyone with the link inside can use your server.',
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
                    {t('Сбросить настройки', 'Reset the settings')}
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
                            `Вместо нынешних настроек будут настройки из файла. Других DNS в нём: ${picked.servers}, правил: ${picked.rules}.`,
                            `The settings from the file replace your current ones. Other DNS servers in it: ${picked.servers}, rules: ${picked.rules}.`,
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
                            'Удалятся ваши правила, другие DNS и список программ, которых не пускать в интернет без Smart DNS. Подключение к серверу Smart DNS останется. Отменить сброс нельзя.',
                            'Your rules, other DNS servers and the list of programs kept offline without Smart DNS are deleted. The Smart DNS server stays connected. You cannot undo this.',
                        )}
                    </p>
                </Dialog>
            )}
        </section>
    );
}
