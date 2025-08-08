import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { createLink, fetchLinks, Link } from './api';
import Logo from './components/Logo';
import { useState, useEffect } from 'react';

export default function App() {
    const [url, setUrl] = useState('');
    const [custom, setCustom] = useState('');
    const [expires, setExpires] = useState<number | ''>('');
    const [theme, setTheme] = useState<'dark' | 'light'>(() => (localStorage.getItem('theme') as 'dark' | 'light') || 'dark');
    const [search, setSearch] = useState('');
    const [editing, setEditing] = useState<Link | null>(null);
    const [editTarget, setEditTarget] = useState('');
    const [editExpires, setEditExpires] = useState<number | ''>('');
    const [qrFor, setQrFor] = useState<Link | null>(null);
    const [toasts, setToasts] = useState<{ id: number; msg: string }[]>([]);
    const qc = useQueryClient();
    function pushToast(msg: string) {
        const id = Date.now();
        setToasts(t => [...t, { id, msg }]);
        setTimeout(() => setToasts(t => t.filter(x => x.id !== id)), 3000);
    }

    useEffect(() => {
        const root = document.documentElement;
        if (theme === 'dark') root.classList.add('dark'); else root.classList.remove('dark');
        localStorage.setItem('theme', theme);
    }, [theme]);

    // simple QR generation (very minimal) using third-party free API fallback if needed
    useEffect(() => {
        if (!qrFor) return; // quick dynamic import alternative avoided
        // Use external quick library approach? Simpler: draw via an API image onto canvas.
        const canvas = document.getElementById('qr-canvas') as HTMLCanvasElement | null;
        if (!canvas) return;
        const size = 180;
        canvas.width = canvas.height = size;
        const ctx = canvas.getContext('2d');
        if (!ctx) return;
        ctx.fillStyle = '#fff'; ctx.fillRect(0, 0, size, size);
        // Fallback: fetch a QR PNG from chart.googleapis.com (deprecated but still works) or quick api.
        const url = encodeURIComponent(qrFor.shortUrl);
        const img = new Image();
        img.crossOrigin = 'anonymous';
        img.onload = () => { ctx.drawImage(img, 0, 0, size, size); };
        img.src = `https://api.qrserver.com/v1/create-qr-code/?size=${size}x${size}&data=${url}`;
    }, [qrFor]);

    const linksQ = useQuery<Link[]>({ queryKey: ['links', search], queryFn: () => fetchLinks(search), refetchInterval: 5000 });
    const mutation = useMutation<Link, Error, { url: string; custom?: string; expiresInSeconds?: number }>({
        mutationFn: (vars) => createLink(vars),
        onSuccess: () => { setUrl(''); setCustom(''); setExpires(''); linksQ.refetch(); pushToast('Link created'); }
    });

    async function deleteLink(code: string) {
        const res = await fetch(`/api/links/${code}`, { method: 'DELETE' });
        if (res.status === 204) { pushToast('Deleted'); qc.invalidateQueries({ queryKey: ['links'] }); } else { pushToast('Delete failed'); }
    }

    async function saveEdit() {
        if (!editing) return;
        const body: any = {};
        if (editTarget && editTarget !== editing.target) body.target = editTarget;
        if (editExpires !== '') body.expiresInSeconds = editExpires;
        if (Object.keys(body).length === 0) { pushToast('No changes'); setEditing(null); return; }
        const res = await fetch(`/api/links/${editing.code}`, { method: 'PATCH', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
        if (res.ok) { pushToast('Updated'); setEditing(null); qc.invalidateQueries({ queryKey: ['links'] }); }
        else { pushToast('Update failed'); }
    }

    return (
        <div className="min-h-screen flex flex-col bg-white text-neutral-900 dark:bg-neutral-950 dark:text-neutral-100 transition-colors selection:bg-indigo-200/60 dark:selection:bg-indigo-500/30 font-inter">
            <header className="px-4 sm:px-6 py-4 sm:py-5 border-b border-neutral-200/80 dark:border-neutral-800 flex items-center gap-4 justify-between backdrop-blur bg-white/70 dark:bg-neutral-950/50 sticky top-0 z-30">
                <div className="flex items-center gap-3">
                    <Logo />
                    <span className="hidden sm:inline text-sm text-neutral-500 dark:text-neutral-400">Fast, simple link shortening</span>
                </div>
                <div className="flex items-center gap-2">
                    <button onClick={() => setTheme(theme === 'dark' ? 'light' : 'dark')} aria-label="Toggle theme" className="px-3 py-1.5 text-xs sm:text-sm rounded font-medium border transition-colors bg-neutral-200/70 hover:bg-neutral-300 dark:bg-neutral-800 dark:hover:bg-neutral-700 border-neutral-300 dark:border-neutral-600 text-neutral-800 dark:text-neutral-100 shadow-sm">
                        {theme === 'dark' ? 'Light' : 'Dark'}
                    </button>
                </div>
            </header>
            <main className="flex-1 w-full max-w-3xl mx-auto p-4 sm:p-6 space-y-8">
                <div className="flex flex-col sm:flex-row gap-3 items-stretch sm:items-end justify-between">
                    <div className="flex-1">
                        <label className="block text-xs font-medium mb-1">Search</label>
                        <input value={search} onChange={e => setSearch(e.target.value)} placeholder="code or part of target" className="w-full px-3 py-2 rounded border bg-white dark:bg-neutral-800 border-neutral-300 dark:border-neutral-700 focus:outline-none focus:ring-2 focus:ring-indigo-500/40 text-sm" />
                    </div>
                </div>
                <section className="bg-white/80 dark:bg-neutral-900/60 backdrop-blur rounded-xl p-5 sm:p-6 shadow-sm border border-neutral-200 dark:border-neutral-800">
                    <h2 className="font-medium mb-4">Create Short Link</h2>
                    <form onSubmit={e => { e.preventDefault(); if (!url) return; mutation.mutate({ url, custom: custom || undefined, expiresInSeconds: expires === '' ? undefined : expires }); }} className="space-y-4">
                        <div>
                            <label className="block text-sm mb-1">Destination URL</label>
                            <input required value={url} onChange={e => setUrl(e.target.value)} placeholder="https://example.com/article" className="w-full px-3 py-2 rounded border bg-white dark:bg-neutral-800 border-neutral-300 dark:border-neutral-700 focus:outline-none focus:ring-2 focus:ring-indigo-500/60 dark:focus:ring-indigo-500/40 text-sm" />
                        </div>
                        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                            <div>
                                <label className="block text-sm mb-1">Custom Code (optional)</label>
                                <input value={custom} onChange={e => setCustom(e.target.value)} placeholder="myalias" className="w-full px-3 py-2 rounded border bg-white dark:bg-neutral-800 border-neutral-300 dark:border-neutral-700 focus:outline-none focus:ring-2 focus:ring-indigo-500/60 dark:focus:ring-indigo-500/40 text-sm" />
                            </div>
                            <div>
                                <label className="block text-sm mb-1">Expires In (seconds, optional)</label>
                                <input type="number" value={expires} onChange={e => setExpires(e.target.value === '' ? '' : Number(e.target.value))} placeholder="3600" className="w-full px-3 py-2 rounded border bg-white dark:bg-neutral-800 border-neutral-300 dark:border-neutral-700 focus:outline-none focus:ring-2 focus:ring-indigo-500/60 dark:focus:ring-indigo-500/40 text-sm" />
                            </div>
                        </div>
                        <button disabled={mutation.isPending || linksQ.isLoading} className="inline-flex items-center gap-1 px-4 py-2 rounded bg-indigo-600 hover:bg-indigo-500 disabled:opacity-50 font-medium text-white shadow-sm shadow-indigo-600/20 text-sm">
                            {mutation.isPending ? 'Creating…' : 'Shorten'}
                        </button>
                        {mutation.isError && <p className="text-red-400 text-sm">{(mutation.error as Error)?.message || 'Error creating link'}</p>}
                    </form>
                </section>
                <section className="mt-10">
                    <h2 className="font-medium mb-3">Recent Links</h2>
                    {linksQ.isLoading && <p className="text-sm text-neutral-400">Loading...</p>}
                    {linksQ.isError && <p className="text-red-400 text-sm">Failed to load links.</p>}
                    <ul className="space-y-2">
                        {linksQ.data?.map((l: Link) => (
                            <li key={l.code} className="group p-3 rounded border bg-white/70 dark:bg-neutral-900/50 border-neutral-200 dark:border-neutral-800 hover:border-neutral-300 dark:hover:border-neutral-600 transition flex flex-col gap-1">
                                <div className="flex flex-wrap gap-2 items-center justify-between w-full">
                                    <div className="flex items-center gap-3 min-w-0">
                                        <a href={l.shortUrl} target="_blank" rel="noopener noreferrer" className="text-indigo-600 dark:text-indigo-400 hover:underline font-mono truncate max-w-xs" title={l.shortUrl}>{l.shortUrl}</a>
                                        <button onClick={() => { navigator.clipboard.writeText(l.shortUrl); pushToast('Copied'); }} className="text-xs px-2 py-1 rounded border bg-neutral-100 hover:bg-neutral-200 dark:bg-neutral-800 dark:hover:bg-neutral-700 border-neutral-300 dark:border-neutral-600 text-neutral-700 dark:text-neutral-200">Copy</button>
                                        <button onClick={() => { setEditing(l); setEditTarget(l.target); setEditExpires(''); }} className="opacity-0 group-hover:opacity-100 transition text-xs px-2 py-1 rounded border bg-neutral-100 hover:bg-neutral-200 dark:bg-neutral-800 dark:hover:bg-neutral-700 border-neutral-300 dark:border-neutral-600">Edit</button>
                                        <button onClick={() => setQrFor(l)} className="opacity-0 group-hover:opacity-100 transition text-xs px-2 py-1 rounded border bg-neutral-100 hover:bg-neutral-200 dark:bg-neutral-800 dark:hover:bg-neutral-700 border-neutral-300 dark:border-neutral-600">QR</button>
                                        <button onClick={() => deleteLink(l.code)} className="opacity-0 group-hover:opacity-100 transition text-xs px-2 py-1 rounded border bg-red-100 hover:bg-red-200 dark:bg-red-900/40 dark:hover:bg-red-800/60 border-red-300 dark:border-red-700 text-red-700 dark:text-red-300">Del</button>
                                    </div>
                                    <span className="text-xs px-2 py-1 rounded border bg-neutral-100 dark:bg-neutral-800 border-neutral-300 dark:border-neutral-600 text-neutral-700 dark:text-neutral-300 font-medium">{l.clicks} clicks</span>
                                </div>
                                <p className="text-xs text-neutral-500 dark:text-neutral-400 truncate" title={l.target}>{l.target}</p>
                                {l.expiresAt && <p className="text-[10px] tracking-wide text-amber-600 dark:text-amber-400">Expires {new Date(l.expiresAt).toLocaleString()}</p>}
                            </li>
                        ))}
                    </ul>
                </section>
            </main>
            <footer className="p-6 text-center text-xs text-neutral-500 dark:text-neutral-500 border-t border-neutral-200 dark:border-neutral-800 bg-white/60 dark:bg-neutral-950/40 backdrop-blur relative">
                <div className="fixed inset-x-0 bottom-4 flex flex-col items-center gap-2 pointer-events-none">
                    {toasts.map(t => <div key={t.id} className="pointer-events-auto px-4 py-2 rounded bg-neutral-900 text-neutral-100 text-xs shadow dark:shadow-none dark:bg-neutral-800/90 border border-neutral-700">{t.msg}</div>)}
                </div>
                Built with Go + React
            </footer>

            {editing && (
                <div className="fixed inset-0 bg-black/50 backdrop-blur-sm flex items-center justify-center p-4 z-50">
                    <div className="w-full max-w-md bg-white dark:bg-neutral-900 rounded-lg border border-neutral-200 dark:border-neutral-700 p-6 space-y-4">
                        <h3 className="font-medium">Edit Link <span className="font-mono text-indigo-600 dark:text-indigo-400">{editing.code}</span></h3>
                        <div className="space-y-2">
                            <label className="block text-xs font-medium">Target URL</label>
                            <input value={editTarget} onChange={e => setEditTarget(e.target.value)} className="w-full px-3 py-2 rounded border bg-white dark:bg-neutral-800 border-neutral-300 dark:border-neutral-700 text-sm" />
                        </div>
                        <div className="space-y-2">
                            <label className="block text-xs font-medium">Extend Expiration (seconds from now)</label>
                            <input type="number" value={editExpires} onChange={e => setEditExpires(e.target.value === '' ? '' : Number(e.target.value))} className="w-full px-3 py-2 rounded border bg-white dark:bg-neutral-800 border-neutral-300 dark:border-neutral-700 text-sm" />
                        </div>
                        <div className="flex justify-end gap-2">
                            <button onClick={() => setEditing(null)} className="px-3 py-1.5 rounded border bg-neutral-100 hover:bg-neutral-200 dark:bg-neutral-800 dark:hover:bg-neutral-700 border-neutral-300 dark:border-neutral-600 text-sm">Cancel</button>
                            <button onClick={saveEdit} className="px-3 py-1.5 rounded bg-indigo-600 hover:bg-indigo-500 text-white text-sm">Save</button>
                        </div>
                    </div>
                </div>
            )}

            {qrFor && (
                <div className="fixed inset-0 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4 z-40" onClick={() => setQrFor(null)}>
                    <div onClick={e => e.stopPropagation()} className="bg-white dark:bg-neutral-900 rounded-lg p-6 border border-neutral-200 dark:border-neutral-700 flex flex-col items-center gap-4">
                        <h3 className="font-medium text-sm">QR Code for <span className='font-mono'>{qrFor.code}</span></h3>
                        <canvas id="qr-canvas" className="bg-white p-2 rounded"></canvas>
                        <button onClick={() => setQrFor(null)} className="px-3 py-1 rounded border bg-neutral-100 hover:bg-neutral-200 dark:bg-neutral-800 dark:hover:bg-neutral-700 border-neutral-300 dark:border-neutral-600 text-sm">Close</button>
                    </div>
                </div>
            )}
        </div>
    );
}
