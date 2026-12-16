import type { ReactNode } from 'react';

interface ToggleProps {
    title: string;
    children?: ReactNode;
    checked: boolean;
    disabled?: boolean;
    onChange: (checked: boolean) => void;
}

export default function Toggle({ title, children, checked, disabled, onChange }: ToggleProps) {
    return (
        <label className="toggle">
            <input type="checkbox" checked={checked} disabled={disabled} onChange={event => onChange(event.target.checked)} />
            <span>
                {title}
                {children && <small>{children}</small>}
            </span>
        </label>
    );
}
