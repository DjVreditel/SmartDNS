import { t } from 'shared/helpers/language';
import type { Result } from '../helpers/servers';

export default function Rtt({ result }: { result?: Result }) {
    if (!result) return null;
    if (result.error)
        return (
            <span className="rtt bad" title={result.error}>
                {t('Не отвечает', 'No answer')}
            </span>
        );
    if (result.ms === undefined) return <span className="rtt">…</span>;
    return <span className={`rtt ${result.ms < 100 ? 'good' : 'warn'}`}>{t(`${result.ms} мс`, `${result.ms} ms`)}</span>;
}
