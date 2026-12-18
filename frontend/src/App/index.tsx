import { useState } from 'react';
import { ArrowLeft } from 'lucide-react';
import AskPrograms from 'pages/AskPrograms';
import Connect from 'pages/Connect';
import Journal from 'pages/Journal';
import Lists from 'pages/Lists';
import Protection from 'pages/Protection';
import Rules from 'pages/Rules';
import Servers from 'pages/Servers';
import Settings from 'pages/Settings';
import Sites from 'pages/Sites';
import Stopped from 'pages/Stopped';
import Notice from 'shared/components/Notice';
import { t } from 'shared/helpers/language';
import { usePoll } from 'shared/hooks/usePoll';
import { usePreferences } from 'shared/hooks/usePreferences';
import { useSettings } from 'shared/hooks/useSettings';
import { useUpdate } from 'shared/hooks/useUpdate';
import { backend } from 'shared/services/backend';
import type { Preferences } from 'shared/services/types';
import PageBoundary from './components/PageBoundary';
import PreferencesBar from './components/PreferencesBar';
import Rail, { type PageId } from './components/Rail';

const loadStatus = () => backend.Status();

export default function App({ initial }: { initial: Preferences }) {
    const [page, setPage] = useState<PageId>('protection');
    const [relink, setRelink] = useState(false);
    const [site, setSite] = useState('');

    const { preferences, change } = usePreferences(initial);
    const { data: status, refresh } = usePoll(loadStatus, 1000);
    const { settings, save } = useSettings(status?.state.revision ?? 0);
    const update = useUpdate();

    const openRule = (name: string) => {
        setSite(name);
        setPage('rules');
    };

    const select = (next: PageId) => {
        setSite('');
        setPage(next);
    };

    if (!status) return null;

    const { installed, running, state, version } = status;

    const simple = !preferences.advanced;

    const lockedNotice = state.locked && (
        <Notice
            kind="info"
            title={t('Менять настройки может только администратор', 'Only an administrator can change the settings')}
            action={
                <button type="button" className="secondary" onClick={() => backend.ReopenAsAdmin().catch(() => undefined)}>
                    {t('Открыть от его имени', 'Open as administrator')}
                </button>
            }
        />
    );

    if (!installed || relink || (running && state.health === 'unlinked')) {
        return (
            <main className="alone">
                <PreferencesBar value={preferences} onChange={change} />
                <Connect
                    relinking={relink}
                    linked={state.linked}
                    onDone={refresh}
                    onClose={() => setRelink(false)}
                    onAdvanced={simple ? () => change({ advanced: true }) : undefined}
                />
            </main>
        );
    }
    if (!running) {
        return (
            <main className="alone">
                <PreferencesBar value={preferences} onChange={change} />
                <Stopped onDone={refresh} />
            </main>
        );
    }
    if (simple && state.linked && settings && !settings.apps.length && !preferences.asked) {
        return (
            <main className="alone">
                <PreferencesBar value={preferences} onChange={change} />
                <AskPrograms settings={settings} onSave={save} onDone={() => change({ asked: true })} />
            </main>
        );
    }
    if (simple) {
        return (
            <main className="alone home">
                <PreferencesBar value={preferences} onChange={change} />
                <div className="page">
                    <PageBoundary>
                        {lockedNotice}
                        {page === 'settings' ? (
                            <>
                                <button type="button" className="link back" onClick={() => setPage('protection')}>
                                    <ArrowLeft size={16} strokeWidth={1.5} />
                                    {t('На главную', 'Back home')}
                                </button>
                                {settings && (
                                    <Settings
                                        state={state}
                                        settings={settings}
                                        preferences={preferences}
                                        version={version}
                                        update={update}
                                        onPreferences={change}
                                        onSave={save}
                                        onChanged={refresh}
                                    />
                                )}
                            </>
                        ) : (
                            <>
                                {settings && (
                                    <Protection
                                        simple
                                        onLists={() => {
                                            setPage('lists');
                                            change({ advanced: true });
                                        }}
                                        state={state}
                                        settings={settings}
                                        update={update}
                                        onSave={save}
                                        onChanged={refresh}
                                        onRelink={() => setRelink(true)}
                                    />
                                )}
                                <div className="actions">
                                    <button type="button" className="secondary" onClick={() => setPage('settings')}>
                                        {t('Настройки', 'Settings')}
                                    </button>
                                    <button type="button" className="secondary" onClick={() => change({ advanced: true })}>
                                        {t('Полный вид', 'Full view')}
                                    </button>
                                    <small>
                                        {t(
                                            'Журнал, свои правила для сайтов, другие DNS и остальное',
                                            'Log, your own site rules, other DNS and more',
                                        )}
                                    </small>
                                </div>
                            </>
                        )}
                    </PageBoundary>
                </div>
            </main>
        );
    }
    return (
        <div className="app">
            <Rail
                page={page}
                version={version}
                linked={state.linked}
                update={update}
                preferences={preferences}
                onPreferences={change}
                onSelect={select}
            />
            <main>
                <div key={page} className="page">
                    <PageBoundary>
                        {lockedNotice}
                        {settings && page === 'protection' && (
                            <Protection
                                simple={false}
                                state={state}
                                settings={settings}
                                update={update}
                                onSave={save}
                                onChanged={refresh}
                                onRelink={() => setRelink(true)}
                            />
                        )}
                        {state.linked && page === 'sites' && <Sites locked={state.locked} onSite={openRule} />}
                        {settings && page === 'lists' && (
                            <Lists settings={settings} linked={state.linked} locked={state.locked} onSave={save} />
                        )}
                        {settings && page === 'rules' && (
                            <Rules key={site} state={state} settings={settings} initial={site} onSave={save} />
                        )}
                        {settings && page === 'servers' && <Servers settings={settings} onSave={save} />}
                        {settings && page === 'journal' && <Journal fileLog={settings.fileLog !== 'off'} onRule={openRule} />}
                        {settings && page === 'settings' && (
                            <Settings
                                state={state}
                                settings={settings}
                                preferences={preferences}
                                version={version}
                                update={update}
                                onPreferences={change}
                                onSave={save}
                                onChanged={refresh}
                            />
                        )}
                    </PageBoundary>
                </div>
            </main>
        </div>
    );
}
