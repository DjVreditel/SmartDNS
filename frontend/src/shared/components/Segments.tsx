interface SegmentsProps<T extends string> {
    label: string;
    value: T;
    options: { id: T; title: string }[];
    onChange: (value: T) => void;
}

export default function Segments<T extends string>({ label, value, options, onChange }: SegmentsProps<T>) {
    return (
        <div className="segments" role="radiogroup" aria-label={label}>
            {options.map(({ id, title }) => (
                <label key={id}>
                    <input type="radio" name={label} checked={id === value} onChange={() => onChange(id)} />
                    {title}
                </label>
            ))}
        </div>
    );
}
