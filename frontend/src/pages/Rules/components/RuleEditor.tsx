import { useEffect, useState } from 'react';
import Dialog from 'shared/components/Dialog';
import Field from 'shared/components/Field';
import Select from 'shared/components/Select';
import { t } from 'shared/helpers/language';
import { serverOptions } from 'shared/helpers/servers';
import { sitesCount } from 'shared/helpers/text';
import { useAction } from 'shared/hooks/useAction';
import { backend } from 'shared/services/backend';
import type { Action, Adapter, Rule, Settings } from 'shared/services/types';
import { ACTIONS, DNSSEC } from '../constants/actions';
import { splitHosts } from '../helpers/rules';

interface RuleEditorProps {
    initial: Rule;
    isNew: boolean;
    linked: boolean;
    settings: Settings;
    onSave: (rule: Rule) => Promise<void>;
    onClone: (rule: Rule) => void;
    onDelete: () => Promise<void>;
    onClose: () => void;
}

export default function RuleEditor({ initial, isNew, linked, settings, onSave, onClone, onDelete, onClose }: RuleEditorProps) {
    const [rule, setRule] = useState(initial);
    const [hosts, setHosts] = useState(initial.hosts.join('\n'));
    const [adapters, setAdapters] = useState<Adapter[]>([]);

    const { run, busy, error } = useAction();

    const isDefault = rule.id === 'default';
    const asks = rule.action === 'server' || rule.action === 'direct';
    const servers = serverOptions(settings);
    const server = rule.server || servers[0]?.id || '';
    const actions: Action[] =
        linked || initial.action === 'smart' ? ['smart', 'server', 'direct', 'block'] : ['server', 'direct', 'block'];
    const chosen = settings.servers.find(({ id }) => id === server);
    const known = adapters.some(({ name }) => name === rule.interface);
    const signed = rule.signed ? 'signed' : 'off';
    const dnssec = rule.validate ? 'validate' : signed;
    const unmarked = rule.action === 'server' && chosen && !chosen.dnssec;

    const set = (next: Partial<Rule>) => setRule({ ...rule, ...next });

    const finish = async (action: () => Promise<void>) => {
        if (await run(action)) onClose();
    };

    const save = () => {
        const list = splitHosts(hosts);
        finish(() =>
            onSave({
                ...rule,
                hosts: isDefault ? [] : list,
                name: isDefault ? '' : rule.name.trim() || list[0] || rule.file || t('Без названия', 'Untitled'),
                server: rule.action === 'server' ? server : '',
                interface: asks ? rule.interface : '',
                signed: asks && rule.signed,
                validate: asks && rule.validate,
            }),
        );
    };

    const pick = async () => {
        const { file, count } = await backend.PickList(rule.id);
        if (file) set({ file, fileCount: count, url: '' });
    };

    const title = () => {
        if (isDefault) return t('Все остальные сайты', 'All other sites');
        return isNew ? t('Новое правило', 'New rule') : t('Правило', 'Rule');
    };

    const dnssecHint = () => {
        if (dnssec === 'off') return undefined;
        return unmarked
            ? t('У этого сервера не отмечена поддержка DNSSEC', 'This server is not marked as supporting DNSSEC')
            : t('Подпись есть у немногих сайтов, включайте только для них', 'Few sites are signed, turn this on only for them');
    };

    useEffect(() => {
        backend.Adapters().then(setAdapters, () => undefined);
    }, []);

    return (
        <Dialog
            title={title()}
            error={error}
            onSubmit={save}
            onClose={onClose}
            actions={
                <>
                    {!isNew && !isDefault && (
                        <>
                            <button type="button" className="secondary danger" disabled={busy} onClick={() => finish(onDelete)}>
                                {t('Удалить', 'Delete')}
                            </button>
                            <button type="button" className="secondary" disabled={busy} onClick={() => onClone(rule)}>
                                {t('Сделать копию', 'Make a copy')}
                            </button>
                        </>
                    )}
                    <button type="submit" className="primary" disabled={busy}>
                        {t('Сохранить', 'Save')}
                    </button>
                </>
            }
        >
            {!isDefault && (
                <>
                    <Field label={t('Название', 'Name')}>
                        <input
                            value={rule.name}
                            spellCheck={false}
                            placeholder={t('Например, работа', 'For example, work')}
                            onChange={event => set({ name: event.target.value })}
                        />
                    </Field>
                    <Field
                        label={t('Сайты, по одному на строке', 'Sites, one per line')}
                        hint={t(
                            'Правило действует и на вложенные адреса вроде mail.example.com. Чтобы только на сам сайт, напишите =example.com. Можно использовать * и ?',
                            'A rule also covers nested addresses such as mail.example.com. For the site alone, type =example.com. You can use * and ?',
                        )}
                    >
                        <textarea
                            rows={4}
                            value={hosts}
                            spellCheck={false}
                            placeholder={'example.com\n*.corp.example.net'}
                            onChange={event => setHosts(event.target.value)}
                        />
                    </Field>
                    <div className="measure">
                        <button type="button" className="secondary" onClick={() => run(pick)}>
                            {t('Взять сайты из файла', 'Load sites from a file')}
                        </button>
                        {rule.file && (
                            <>
                                <span>{`${rule.file}, ${sitesCount(rule.fileCount)}`}</span>
                                <button type="button" className="link" onClick={() => set({ file: '', fileCount: 0, url: '' })}>
                                    {t('Убрать файл', 'Remove the file')}
                                </button>
                            </>
                        )}
                    </div>
                </>
            )}
            <fieldset className="choices">
                <legend>{t('Как открывать эти сайты', 'How to open these sites')}</legend>
                {actions.map(id => (
                    <label key={id} className="choice">
                        <input type="radio" name="action" checked={id === rule.action} onChange={() => set({ action: id })} />
                        <span>
                            <strong>{t(...ACTIONS[id].title)}</strong>
                            <small>{t(...ACTIONS[id].text)}</small>
                        </span>
                    </label>
                ))}
            </fieldset>
            {rule.action === 'server' && (
                <Field
                    label={t('Какой DNS', 'Which DNS')}
                    hint={
                        servers.length
                            ? undefined
                            : t('Сначала добавьте сервер на странице «Другие DNS»', 'First add a server on the Other DNS page')
                    }
                >
                    <Select value={server} options={servers} disabled={!servers.length} onChange={id => set({ server: id })} />
                </Field>
            )}
            {asks && (
                <>
                    <Field
                        label={t('Через какую сеть', 'Through which network')}
                        hint={t(
                            'Меняйте, только если адрес сайта знает лишь DNS внутри этой сети, например рабочего VPN',
                            'Change this only if just the DNS inside that network, such as your work VPN, knows the site',
                        )}
                    >
                        <Select
                            value={rule.interface}
                            options={[
                                { id: '', title: t('Любую', 'Any') },
                                ...(rule.interface && !known ? [{ id: rule.interface, title: rule.interface }] : []),
                                ...adapters.map(({ name, about, up }) => ({
                                    id: name,
                                    title: `${name} (${up ? about : t('не подключено', 'not connected')})`,
                                })),
                            ]}
                            onChange={name => set({ interface: name })}
                        />
                    </Field>
                    <Field label={t('Проверка подписи DNSSEC', 'DNSSEC signature check')} hint={dnssecHint()}>
                        <Select
                            value={dnssec}
                            options={DNSSEC.map(({ id, title: name }) => ({ id, title: t(name[0], name[1]) }))}
                            onChange={id => set({ signed: id !== 'off', validate: id === 'validate' })}
                        />
                    </Field>
                </>
            )}
        </Dialog>
    );
}
