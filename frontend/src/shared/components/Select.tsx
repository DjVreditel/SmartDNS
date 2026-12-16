import { ChevronDown } from 'lucide-react';

export interface Option<T extends string> {
    id: T;
    title: string;
    group?: string;
}

interface SelectProps<T extends string> {
    value: T;
    options: Option<T>[];
    disabled?: boolean;
    onChange: (value: T) => void;
}

export default function Select<T extends string>({ value, options, disabled, onChange }: SelectProps<T>) {
    const groups = [...new Set(options.map(({ group }) => group))];

    const pick = (id: string) => {
        const found = options.find(option => option.id === id);
        if (found) onChange(found.id);
    };

    return (
        <span className="select">
            <select value={value} disabled={disabled} onChange={event => pick(event.target.value)}>
                {groups.map(group => {
                    const items = options
                        .filter(option => option.group === group)
                        .map(({ id, title }) => (
                            <option key={id} value={id}>
                                {title}
                            </option>
                        ));
                    return group ? (
                        <optgroup key={group} label={group}>
                            {items}
                        </optgroup>
                    ) : (
                        items
                    );
                })}
            </select>
            <ChevronDown size={16} strokeWidth={1.5} />
        </span>
    );
}
