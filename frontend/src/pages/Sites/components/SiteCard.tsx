import Segments from 'shared/components/Segments';
import { RULES } from 'shared/constants/rules';
import type { Action, Mode, Verdict } from 'shared/services/types';
import { explain } from '../helpers/explain';

interface SiteCardProps {
    verdict: Verdict;
    rule: Action | '';
    mode: Mode;
    onRule: (action: Action | '') => void;
}

export default function SiteCard({ verdict, rule, mode, onRule }: SiteCardProps) {
    return (
        <section className="card site-card">
            <h2>{verdict.name}</h2>
            <p>{explain(verdict, rule, mode)}</p>
            <Segments label="Правило для сайта" value={rule} options={RULES} onChange={onRule} />
        </section>
    );
}
