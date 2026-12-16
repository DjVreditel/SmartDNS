import type { ReactNode } from 'react';
import { CircleAlert, CircleCheck, Info, OctagonX } from 'lucide-react';

const ICONS = { info: Info, good: CircleCheck, warn: CircleAlert, bad: OctagonX };

interface NoticeProps {
    kind: keyof typeof ICONS;
    title?: string;
    children?: ReactNode;
    action?: ReactNode;
}

export default function Notice({ kind, title, children, action }: NoticeProps) {
    const Icon = ICONS[kind];

    return (
        <div className={`notice ${kind}`} role={kind === 'bad' ? 'alert' : undefined}>
            <Icon size={18} strokeWidth={1.5} />
            <div className="notice-text">
                {title && <strong>{title}</strong>}
                {children && <div>{children}</div>}
            </div>
            {action}
        </div>
    );
}
