import { type SubmitEvent, useState } from 'react';
import { LoaderCircle } from 'lucide-react';
import Field from 'shared/components/Field';
import { t } from 'shared/helpers/language';
import { useAction } from 'shared/hooks/useAction';
import { backend } from 'shared/services/backend';

interface LinkFormProps {
    onDone: () => Promise<void>;
    onCancel?: () => void;
}

export default function LinkForm({ onDone, onCancel }: LinkFormProps) {
    const [link, setLink] = useState('');

    const { run, busy, error } = useAction(onDone);

    const submit = (event: SubmitEvent<HTMLFormElement>) => {
        event.preventDefault();
        run(() => backend.Connect(link.trim()));
    };

    return (
        <form className="form" onSubmit={submit}>
            <Field label={t('Вставьте ссылку на сервер', 'Paste the server link')} error={error}>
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
                    {busy ? t('Подключаю', 'Connecting') : t('Подключить', 'Connect')}
                </button>
                {onCancel && (
                    <button type="button" className="secondary large" disabled={busy} onClick={onCancel}>
                        {t('Отмена', 'Cancel')}
                    </button>
                )}
            </div>
        </form>
    );
}
