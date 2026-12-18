import { useState } from 'react';
import Dialog from 'shared/components/Dialog';
import Field from 'shared/components/Field';
import Toggle from 'shared/components/Toggle';
import { t } from 'shared/helpers/language';
import { useAction } from 'shared/hooks/useAction';
import type { Pool, Server } from 'shared/services/types';
import { about } from '../helpers/servers';

interface PoolEditorProps {
    initial: Pool;
    isNew: boolean;
    usedIn?: string;
    servers: Server[];
    onSave: (pool: Pool) => Promise<void>;
    onDelete: () => Promise<void>;
    onClose: () => void;
}

export default function PoolEditor({ initial, isNew, usedIn, servers, onSave, onDelete, onClose }: PoolEditorProps) {
    const [pool, setPool] = useState(initial);

    const { run, busy, error } = useAction();

    const finish = async (action: () => Promise<void>) => {
        if (await run(action)) onClose();
    };

    const toggle = (id: string, on: boolean) =>
        setPool({ ...pool, servers: on ? [...pool.servers, id] : pool.servers.filter(old => old !== id) });

    return (
        <Dialog
            title={isNew ? t('Новая группа', 'New group') : t('Группа', 'Group')}
            error={error}
            onSubmit={() => finish(() => onSave(pool))}
            onClose={onClose}
            actions={
                <>
                    {!isNew && (
                        <button
                            type="button"
                            className="secondary danger"
                            disabled={busy || Boolean(usedIn)}
                            title={usedIn && t(`Его использует правило «${usedIn}»`, `The rule "${usedIn}" uses it`)}
                            onClick={() => finish(onDelete)}
                        >
                            {t('Удалить', 'Delete')}
                        </button>
                    )}
                    <button type="submit" className="primary" disabled={busy || !pool.servers.length}>
                        {t('Сохранить', 'Save')}
                    </button>
                </>
            }
        >
            <p>
                {t(
                    'Каждый раз отвечает случайный сервер из группы, а если он не отвечает, то другой. Добавьте ретранслятор к серверам DNSCrypt, и они не узнают ваш IP-адрес.',
                    'A random server from the group answers each time, or another one if it is silent. Add a relay to DNSCrypt servers and they will not learn your IP address.',
                )}
            </p>
            <Field label={t('Название', 'Name')}>
                <input
                    value={pool.name}
                    spellCheck={false}
                    placeholder={t('Например, анонимный DNS', 'For example, anonymous DNS')}
                    onChange={event => setPool({ ...pool, name: event.target.value })}
                />
            </Field>
            <fieldset className="choices">
                <legend>{t('Серверы в группе', 'Servers in the group')}</legend>
                {servers.map(server => (
                    <Toggle
                        key={server.id}
                        title={server.name}
                        checked={pool.servers.includes(server.id)}
                        onChange={on => toggle(server.id, on)}
                    >
                        {about(server)}
                    </Toggle>
                ))}
            </fieldset>
        </Dialog>
    );
}
