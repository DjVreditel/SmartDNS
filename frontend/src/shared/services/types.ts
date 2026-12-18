import type { Language } from '../helpers/language.ts';

export type Theme = 'system' | 'light' | 'dark';

export interface Preferences {
    language: Language;
    theme: Theme;
    hideTray: boolean;
    advanced: boolean;
    asked: boolean;
}

export type Mode = 'normal' | 'protect' | 'lock';

export type Action = 'smart' | 'server' | 'direct' | 'block';

export type Protocol = 'plain' | 'doh' | 'doh3' | 'dot' | 'doq' | 'dnscrypt' | 'relay' | 'nextdns';

export interface Server {
    id: string;
    name: string;
    protocol: Protocol;
    address: string;
    url: string;
    host: string;
    hashes: string[];
    publicKey: string;
    provider: string;
    noPadding: boolean;
    dnssec: boolean;
    profile: string;
    device: string;
}

export interface Pool {
    id: string;
    name: string;
    servers: string[];
}

export interface Rule {
    id: string;
    name: string;
    off: boolean;
    hosts: string[];
    file: string;
    fileCount: number;
    url: string;
    updated: number;
    action: Action;
    server: string;
    interface: string;
    signed: boolean;
    validate: boolean;
}

export type LogLevel = 'off' | 'errors' | 'normal' | 'verbose' | 'debug';

export type ListUpdate = '6h' | '12h' | '24h' | '168h' | 'launch' | 'off';

export interface Program {
    name: string;
    path: string;
    preset: string;
}

export interface Preset {
    id: string;
    name: string;
    group: string;
    sites: string[];
    roots: string[];
}

export interface Settings {
    servers: Server[];
    pools: Pool[];
    rules: Rule[];
    default: Rule;
    apps: Program[];
    skipDown: boolean;
    fileLog: LogLevel;
    listUpdate: ListUpdate;
}

export interface Adapter {
    name: string;
    about: string;
    up: boolean;
}

export interface Listed {
    server: Server;
    about: string;
}

export interface Options {
    autostart: boolean;
    browsers: boolean;
    logDir: string;
    admin: boolean;
}

export interface PickedList {
    file: string;
    count: number;
}

export interface PickedBackup {
    path: string;
    host: string;
    servers: number;
    rules: number;
}

export type Health = 'unlinked' | 'connecting' | 'up' | 'down' | 'offline' | 'portal' | 'revoked';

export interface State {
    health: Health;
    on: boolean;
    resumeAt: number;
    mode: Mode;
    host: string;
    serverIp: string;
    linked: boolean;
    main: string;
    routeCount: number;
    passUntil: number;
    since: number;
    problem: string;
    revision: number;
    adminOnly: boolean;
    locked: boolean;
}

export interface Status {
    installed: boolean;
    running: boolean;
    version: string;
    state: State;
}

export type Via = 'server' | 'custom' | 'direct' | 'fallback' | 'closed' | 'blocked' | 'local' | 'failed';

export interface Entry {
    id: number;
    time: number;
    name: string;
    via: Via;
    match: string;
    type: string;
    server: string;
    relay: string;
    rule: string;
    interface: string;
    program: string;
    answers: string[];
    code: string;
    problem: string;
    ms: number;
    count: number;
}

export interface Verdict {
    name: string;
    listed: string;
    rule: Rule;
    ruleName: string;
    known: boolean;
}

export interface Sites {
    names: string[];
    checkedAt: number;
}

export interface SiteRule {
    domain: string;
    kind: 'via' | 'never' | 'broad';
}

export interface Editing {
    supported: boolean;
    canEdit: boolean;
    rules: SiteRule[];
    sources: string[] | null;
}

export interface CatalogList {
    id: number;
    name: string;
    description: string;
    tags: string[];
    url: string;
    home: string;
    huge: boolean;
}

export interface Opened {
    stage: '' | 'dns' | 'connect' | 'tls' | 'answer' | 'closed';
    status: number;
    ip: string;
    viaServer: boolean;
    ms: number;
}

export interface Backend {
    Preferences(): Promise<Preferences>;
    SetLanguage(language: Language): Promise<void>;
    SetTheme(theme: Theme): Promise<void>;
    SetAdvanced(on: boolean): Promise<void>;
    SetAsked(): Promise<void>;
    Status(): Promise<Status>;
    Journal(): Promise<Entry[]>;
    ClearJournal(): Promise<void>;
    SetMode(mode: Mode): Promise<void>;
    SetPower(on: boolean, pause: number): Promise<void>;
    SetRule(name: string, action: Action | ''): Promise<void>;
    Explain(name: string): Promise<Verdict>;
    Connect(link: string): Promise<void>;
    StartService(): Promise<void>;
    StopService(): Promise<void>;
    Browsers(): Promise<string[]>;
    Sites(): Promise<Sites>;
    Editing(): Promise<Editing>;
    ChangeSite(name: string, action: 'add' | 'remove' | 'reset'): Promise<Editing>;
    ChangeSource(url: string, add: boolean): Promise<Editing>;
    FetchList(rule: string, url: string): Promise<PickedList>;
    FilterLists(): Promise<CatalogList[]>;
    TryOpen(name: string): Promise<Opened>;
    OpenPortal(): Promise<void>;
    OpenGitHub(): Promise<void>;
    NewVersion(): Promise<string>;
    Update(): Promise<void>;
    Copy(text: string): Promise<void>;
    Settings(): Promise<Settings>;
    SaveSettings(next: Settings): Promise<void>;
    Adapters(): Promise<Adapter[]>;
    Programs(): Promise<Program[]>;
    Presets(): Promise<Preset[]>;
    ProgramIcon(path: string): Promise<string>;
    PickProgram(): Promise<Program>;
    PickList(rule: string): Promise<PickedList>;
    FromStamp(text: string): Promise<Server>;
    Stamp(server: Server): Promise<string>;
    Measure(server: Server, adapter: string, domain: string): Promise<number>;
    FetchServers(url: string): Promise<Listed[]>;
    ConnectAlone(servers: Server[]): Promise<void>;
    ComputerName(): Promise<string>;
    Options(): Promise<Options>;
    SetAdminOnly(on: boolean): Promise<void>;
    SetBrowsers(on: boolean): Promise<void>;
    SetAutostart(on: boolean): Promise<void>;
    SetTray(visible: boolean): Promise<void>;
    PickLogDir(): Promise<void>;
    OpenLogDir(): Promise<void>;
    ReopenAsAdmin(): Promise<void>;
    Export(): Promise<string>;
    PickBackup(): Promise<PickedBackup>;
    Import(path: string): Promise<void>;
}
