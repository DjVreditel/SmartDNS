import type { ReactNode } from 'react';

interface PageHeaderProps {
    title: string;
    children?: ReactNode;
}

export default function PageHeader({ title, children }: PageHeaderProps) {
    return (
        <header className="page-header">
            <h1 tabIndex={-1}>{title}</h1>
            {children && <p>{children}</p>}
        </header>
    );
}
