import { useState } from 'react';

export function useAction(after?: () => Promise<void>) {
    const [error, setError] = useState('');
    const [busy, setBusy] = useState(false);

    const run = async (action: () => Promise<void>) => {
        setBusy(true);
        setError('');
        try {
            await action();
            await after?.();
            return true;
        } catch (reason) {
            setError(reason instanceof Error ? reason.message : String(reason));
            return false;
        } finally {
            setBusy(false);
        }
    };

    return { run, busy, error };
}
