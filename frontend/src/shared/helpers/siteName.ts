const NAME = /^([a-z0-9_]([a-z0-9_-]{0,61}[a-z0-9])?\.)+[a-z]([a-z0-9-]{0,61}[a-z0-9])?$/;

export function siteName(text: string) {
    const name = text
        .trim()
        .toLowerCase()
        .replace(/^[a-z]+:\/\//, '')
        .replace(/[/?#:].*$/, '')
        .replace(/\.$/, '')
        .replace(/^(\*\.)?(www\.)?/, '');
    return NAME.test(name) ? name : '';
}

export function coveredBy(name: string, listed: Set<string>) {
    const labels = name.split('.');
    const index = labels.findIndex((_, i) => listed.has(labels.slice(i).join('.')));
    return index < 0 ? '' : labels.slice(index).join('.');
}
