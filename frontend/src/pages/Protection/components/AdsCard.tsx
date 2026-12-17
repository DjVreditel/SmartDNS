import { ADS } from 'pages/Lists/constants/catalog';
import { listState } from 'pages/Lists/helpers/listState';
import { useBlockLists } from 'pages/Lists/hooks/useBlockLists';
import Toggle from 'shared/components/Toggle';
import { t } from 'shared/helpers/language';
import type { Settings } from 'shared/services/types';

interface AdsCardProps {
    settings: Settings;
    onSave: (settings: Settings) => Promise<void>;
    onMore: () => void;
}

export default function AdsCard({ settings, onSave, onMore }: AdsCardProps) {
    const { ruleOf, connect, disconnect, busy, error } = useBlockLists(settings, onSave);

    const rule = ruleOf(ADS.url);

    return (
        <section className="card ads">
            <Toggle
                title={t('Убирать рекламу', 'Block ads')}
                checked={!!rule}
                disabled={busy}
                onChange={on => (on ? connect(t(...ADS.title), ADS.url) : disconnect(ADS.url))}
            >
                {rule
                    ? listState(rule)
                    : t(
                          'Реклама и счётчики пропадут на сайтах и в программах',
                          'Ads and trackers disappear on sites and in programs',
                      )}
            </Toggle>
            {error && (
                <p className="field-error" role="alert">
                    {error}
                </p>
            )}
            <button type="button" className="link" onClick={onMore}>
                {t(
                    'Другие списки: вирусы, сайты для взрослых, обход блокировок',
                    'More lists: malware, adult sites, unblocking',
                )}
            </button>
        </section>
    );
}
