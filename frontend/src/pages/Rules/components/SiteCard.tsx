import Segments from 'shared/components/Segments';
import { t } from 'shared/helpers/language';
import type { Action, Rule, Settings, State, Verdict } from 'shared/services/types';
import { QUICK } from '../constants/actions';
import { explain } from '../helpers/explain';
import { quickAction } from '../helpers/rules';

interface SiteCardProps {
    verdict: Verdict;
    state: State;
    settings: Settings;
    onRule: (action: Action | '') => void;
    onEdit: (rule: Rule) => void;
}

export default function SiteCard({ verdict, state, settings, onRule, onEdit }: SiteCardProps) {
    const quick = quickAction(verdict);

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
                {verdict.ruleName && (
                    <button type="button" className="secondary" onClick={() => onEdit(verdict.rule)}>
                        {t('Открыть правило', 'Open the rule')}
                    </button>
                )}
            </div>
        </section>
    );
}
