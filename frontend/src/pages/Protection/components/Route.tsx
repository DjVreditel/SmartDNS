import { Globe, Laptop, Server, X } from 'lucide-react';
import { t } from 'shared/helpers/language';
import type { State } from 'shared/services/types';
import type { Look } from '../helpers/describe';

interface RouteProps {
    tone: Look['tone'];
    state: State;
}

export default function Route({ tone, state: { on, mode, host, linked, main } }: RouteProps) {
    const reachable = !on || tone === 'good';
    const ownIp = !on || (tone === 'bad' && mode === 'normal');
    const listed =
        ownIp || !linked
            ? t('видят ваш IP', 'see your IP')
            : reachable
              ? t('видят IP сервера', "see the server's IP")
              : t('закрыты', 'blocked');
    const others =
        reachable || (tone === 'bad' && mode !== 'lock')
            ? t('остальные сайты как обычно', 'all other sites as usual')
            : t('остальные сайты закрыты', 'all other sites blocked');

    return (
        <figure className={`route ${tone} ${linked ? '' : 'plain'}`}>
            <div className="stop">
                <span className="stop-icon">
                    <Laptop size={20} strokeWidth={1.5} />
                </span>
                <strong>{t('Компьютер', 'Computer')}</strong>
            </div>
            <div className="stop via">
                <span className="stop-icon">
                    <Server size={20} strokeWidth={1.5} />
                </span>
                <strong>{linked ? t('Ваш сервер', 'Your server') : main || t('DNS Windows', 'Windows DNS')}</strong>
                {linked && <small>{host}</small>}
                {!reachable && (
                    <span className="cut">
                        <X size={16} strokeWidth={2} />
                    </span>
                )}
            </div>
            <div className="stop">
                <span className="stop-icon">
                    <Globe size={20} strokeWidth={1.5} />
                </span>
                <strong>{linked ? t('Сайты из списка', 'Listed sites') : t('Сайты', 'Sites')}</strong>
                <small>{listed}</small>
            </div>
            {linked && (
                <figcaption>
                    <span>{others}</span>
                </figcaption>
            )}
        </figure>
    );
}
