export type Mode = 'normal' | 'protect' | 'lock';

export type Action = 'direct' | 'block';

export type Health = 'unlinked' | 'connecting' | 'up' | 'down' | 'offline' | 'revoked';

export interface State {
    health: Health;
    on: boolean;
    resumeAt: number;
    mode: Mode;
    host: string;
    serverIp: string;
    rules: Record<string, Action>;
    routeCount: number;
    since: number;
    problem: string;
}

export interface Status {
    installed: boolean;
    running: boolean;
    version: string;
    state: State;
}

export type Via = 'server' | 'direct' | 'fallback' | 'closed' | 'blocked' | 'local' | 'failed';

export interface Entry {
    id: number;
    time: number;
    name: string;
    via: Via;
    match: string;
    ms: number;
    count: number;
}

export interface Verdict {
    name: string;
    listed: string;
    rule: Action | '';
    ruleName: string;
    known: boolean;
}

export interface Browser {
    name: string;
    page: string;
}

export interface Backend {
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
    Browsers(): Promise<Browser[]>;
    Copy(text: string): Promise<void>;
}
