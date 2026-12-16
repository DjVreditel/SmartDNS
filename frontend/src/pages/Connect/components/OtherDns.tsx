import { useState } from 'react';
import Dialog from 'shared/components/Dialog';
import ServerFields from 'shared/components/ServerFields';
import { t } from 'shared/helpers/language';
import { named, newServer } from 'shared/helpers/servers';
import { useAction } from 'shared/hooks/useAction';
import { backend } from 'shared/services/backend';

interface OtherDnsProps {
    onDone: () => Promise<void>;
    onClose: () => void;
}

export default function OtherDns({ onDone, onClose }: OtherDnsProps) {
    const [server, setServer] = useState(newServer);

    const { run, busy, error } = useAction(onDone);

    return (
        <Dialog
            title={t('NextDNS или другой DNS', 'NextDNS or another DNS')}
            error={error}
            onSubmit={() => run(() => backend.ConnectAlone([named(server)]))}
            onClose={onClose}
            actions={
                <button type="submit" className="primary" disabled={busy}>
                    {busy ? t('Подключаю', 'Connecting') : t('Подключить', 'Connect')}
                </button>
            }
        >
            <ServerFields value={server} onChange={setServer} />
        </Dialog>
    );
}
