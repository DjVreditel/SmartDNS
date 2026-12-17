import { Component, type ReactNode } from 'react';
import Notice from 'shared/components/Notice';
import { t } from 'shared/helpers/language';

interface PageBoundaryState {
    broken: boolean;
}

export default class PageBoundary extends Component<{ children: ReactNode }, PageBoundaryState> {
    state: PageBoundaryState = { broken: false };

    static getDerivedStateFromError() {
        return { broken: true };
    }

    render() {
        if (!this.state.broken) return this.props.children;
        return (
            <Notice
                kind="bad"
                title={t('Страница не открылась', 'The page did not open')}
                action={
                    <button type="button" className="secondary" onClick={() => this.setState({ broken: false })}>
                        {t('Попробовать ещё раз', 'Try again')}
                    </button>
                }
            >
                {t(
                    'Защита работает как прежде, другие страницы доступны.',
                    'Protection works as before, other pages are available.',
                )}
            </Notice>
        );
    }
}
