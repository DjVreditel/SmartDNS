import { type SubmitEvent, useState } from 'react';
import { LoaderCircle } from 'lucide-react';
import Field from 'shared/components/Field';
import PageHeader from 'shared/components/PageHeader';
import { useAction } from 'shared/hooks/useAction';
import { backend } from 'shared/services/backend';

interface ConnectProps {
    cancellable: boolean;
    onDone: () => Promise<void>;
    onClose: () => void;
}

export default function Connect({ cancellable, onDone, onClose }: ConnectProps) {
    const [link, setLink] = useState('');

    const { run, busy, error } = useAction(onDone);

    const submit = async (event: SubmitEvent<HTMLFormElement>) => {
        event.preventDefault();
        if (await run(() => backend.Connect(link.trim()))) onClose();
    };

    return (
        <form className="page" onSubmit={submit}>
            <PageHeader title={cancellable ? 'Другая ссылка на сервер' : 'Подключите этот компьютер'}>
                Ссылку даёт бот Smart DNS: откройте в нём своё устройство, найдите раздел Windows и скопируйте адрес DoH. Если
                сервер не ваш, попросите ссылку у владельца.
            </PageHeader>
            <Field label="Ссылка" error={error}>
                <input
                    autoFocus
                    value={link}
                    disabled={busy}
                    spellCheck={false}
                    autoComplete="off"
                    placeholder="https://dns.example.com:8443/dns-query/…"
                    onChange={event => setLink(event.target.value)}
                />
            </Field>
            <div className="actions">
                <button type="submit" className="primary large" disabled={busy || !link.trim()}>
                    {busy && <LoaderCircle className="spin" size={18} strokeWidth={1.5} />}
                    {busy ? 'Подключаю' : 'Подключить'}
                </button>
                {cancellable && (
                    <button type="button" className="secondary large" disabled={busy} onClick={onClose}>
                        Отмена
                    </button>
                )}
            </div>
            <p className="footnote">
                Windows спросит разрешение на изменения. Программа установится как служба и будет запускаться вместе с
                компьютером. После удаления вернутся прежние настройки DNS.
            </p>
        </form>
    );
}
