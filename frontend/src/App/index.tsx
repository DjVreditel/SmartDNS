import { useState } from 'react';
import Connect from 'pages/Connect';
import Journal from 'pages/Journal';
import Protection from 'pages/Protection';
import Sites from 'pages/Sites';
import Stopped from 'pages/Stopped';
import { usePoll } from 'shared/hooks/usePoll';
import { backend } from 'shared/services/backend';
import Rail, { type PageId } from './components/Rail';

const loadStatus = () => backend.Status();

export default function App() {
    const [page, setPage] = useState<PageId>('protection');
    const [relink, setRelink] = useState(false);
    const [site, setSite] = useState('');

    const { data: status, refresh } = usePoll(loadStatus, 1000);

    const openRule = (name: string) => {
        setSite(name);
        setPage('sites');
    };

    const select = (next: PageId) => {
        setSite('');
        setPage(next);
    };

    if (!status) return null;

    const { installed, running, state, version } = status;

    if (!installed || relink || (running && state.health === 'unlinked')) {
        return (
            <main className="alone">
                <Connect cancellable={relink} onDone={refresh} onClose={() => setRelink(false)} />
            </main>
        );
    }
    if (!running) {
        return (
            <main className="alone">
                <Stopped onDone={refresh} />
            </main>
        );
    }
    return (
        <div className="app">
            <Rail page={page} version={version} onSelect={select} />
            <main>
                <div key={page} className="page">
                    {page === 'protection' && <Protection state={state} onChanged={refresh} onRelink={() => setRelink(true)} />}
                    {page === 'sites' && <Sites key={site} state={state} initial={site} onChanged={refresh} />}
                    {page === 'journal' && <Journal onRule={openRule} />}
                </div>
            </main>
        </div>
    );
}
