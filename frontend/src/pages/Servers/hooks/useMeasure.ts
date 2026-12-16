import { useRef, useState } from 'react';
import { backend } from 'shared/services/backend';
import type { Server } from 'shared/services/types';
import type { Result } from '../helpers/servers';

interface Target {
    key: string;
    server: Server;
}

export function useMeasure() {
    const [results, setResults] = useState<Record<string, Result>>({});
    const [left, setLeft] = useState(0);

    const turn = useRef(0);

    const stop = () => {
        turn.current += 1;
        setLeft(0);
    };

    const measure = async (targets: Target[], domain = '', parallel = 10) => {
        stop();
        const own = turn.current;
        const queue = [...targets];
        setLeft(queue.length);
        setResults(old => ({ ...old, ...Object.fromEntries(targets.map(({ key }) => [key, {}])) }));
        const work = async () => {
            for (let next = queue.shift(); next && own === turn.current; next = queue.shift()) {
                const { key, server } = next;
                const result = await backend.Measure(server, '', domain).then(
                    ms => ({ ms }),
                    reason => ({ error: String(reason) }),
                );
                if (own !== turn.current) return;
                setResults(old => ({ ...old, [key]: result }));
                setLeft(count => count - 1);
            }
        };
        await Promise.all(Array.from({ length: parallel }, work));
    };

    return { results, left, measure, stop };
}
