import { useEffect, useState } from 'react';
import type { CursorSample, OverlayMode, RippleEvent } from '../types/nanoclick';
import {
  BRIDGE_EVENTS,
  SystemAPI,
  WindowAPI,
  subscribeEvent,
} from '../lib/bridge';

export function OverlayApp() {
  const [mode, setMode] = useState<OverlayMode>('ripple');
  const [ripples, setRipples] = useState<RippleEvent[]>([]);
  const [cursor, setCursor] = useState<CursorSample>({
    x: 0,
    y: 0,
    rgb: 0x3b82f6,
    hex: '#3B82F6',
  });

  useEffect(() => {
    const unsubMode = subscribeEvent<{ mode: OverlayMode }>(
      BRIDGE_EVENTS.OverlayMode,
      (payload) => {
        setMode(payload.mode);
      },
    );

    const unsubRipple = subscribeEvent<RippleEvent>(
      BRIDGE_EVENTS.OverlayRipple,
      (evt) => {
        setRipples((prev) => [...prev.slice(-15), evt]);
        setTimeout(() => {
          setRipples((prev) => prev.filter((r) => r.id !== evt.id));
        }, 420);
      },
    );

    return () => {
      unsubMode();
      unsubRipple();
    };
  }, []);

  const isPicker = mode === 'pick_coordinates' || mode === 'pick_pixel';

  useEffect(() => {
    if (!isPicker) return;
    const onMove = (e: MouseEvent) => {
      setCursor((prev) => ({ ...prev, x: e.clientX, y: e.clientY }));
      if (mode === 'pick_pixel') {
        void SystemAPI.getCursorInfo().then((sample) => {
          setCursor({ ...sample, x: e.clientX, y: e.clientY });
        });
      }
    };
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        setMode('ripple');
        void WindowAPI.hideOverlay();
      }
    };
    window.addEventListener('mousemove', onMove);
    window.addEventListener('keydown', onKeyDown);
    return () => {
      window.removeEventListener('mousemove', onMove);
      window.removeEventListener('keydown', onKeyDown);
    };
  }, [isPicker, mode]);

  if (mode === 'hidden') return null;

  return (
    <div
      className={`fixed inset-0 overflow-hidden ${
        isPicker ? 'cursor-crosshair bg-black/15' : 'pointer-events-none bg-transparent'
      }`}
      onClick={() => {
        if (!isPicker) return;
        setMode('ripple');
        void WindowAPI.hideOverlay();
      }}
    >
      {/* Crisp 1px expanding click ripple rings */}
      {mode === 'ripple' &&
        ripples.map((r) => (
          <div
            key={r.id}
            className="ripple-ring fixed rounded-full border border-[var(--accent)] pointer-events-none"
            style={{
              left: r.x,
              top: r.y,
              width: 28,
              height: 28,
            }}
          />
        ))}

      {/* Precision Crosshair Coordinate & Pixel Color Picker */}
      {isPicker && (
        <>
          <div
            className="fixed top-0 bottom-0 w-px bg-white/45 pointer-events-none"
            style={{ left: cursor.x }}
          />
          <div
            className="fixed left-0 right-0 h-px bg-white/45 pointer-events-none"
            style={{ top: cursor.y }}
          />
          <div
            className="fixed pointer-events-none rounded-md border border-white/15 bg-[#0c0d10]/92 px-2.5 py-1.5 text-[11.5px] font-mono-tabular text-[#f3f4f6] flex items-center gap-2"
            style={{
              left: Math.min(cursor.x + 14, window.innerWidth - 190),
              top: Math.min(cursor.y + 14, window.innerHeight - 60),
            }}
          >
            <span>
              {cursor.x}, {cursor.y}
            </span>
            {mode === 'pick_pixel' && (
              <>
                <span
                  className="inline-block h-3.5 w-3.5 rounded-xs border border-white/25"
                  style={{ backgroundColor: cursor.hex }}
                />
                <span>{cursor.hex}</span>
              </>
            )}
          </div>
          <div className="fixed bottom-6 left-1/2 -translate-x-1/2 rounded-md border border-white/15 bg-[#0c0d10]/92 px-3.5 py-1.5 text-[12px] text-[#f3f4f6]">
            {mode === 'pick_pixel'
              ? 'Click anywhere to sample pixel color · Press Escape to cancel'
              : 'Click anywhere to capture coordinates · Press Escape to cancel'}
          </div>
        </>
      )}
    </div>
  );
}
