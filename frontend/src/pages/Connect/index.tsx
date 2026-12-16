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
}

export default function Connect({ relinking, linked, onDone, onClose }: ConnectProps) {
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
                        ? t('Ссылка на сервер Smart DNS', 'Smart DNS server link')
                        : t('Подключите этот компьютер', 'Connect this computer')
                }
            >
                {t(
                    'Ссылку даёт бот Smart DNS: откройте в нём своё устройство, найдите раздел Windows и скопируйте адрес DoH. Если сервер не ваш, попросите ссылку у владельца.',
                    'The Smart DNS bot gives you the link: open your device there, find the Windows section and copy the DoH address. If the server is not yours, ask its owner for a link.',
                )}
            </PageHeader>
            <LinkForm onDone={finish} onCancel={relinking ? onClose : undefined} />
            {error && <Notice kind="bad">{error}</Notice>}
            {!relinking && (
                <section className="card list ways">
                    <h2>{t('Без ссылки', 'Without a link')}</h2>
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
                                    <small>DoH, DoH3, DoT, DoQ, DNSCrypt</small>
                                </span>
                            </button>
                        </li>
                        <li>
                            <button type="button" className="row" disabled={busy} onClick={() => run(alone)}>
                                <ListTree size={18} strokeWidth={1.5} />
                                <span>
                                    <strong>{t('Только свои правила', 'Only your own rules')}</strong>
                                    <small>
                                        {t(
                                            'Серверы и правила добавите потом, пока работает DNS Windows',
                                            'Add servers and rules later, Windows DNS works for now',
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
                                'Ссылка удалится, останутся ваши серверы DNS и правила',
                                'The link is deleted, your DNS servers and rules stay',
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
                    'Windows спросит разрешение на изменения. Программа установится как служба и будет запускаться вместе с компьютером. После удаления вернутся прежние настройки DNS.',
                    'Windows will ask you to allow the changes. The program installs as a service and starts together with the computer. Uninstalling it brings your previous DNS settings back.',
                )}
            </p>
            {other && <OtherDns onDone={finish} onClose={() => setOther(false)} />}
        </div>
    );
}
