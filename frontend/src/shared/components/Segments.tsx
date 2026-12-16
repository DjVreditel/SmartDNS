import { useId } from 'react';
import type { LucideIcon } from 'lucide-react';

interface SegmentsProps<T extends string> {
    label: string;
    value: T;
    options: { id: T; title: string; icon?: LucideIcon }[];
    onChange: (value: T) => void;
}

export default function Segments<T extends string>({ label, value, options, onChange }: SegmentsProps<T>) {
    const group = useId();

    return (
        <div className="segments" role="radiogroup" aria-label={label}>
            {options.map(({ id, title, icon: Icon }) => (
                <label key={id} title={Icon && title}>
                    <input type="radio" name={group} aria-label={title} checked={id === value} onChange={() => onChange(id)} />
                    {Icon ? <Icon size={16} strokeWidth={1.5} /> : title}
                </label>
            ))}
        </div>
    );
}
