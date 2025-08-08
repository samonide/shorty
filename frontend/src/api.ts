export interface Link {
    code: string;
    shortUrl: string;
    target: string;
    clicks: number;
    createdAt: string;
    expiresAt?: string;
}

const base = '/api';

export async function fetchLinks(search?: string): Promise<Link[]> {
    const q = search ? `?q=${encodeURIComponent(search)}` : '';
    const r = await fetch(`${base}/links${q}`);
    if (!r.ok) throw new Error('failed');
    return r.json();
}

interface CreatePayload {
    url: string;
    custom?: string;
    expiresInSeconds?: number;
}

export async function createLink(p: CreatePayload): Promise<Link> {
    const r = await fetch(`${base}/shorten`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(p) });
    if (!r.ok) {
        let msg = 'failed';
        try { const data = await r.json(); if (data.error) msg = data.error; } catch { }
        throw new Error(msg);
    }
    return r.json();
}
