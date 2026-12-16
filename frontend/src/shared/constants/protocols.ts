import type { Protocol } from 'shared/services/types';
import type { Text } from '../helpers/language';

export const PROTOCOLS: Record<Protocol, { title: Text; short: string }> = {
    doh: { title: ['DoH, DNS через HTTPS', 'DoH, DNS over HTTPS'], short: 'DoH' },
    doh3: { title: ['DoH3, DNS через HTTP/3', 'DoH3, DNS over HTTP/3'], short: 'DoH3' },
    dot: { title: ['DoT, DNS через TLS', 'DoT, DNS over TLS'], short: 'DoT' },
    doq: { title: ['DoQ, DNS через QUIC', 'DoQ, DNS over QUIC'], short: 'DoQ' },
    dnscrypt: { title: ['DNSCrypt', 'DNSCrypt'], short: 'DNSCrypt' },
    nextdns: { title: ['NextDNS', 'NextDNS'], short: 'NextDNS' },
    plain: { title: ['Обычный DNS, без шифрования', 'Plain DNS, not encrypted'], short: 'DNS' },
    relay: { title: ['Ретранслятор DNSCrypt', 'DNSCrypt relay'], short: 'Relay' },
};

export const PROTOCOL_ORDER: Protocol[] = ['doh', 'doh3', 'dot', 'doq', 'dnscrypt', 'nextdns', 'plain', 'relay'];
