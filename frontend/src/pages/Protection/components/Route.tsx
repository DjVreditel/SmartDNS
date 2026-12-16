import { Globe, Laptop, Server, X } from 'lucide-react';
import type { State } from 'shared/services/types';
import type { Look } from '../helpers/describe';

interface RouteProps {
    tone: Look['tone'];
    state: State;
}

export default function Route({ tone, state: { on, mode, host } }: RouteProps) {
    const reachable = !on || tone === 'good';
    const ownIp = !on || (tone === 'bad' && mode === 'normal');
    const listed = ownIp ? 'видят ваш IP' : reachable ? 'видят IP сервера' : 'закрыты';
    const others = reachable || (tone === 'bad' && mode !== 'lock') ? 'остальные сайты напрямую' : 'остальные сайты закрыты';

    return (
        <figure className={`route ${tone}`}>
            <div className="stop">
                <span className="stop-icon">
                    <Laptop size={20} strokeWidth={1.5} />
                </span>
                <strong>Компьютер</strong>
            </div>
            <div className="stop via">
                <span className="stop-icon">
                    <Server size={20} strokeWidth={1.5} />
                </span>
                <strong>Ваш сервер</strong>
                <small>{host}</small>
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
                <strong>Сайты из списка</strong>
                <small>{listed}</small>
            </div>
            <figcaption>
                <span>{others}</span>
            </figcaption>
        </figure>
    );
}
