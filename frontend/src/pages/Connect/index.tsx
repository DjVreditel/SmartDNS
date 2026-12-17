import { useState } from 'react';
import { FileDown, ListTree, Server } from 'lucide-react';
import Notice from 'shared/components/Notice';
import PageHeader from 'shared/components/PageHeader';
import { t } from 'shared/helpers/language';
import { useAction } from 'shared/hooks/useAction';
import { backend } from 'shared/services/backend';
import LinkForm from './components/LinkForm';
import OtherDns from './components/OtherDns';

interface ConnectProps {
    relinking: boolean;
    linked: boolean;
    onDone: () => Promise<void>;
    onClose: () => void;
    onAdvanced?: () => void;
}

export default function Connect({ relinking, linked, onDone, onClose, onAdvanced }: ConnectProps) {
    const [other, setOther] = useState(false);

    const finish = async () => {
        await onDone();
        onClose();
    };

    const { run, busy, error } = useAction();

    const load = async () => {
        const { path } = await backend.PickBackup();
        if (!path) return;
        await backend.Import(path);
        location.reload();
    };

    const alone = async () => {
        await backend.ConnectAlone([]);
        await finish();
    };

    return (
        <div className="page">
            <PageHeader
                title={
                    relinking
                        ? t('Сменить или отключить сервер', 'Change or disconnect the server')
                        : t('Подключите этот компьютер', 'Connect this computer')
                }
            >
                {t(
                    'Ссылка лежит в панели бота Smart DNS: откройте своё подключение, включите «Программа для Windows» и скопируйте ссылку. Если сервер не ваш, попросите её у владельца.',
                    'The link is in the Smart DNS bot panel: open your connection, turn on «Программа для Windows» (Windows program) and copy the link. If the server is not yours, ask its owner.',
                )}
            </PageHeader>
            <LinkForm onDone={finish} onCancel={relinking ? onClose : undefined} />
            {error && <Notice kind="bad">{error}</Notice>}
            {!relinking && onAdvanced && (
                <div className="actions">
                    <button type="button" className="secondary" onClick={onAdvanced}>
                        {t('Другие способы подключения', 'Other ways to connect')}
                    </button>
                </div>
            )}
            {!relinking && !onAdvanced && (
                <section className="card list ways">
                    <h2>{t('Если ссылки нет', 'If you have no link')}</h2>
                    <ul>
                        <li>
                            <button type="button" className="row" disabled={busy} onClick={() => run(load)}>
                                <FileDown size={18} strokeWidth={1.5} />
                                <span>
                                    <strong>{t('Загрузить свои настройки', 'Load your settings')}</strong>
                                    <small>{t('Файл, который вы сохранили раньше', 'The file you saved earlier')}</small>
                                </span>
                            </button>
                        </li>
                        <li>
                            <button type="button" className="row" disabled={busy} onClick={() => setOther(true)}>
                                <Server size={18} strokeWidth={1.5} />
                                <span>
                                    <strong>{t('NextDNS или другой DNS', 'NextDNS or another DNS')}</strong>
                                    <small>{t('Если знаете адрес своего DNS', 'If you know the address of your DNS')}</small>
                                </span>
                            </button>
                        </li>
                        <li>
                            <button type="button" className="row" disabled={busy} onClick={() => run(alone)}>
                                <ListTree size={18} strokeWidth={1.5} />
                                <span>
                                    <strong>{t('Продолжить без сервера', 'Continue without a server')}</strong>
                                    <small>
                                        {t(
                                            'Интернет останется как был. Сервер и правила можно добавить потом',
                                            'The internet stays as it is. You can add a server and rules later',
                                        )}
                                    </small>
                                </span>
                            </button>
                        </li>
                    </ul>
                </section>
            )}
            {relinking && linked && (
                <section className="card server">
                    <div>
                        <strong>{t('Отключиться от сервера', 'Disconnect from the server')}</strong>
                        <small>
                            {t(
                                'Сайты из списка будут открываться без него и увидят ваш IP-адрес. Ваши правила останутся',
                                'Listed sites will open without it and see your IP address. Your rules stay',
                            )}
                        </small>
                    </div>
                    <button type="button" className="secondary danger" disabled={busy} onClick={() => run(alone)}>
                        {t('Отключиться', 'Disconnect')}
                    </button>
                </section>
            )}
            <p className="footnote">
                {t(
                    'Windows спросит разрешение на изменения, нажмите «Да». Smart DNS будет работать в фоне и запускаться вместе с компьютером. Если удалить программу, интернет станет таким, как был.',
                    'Windows will ask you to allow the changes, click "Yes". Smart DNS works in the background and starts together with the computer. If you uninstall it, the internet works as it did before.',
                )}
            </p>
            {other && <OtherDns onDone={finish} onClose={() => setOther(false)} />}
        </div>
    );
}
