import { type SubmitEvent, useEffect, useState } from 'react';
import { ChevronDown, ChevronUp, Plus } from 'lucide-react';
import Notice from 'shared/components/Notice';
import PageHeader from 'shared/components/PageHeader';
import Toggle from 'shared/components/Toggle';
import { t } from 'shared/helpers/language';
import { useAction } from 'shared/hooks/useAction';
import { backend } from 'shared/services/backend';
import type { Action, Rule, Settings, State, Verdict } from 'shared/services/types';
import RuleEditor from './components/RuleEditor';
import SiteCard from './components/SiteCard';
import { actionOf, move, newRule, sitesOf } from './helpers/rules';

interface RulesProps {
    state: State;
    settings: Settings;
    initial: string;
    onSave: (next: Settings) => Promise<void>;
}

export default function Rules({ state, settings, initial, onSave }: RulesProps) {
    const [text, setText] = useState(initial);
    const [verdict, setVerdict] = useState<Verdict>();
    const [edited, setEdited] = useState<Rule>();

    const { run, busy, error } = useAction();

    const { rules } = settings;
    const isNew = edited?.id !== 'default' && !rules.some(({ id }) => id === edited?.id);

    const explain = async (name: string) => setVerdict(await backend.Explain(name));

    const save = async (next: Partial<Settings>) => {
        await onSave({ ...settings, ...next });
        if (verdict) await explain(verdict.name);
    };

    const saveRule = (rule: Rule) => {
        if (rule.id === 'default') return save({ default: rule });
        return save({ rules: isNew ? [...rules, rule] : rules.map(old => (old.id === rule.id ? rule : old)) });
    };

    const setQuick = async (name: string, action: Action | '') => {
        await backend.SetRule(name, action);
        await explain(name);
    };

    const clone = (rule: Rule) =>
        setEdited({
            ...rule,
            id: crypto.randomUUID(),
            file: '',
            fileCount: 0,
            url: '',
            updated: 0,
            name: t(`${rule.name}, копия`, `${rule.name}, copy`),
        });

    const submit = (event: SubmitEvent<HTMLFormElement>) => {
        event.preventDefault();
        run(() => explain(text));
    };

    useEffect(() => {
        if (initial) run(() => explain(initial));
    }, []);

    return (
        <>
            <PageHeader title={t('Правила', 'Rules')}>
                {t(
                    'Здесь можно проверить, как открывается сайт, запретить его или открывать по-своему. Обычно менять ничего не нужно.',
                    'Check how a site opens, block it or open it your own way. Usually you do not need to change anything.',
                )}
            </PageHeader>
            <form className="check" onSubmit={submit}>
                <input
                    autoFocus
                    value={text}
                    spellCheck={false}
                    aria-label={t('Адрес сайта', 'Site address')}
                    placeholder={t('Как открывается сайт, например chatgpt.com', 'How a site opens, for example chatgpt.com')}
                    onChange={event => setText(event.target.value)}
                />
                <button type="submit" className="primary" disabled={busy || !text.trim()}>
                    {t('Проверить', 'Check')}
                </button>
            </form>
            {error && <Notice kind="bad">{error}</Notice>}
            {verdict && (
                <SiteCard
                    key={`${verdict.name}:${verdict.ruleName}:${verdict.rule.action}`}
                    verdict={verdict}
                    state={state}
                    settings={settings}
                    onEdit={setEdited}
                    onRule={action => run(() => setQuick(verdict.name, action))}
                />
            )}
            <section className="card list">
                <header>
                    <h2>{t('Ваши правила', 'Your rules')}</h2>
                    <button type="button" className="secondary" onClick={() => setEdited(newRule('direct'))}>
                        <Plus size={16} strokeWidth={1.5} />
                        {t('Добавить правило', 'Add a rule')}
                    </button>
                </header>
                {rules.length > 1 && (
                    <p>
                        {t(
                            'Если сайту подходят несколько правил, сработает то, что выше.',
                            'If several rules match a site, the higher one applies.',
                        )}
                    </p>
                )}
                <ul>
                    {rules.map((rule, index) => (
                        <li key={rule.id} className={rule.off ? 'off' : undefined}>
                            <input
                                type="checkbox"
                                aria-label={t(`Правило ${rule.name} включено`, `Rule ${rule.name} is on`)}
                                checked={!rule.off}
                                disabled={busy}
                                onChange={() => run(() => save({ rules: rules.with(index, { ...rule, off: !rule.off }) }))}
                            />
                            <button type="button" className="row" onClick={() => setEdited(rule)}>
                                <span>
                                    <strong>{rule.name}</strong>
                                    {rule.name !== sitesOf(rule) && <small>{sitesOf(rule)}</small>}
                                </span>
                                <small>{actionOf(rule, settings)}</small>
                            </button>
                            <button
                                type="button"
                                className="icon-button"
                                aria-label={t('Выше', 'Move up')}
                                disabled={busy || index === 0}
                                onClick={() => run(() => save({ rules: move(rules, index, index - 1) }))}
                            >
                                <ChevronUp size={16} strokeWidth={1.5} />
                            </button>
                            <button
                                type="button"
                                className="icon-button"
                                aria-label={t('Ниже', 'Move down')}
                                disabled={busy || index === rules.length - 1}
                                onClick={() => run(() => save({ rules: move(rules, index, index + 1) }))}
                            >
                                <ChevronDown size={16} strokeWidth={1.5} />
                            </button>
                        </li>
                    ))}
                    <li>
                        <button type="button" className="row" onClick={() => setEdited(settings.default)}>
                            <strong>{t('Все остальные сайты', 'All other sites')}</strong>
                            <small>{actionOf(settings.default, settings)}</small>
                        </button>
                    </li>
                </ul>
            </section>
            <Toggle
                title={t('Не применять правило, если его сеть отключена', 'Skip a rule when its network is disconnected')}
                checked={settings.skipDown}
                disabled={busy}
                onChange={skipDown => run(() => save({ skipDown }))}
            >
                {t(
                    'Например, рабочий VPN выключен. Тогда сработает следующее правило. Если не отмечать, сайт не откроется, пока сеть не подключится',
                    'For example, your work VPN is off. Then the next rule applies. If you leave this unticked, the site does not open until the network is back',
                )}
            </Toggle>
            {edited && (
                <RuleEditor
                    key={edited.id}
                    initial={edited}
                    isNew={isNew}
                    linked={state.linked}
                    settings={settings}
                    onSave={saveRule}
                    onClone={clone}
                    onDelete={() => save({ rules: rules.filter(({ id }) => id !== edited.id) })}
                    onClose={() => setEdited(undefined)}
                />
            )}
        </>
    );
}
