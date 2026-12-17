import { useState } from 'react';
import Dialog from 'shared/components/Dialog';
import ServerFields from 'shared/components/ServerFields';
import { t } from 'shared/helpers/language';
import { named } from 'shared/helpers/servers';
import { useAction } from 'shared/hooks/useAction';
import { backend } from 'shared/services/backend';
import type { Server } from 'shared/services/types';

interface ServerEditorProps {
    initial: Server;
    isNew: boolean;
    usedIn?: string;
    onSave: (server: Server) => Promise<void>;
    onDelete: () => Promise<void>;
    onClose: () => void;
}

export default function ServerEditor({ initial, isNew, usedIn, onSave, onDelete, onClose }: ServerEditorProps) {
    const [server, setServer] = useState(initial);
    const [copied, setCopied] = useState(false);

    const { run, busy, error } = useAction();

    const finish = async (action: () => Promise<void>) => {
        if (await run(action)) onClose();
    };

    const copy = async () => {
        await backend.Copy(await backend.Stamp(named(server)));
        setCopied(true);
    };

    return (
        <Dialog
            title={isNew ? t('Новый сервер', 'New server') : t('Сервер', 'Server')}
            error={error}
            onSubmit={() => finish(() => onSave(named(server)))}
            onClose={onClose}
            actions={
                <>
                    {!isNew && (
                        <>
                            <button
                                type="button"
                                className="secondary danger"
                                disabled={busy || Boolean(usedIn)}
                                title={usedIn && t(`Его использует правило «${usedIn}»`, `The rule "${usedIn}" uses it`)}
                                onClick={() => finish(onDelete)}
                            >
                                {t('Удалить', 'Delete')}
                            </button>
                            <button type="button" className="secondary" disabled={busy} onClick={() => run(copy)}>
                                {copied ? t('Скопировано', 'Copied') : t('Скопировать ссылку sdns://', 'Copy the sdns:// link')}
                            </button>
                        </>
                    )}
                    <button type="submit" className="primary" disabled={busy}>
                        {t('Сохранить', 'Save')}
                    </button>
                </>
            }
        >
            <ServerFields relays value={server} onChange={setServer} />
        </Dialog>
    );
}
