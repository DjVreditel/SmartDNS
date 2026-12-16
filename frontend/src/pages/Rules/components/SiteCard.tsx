import { useState } from 'react';
import Notice from 'shared/components/Notice';
import Segments from 'shared/components/Segments';
import { t } from 'shared/helpers/language';
import { useAction } from 'shared/hooks/useAction';
import { backend } from 'shared/services/backend';
import type { Action, Opened, Rule, Settings, State, Verdict } from 'shared/services/types';
import { QUICK } from '../constants/actions';
import { explain } from '../helpers/explain';
import { openedText } from '../helpers/opened';
import { quickAction } from '../helpers/rules';

interface SiteCardProps {
    verdict: Verdict;
    state: State;
    settings: Settings;
    onRule: (action: Action | '') => void;
    onEdit: (rule: Rule) => void;
}

export default function SiteCard({ verdict, state, settings, onRule, onEdit }: SiteCardProps) {
    const [opened, setOpened] = useState<Opened>();

    const { run, busy, error } = useAction();

    const quick = quickAction(verdict);
    const result = opened && openedText(opened);

    const tryOpen = async () => {
        setOpened(undefined);
        await run(async () => setOpened(await backend.TryOpen(verdict.name)));
    };

    return (
        <section className="card site-card">
            <h2>{verdict.name}</h2>
            <p>{explain(verdict, state, settings)}</p>
            <div className="actions">
                {quick !== 'own' && (
                    <Segments
                        label={t('Правило для сайта', 'Rule for the site')}
                        value={quick}
                        options={QUICK.map(({ id, title }) => ({ id, title: t(...title) }))}
                        onChange={onRule}
                    />
                )}
                <button type="button" className="secondary" disabled={busy} onClick={tryOpen}>
                    {busy ? t('Открываю', 'Opening') : t('Попробовать открыть', 'Try to open it')}
                </button>
                {verdict.ruleName && (
                    <button type="button" className="secondary" onClick={() => onEdit(verdict.rule)}>
                        {t('Открыть правило', 'Open the rule')}
                    </button>
                )}
            </div>
            <div role="status">
                {error && <Notice kind="bad">{error}</Notice>}
                {result && <Notice kind={result.kind}>{result.text}</Notice>}
            </div>
        </section>
    );
}
