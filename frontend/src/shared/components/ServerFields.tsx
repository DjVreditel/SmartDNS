import { useState } from 'react';
import { PROTOCOL_ORDER, PROTOCOLS } from 'shared/constants/protocols';
import { t } from 'shared/helpers/language';
import { named } from 'shared/helpers/servers';
import { backend } from 'shared/services/backend';
import type { Server } from 'shared/services/types';
import Field from './Field';
import Select from './Select';
import Toggle from './Toggle';

interface ServerFieldsProps {
    value: Server;
    relays?: boolean;
    onChange: (next: Server) => void;
}

const TEXT = { spellCheck: false, autoComplete: 'off' } as const;

export default function ServerFields({ value, relays = false, onChange }: ServerFieldsProps) {
    const [stampError, setStampError] = useState('');
    const [rtt, setRtt] = useState('');
    const [hashes, setHashes] = useState(value.hashes.join('\n'));

    const { protocol } = value;
    const encrypted = protocol !== 'plain' && protocol !== 'dnscrypt' && protocol !== 'relay';
    const byLink = protocol === 'doh' || protocol === 'doh3';
    const byHost = protocol === 'dot' || protocol === 'doq';

    const set = (next: Partial<Server>) => {
        setRtt('');
        onChange({ ...value, ...next });
    };

    const readStamp = async (text: string) => {
        setStampError('');
        if (!text.trim()) return;
        try {
            const found = await backend.FromStamp(text);
            setHashes((found.hashes ?? []).join('\n'));
            set({ ...found, id: value.id, name: value.name, hashes: found.hashes ?? [] });
        } catch (reason) {
            setStampError(String(reason));
        }
    };

    const check = async () => {
        setRtt(t('Проверяю', 'Checking'));
        try {
            const ms = await backend.Measure(named(value), '', '');
            setRtt(t(`Отвечает, ${ms} мс`, `Answers, ${ms} ms`));
        } catch (reason) {
            setRtt(String(reason));
        }
    };

    return (
        <>
            <Field label={t('Название', 'Name')}>
                <input
                    {...TEXT}
                    value={value.name}
                    placeholder="Cloudflare"
                    onChange={event => set({ name: event.target.value })}
                />
            </Field>
            <Field label={t('Тип DNS', 'DNS type')}>
                <Select
                    value={protocol}
                    options={PROTOCOL_ORDER.filter(id => relays || id !== 'relay').map(id => ({
                        id,
                        title: t(...PROTOCOLS[id].title),
                    }))}
                    onChange={next => set({ protocol: next })}
                />
            </Field>
            {byLink && (
                <Field label={t('Ссылка', 'URL')}>
                    <input
                        {...TEXT}
                        value={value.url}
                        placeholder="https://cloudflare-dns.com/dns-query"
                        onChange={event => set({ url: event.target.value.trim() })}
                    />
                </Field>
            )}
            {byHost && (
                <Field label={t('Имя сервера', 'Server name')}>
                    <input
                        {...TEXT}
                        value={value.host}
                        placeholder="dns.google"
                        onChange={event => set({ host: event.target.value.trim() })}
                    />
                </Field>
            )}
            {protocol === 'nextdns' && (
                <div className="pair">
                    <Field
                        label={t('ID конфигурации', 'Configuration ID')}
                        hint={t('Указан на my.nextdns.io', 'Shown on my.nextdns.io')}
                    >
                        <input
                            {...TEXT}
                            value={value.profile}
                            placeholder="abc123"
                            onChange={event => set({ profile: event.target.value.trim() })}
                        />
                    </Field>
                    <Field
                        label={t('Имя устройства', 'Device name')}
                        hint={t('Видно в журнале NextDNS', 'Shown in the NextDNS log')}
                    >
                        <input
                            {...TEXT}
                            value={value.device}
                            placeholder={t('Необязательно', 'Optional')}
                            onChange={event => set({ device: event.target.value })}
                        />
                    </Field>
                    <button type="button" className="link" onClick={async () => set({ device: await backend.ComputerName() })}>
                        {t('Взять имя компьютера', 'Use the computer name')}
                    </button>
                </div>
            )}
            <Field
                label={t('IP-адрес и порт', 'IP address and port')}
                hint={
                    encrypted
                        ? t(
                              'Можно не заполнять: Windows найдёт адрес сама',
                              'You can leave this empty: Windows finds the address itself',
                          )
                        : undefined
                }
            >
                <input
                    {...TEXT}
                    value={value.address}
                    placeholder={protocol === 'plain' ? '9.9.9.9' : '1.1.1.1:443'}
                    onChange={event => set({ address: event.target.value.trim() })}
                />
            </Field>
            {protocol === 'dnscrypt' && (
                <>
                    <Field label={t('Публичный ключ', 'Public key')}>
                        <input
                            {...TEXT}
                            value={value.publicKey}
                            placeholder="B735:1140:206F:225D:…"
                            onChange={event => set({ publicKey: event.target.value.trim() })}
                        />
                    </Field>
                    <Field label={t('Имя провайдера', 'Provider name')}>
                        <input
                            {...TEXT}
                            value={value.provider}
                            placeholder="2.dnscrypt-cert.example.com"
                            onChange={event => set({ provider: event.target.value.trim() })}
                        />
                    </Field>
                    <Toggle
                        title={t('Не дополнять запросы', 'Disable query padding')}
                        checked={value.noPadding}
                        onChange={noPadding => set({ noPadding })}
                    >
                        {t('Для серверов, которые не понимают дополнение', 'For servers that do not support padding')}
                    </Toggle>
                </>
            )}
            {encrypted && (
                <details>
                    <summary>{t('Отпечатки сертификата', 'Certificate hashes')}</summary>
                    <Field
                        label={t('SHA-256, по одному на строке', 'SHA-256, one per line')}
                        hint={t(
                            'Если заданы, подойдёт только сервер с таким сертификатом',
                            'When set, only a server with such a certificate is accepted',
                        )}
                    >
                        <textarea
                            {...TEXT}
                            rows={2}
                            value={hashes}
                            onChange={event => {
                                setHashes(event.target.value);
                                set({ hashes: event.target.value.split(/[\s;,]+/).filter(Boolean) });
                            }}
                        />
                    </Field>
                </details>
            )}
            {protocol !== 'relay' && (
                <Toggle
                    title={t('Сервер поддерживает DNSSEC', 'The server supports DNSSEC')}
                    checked={value.dnssec}
                    onChange={dnssec => set({ dnssec })}
                />
            )}
            <details>
                <summary>{t('Заполнить по ссылке sdns://', 'Fill in from an sdns:// link')}</summary>
                <Field label={t('Ссылка sdns://', 'sdns:// link')} error={stampError}>
                    <input {...TEXT} placeholder="sdns://…" onChange={event => readStamp(event.target.value)} />
                </Field>
            </details>
            <div className="measure">
                <button type="button" className="secondary" onClick={check}>
                    {t('Проверить, отвечает ли сервер', 'Check if the server answers')}
                </button>
                <span role="status">{rtt}</span>
            </div>
        </>
    );
}
