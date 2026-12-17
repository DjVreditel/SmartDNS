import { type ReactNode, type SubmitEvent, useEffect, useRef } from 'react';
import { X } from 'lucide-react';
import { t } from 'shared/helpers/language';

interface DialogProps {
    title: string;
    error?: string;
    actions: ReactNode;
    children: ReactNode;
    onSubmit: () => void;
    onClose: () => void;
}

export default function Dialog({ title, error, actions, children, onSubmit, onClose }: DialogProps) {
    const ref = useRef<HTMLDialogElement>(null);

    const submit = (event: SubmitEvent<HTMLFormElement>) => {
        event.preventDefault();
        onSubmit();
    };

    useEffect(() => {
        ref.current?.showModal();
        ref.current?.querySelector<HTMLElement>('input, select, textarea, [type=submit]')?.focus();
    }, []);

    return (
        <dialog ref={ref} aria-label={title} closedby="any" onClose={onClose}>
            <form onSubmit={submit}>
                <header>
                    <h2>{title}</h2>
                    <button type="button" className="icon-button" aria-label={t('Закрыть', 'Close')} onClick={onClose}>
                        <X size={18} strokeWidth={1.5} />
                    </button>
                </header>
                <div className="dialog-body">{children}</div>
                <footer>
                    {error && (
                        <p className="field-error" role="alert">
                            {error}
                        </p>
                    )}
                    <div className="actions">{actions}</div>
                </footer>
            </form>
        </dialog>
    );
}
