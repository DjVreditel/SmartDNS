import { t } from 'shared/helpers/language';
import { nameOf } from 'shared/helpers/servers';
import { sitesCount } from 'shared/helpers/text';
import type { Action, Rule, Settings, Verdict } from 'shared/services/types';
import { ACTIONS } from '../constants/actions';

export const newRule = (action: Action): Rule => ({
    id: crypto.randomUUID(),
    name: '',
    off: false,
    hosts: [],
    file: '',
    fileCount: 0,
    url: '',
    updated: 0,
    action,
    server: '',
    interface: '',
    signed: false,
    validate: false,
});

export const splitHosts = (text: string) => text.split(/[\s;,]+/).filter(Boolean);

export const move = (rules: Rule[], from: number, to: number) => rules.toSpliced(from, 1).toSpliced(to, 0, rules[from]);

export const sitesOf = ({ hosts, file, fileCount }: Rule) =>
    [hosts.slice(0, 3).join(', '), hosts.length > 3 && `+${hosts.length - 3}`, file && `${file}: ${sitesCount(fileCount)}`]
        .filter(Boolean)
        .join(', ') || t('Сайты не указаны', 'No sites');

export const actionOf = (rule: Rule, settings: Settings) => {
    const text = rule.action === 'server' ? nameOf(settings, rule.server) : t(...ACTIONS[rule.action].title);
    return rule.interface ? `${text}, ${rule.interface}` : text;
};

export const quickAction = ({ name, rule }: Verdict): Action | '' | 'own' => {
    if (rule.file || rule.hosts.length !== 1 || rule.hosts[0] !== name) return '';
    const simple = !rule.interface && !rule.signed && !rule.validate;
    return simple && (rule.action === 'direct' || rule.action === 'block') ? rule.action : 'own';
};
