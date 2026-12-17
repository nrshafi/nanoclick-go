import { useCallback, useEffect, useMemo, useState } from 'react';
import { AppWindow, RefreshCw, Search } from 'lucide-react';
import { SystemAPI } from '../lib/bridge';
import { parseBackendError } from '../lib/uiHelpers';
import { useToast } from '../components/ui';

interface RunningProcessPickerProps {
  onSelect: (processName: string) => void;
  buttonLabel?: string;
  exclude?: string[];
}

export function RunningProcessPicker({
  onSelect,
  buttonLabel = 'Pick Running App',
  exclude = [],
}: RunningProcessPickerProps) {
  const toast = useToast();
  const [open, setOpen] = useState(false);
  const [loading, setLoading] = useState(false);
  const [processes, setProcesses] = useState<string[]>([]);
  const [query, setQuery] = useState('');

  const loadProcesses = useCallback(async () => {
    setLoading(true);
    try {
      const list = await SystemAPI.getRunningProcesses();
      setProcesses(list);
    } catch (err) {
      const parsed = parseBackendError(err, 'Failed to list running processes');
      toast.danger(parsed.title, parsed.message);
    } finally {
      setLoading(false);
    }
  }, [toast]);

  useEffect(() => {
    if (!open) return;
    void loadProcesses();
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.stopPropagation();
        setOpen(false);
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [open, loadProcesses]);

  const excludeSet = useMemo(
    () => new Set(exclude.map((p) => p.toLowerCase())),
    [exclude],
  );

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    return processes.filter((proc) => {
      if (q && !proc.toLowerCase().includes(q)) return false;
      return true;
    });
  }, [processes, query]);

  return (
    <div className="relative inline-block">
      <button
        type="button"
        aria-expanded={open}
        onClick={() => setOpen((v) => !v)}
        className="inline-flex items-center gap-1.5 rounded-md border border-[var(--border-strong)] bg-[var(--bg-elevated)] px-2.5 py-1.5 text-[12px] font-medium text-[var(--text-primary)] hover:bg-[var(--bg-hover)] cursor-pointer"
      >
        <AppWindow className="h-3.5 w-3.5 text-[var(--text-muted)]" aria-hidden="true" />
        <span>{buttonLabel}</span>
      </button>

      {open && (
        <>
          <div className="fixed inset-0 z-20" onClick={() => setOpen(false)} />
          <div className="absolute right-0 mt-1.5 z-30 w-72 rounded-lg surface-elevated border border-[var(--border-strong)] p-2 space-y-2">
            <div className="flex items-center gap-1.5">
              <div className="nc-input-well flex-1 inline-flex items-center gap-1.5 rounded-md surface-inset px-2 py-1">
                <Search className="h-3.5 w-3.5 text-[var(--text-muted)] shrink-0" aria-hidden="true" />
                <input
                  type="text"
                  autoFocus
                  aria-label="Filter running processes"
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  placeholder="Filter .exe…"
                  className="w-full bg-transparent text-[11.5px] font-mono-tabular text-[var(--text-primary)]"
                />
              </div>
              <button
                type="button"
                onClick={() => void loadProcesses()}
                disabled={loading}
                title="Refresh running processes"
                aria-label="Refresh running processes"
                className="rounded-md border border-[var(--border-strong)] bg-[var(--bg-inset)] p-1.5 text-[var(--text-secondary)] hover:bg-[var(--bg-hover)] hover:text-[var(--text-primary)] disabled:opacity-50 cursor-pointer"
              >
                <RefreshCw
                  className={`h-3.5 w-3.5 ${loading ? 'animate-spin' : ''}`}
                  aria-hidden="true"
                />
              </button>
            </div>

            <div className="max-h-52 overflow-y-auto divide-y divide-[var(--border-subtle)] rounded-md surface-inset">
              {loading && processes.length === 0 ? (
                <div className="px-3 py-4 text-center text-[11.5px] text-[var(--text-muted)]">
                  Scanning running processes…
                </div>
              ) : filtered.length === 0 ? (
                <div className="px-3 py-4 text-center text-[11.5px] text-[var(--text-muted)]">
                  No matching processes found.
                </div>
              ) : (
                filtered.map((proc) => {
                  const alreadyAdded = excludeSet.has(proc.toLowerCase());
                  return (
                    <button
                      key={proc}
                      type="button"
                      disabled={alreadyAdded}
                      onClick={() => {
                        onSelect(proc);
                        setOpen(false);
                        setQuery('');
                      }}
                      className="flex w-full items-center justify-between gap-2 px-2.5 py-1.5 text-left text-[11.5px] font-mono-tabular text-[var(--text-primary)] hover:bg-[var(--bg-hover)] disabled:opacity-45 disabled:cursor-not-allowed cursor-pointer"
                    >
                      <span className="truncate">{proc}</span>
                      {alreadyAdded && (
                        <span className="text-[10px] font-sans text-[var(--text-muted)] shrink-0">
                          Added
                        </span>
                      )}
                    </button>
                  );
                })
              )}
            </div>
          </div>
        </>
      )}
    </div>
  );
}
