import { ListTree, ScrollText, ShieldCheck } from 'lucide-react';

const PAGES = [
    { id: 'protection', title: 'Защита', icon: ShieldCheck },
    { id: 'sites', title: 'Сайты', icon: ListTree },
    { id: 'journal', title: 'Журнал', icon: ScrollText },
] as const;

export type PageId = (typeof PAGES)[number]['id'];

interface RailProps {
    page: PageId;
    version: string;
    onSelect: (page: PageId) => void;
}

export default function Rail({ page, version, onSelect }: RailProps) {
    return (
        <nav className="rail" aria-label="Разделы">
            <div className="brand">Smart DNS</div>
            {PAGES.map(({ id, title, icon: Icon }) => (
                <button key={id} type="button" aria-current={id === page ? 'page' : undefined} onClick={() => onSelect(id)}>
                    <Icon size={18} strokeWidth={1.5} />
                    {title}
                </button>
            ))}
            <small>Версия {version}</small>
        </nav>
    );
}
