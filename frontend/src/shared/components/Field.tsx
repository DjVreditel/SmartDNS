import type { ReactNode } from 'react';

interface FieldProps {
    label: string;
    hint?: ReactNode;
    error?: string;
    children: ReactNode;
}

export default function Field({ label, hint, error, children }: FieldProps) {
    return (
        <label className="field">
            <span className="field-label">{label}</span>
            {children}
            {error && (
                <span className="field-error" role="alert">
                    {error}
                </span>
            )}
            {hint && !error && <span className="field-hint">{hint}</span>}
        </label>
    );
}
