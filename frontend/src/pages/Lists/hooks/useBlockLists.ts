import { newRule } from 'pages/Rules/helpers/rules';
import { useAction } from 'shared/hooks/useAction';
import { backend } from 'shared/services/backend';
import type { Settings } from 'shared/services/types';

export function useBlockLists(settings: Settings, onSave: (settings: Settings) => Promise<void>) {
    const { run, busy, error } = useAction();

    const ruleOf = (url: string) => settings.rules.find(rule => rule.url === url);

    const connect = (name: string, url: string) =>
        run(async () => {
            const rule = { ...newRule('block'), name, url, file: url };
            await backend.FetchList(rule.id, url);
            await onSave({ ...settings, rules: [...settings.rules, rule] });
        });

    const disconnect = (url: string) =>
        run(() => onSave({ ...settings, rules: settings.rules.filter(rule => rule.url !== url) }));

    return { ruleOf, connect, disconnect, busy, error };
}
