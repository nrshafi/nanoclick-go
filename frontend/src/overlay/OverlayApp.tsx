import { useCallback, useEffect, useRef, useState } from 'react';
import type {
  CursorSample,
  OverlayMode,
  RippleEvent,
  VirtualScreenBounds,
} from '../types/nanoclick';
import {
  BRIDGE_EVENTS,
  SystemAPI,
  subscribeEvent,
} from '../lib/bridge';

export function OverlayApp() {
  const [mode, setMode] = useState<OverlayMode>('ripple');
  const [ripples, setRipples] = useState<RippleEvent[]>([]);
  const [virtualBounds, setVirtualBounds] = useState<VirtualScreenBounds>({
    x: 0,
    y: 0,
    width: 0,
    height: 0,
  });
  // Client viewport coordinates for rendering crosshair lines
  const [clientPos, setClientPos] = useState<{ x: number; y: number }>({ x: 0, y: 0 });
  // Physical screen sample from backend GetCursorInfo() (accurate on mixed-DPI multi-monitor)
  const [sample, setSample] = useState<CursorSample>({
    x: 0,
    y: 0,
    rgb: 0x3b82f6,
    hex: '#3B82F6',
  });
  const samplingRef = useRef(false);

  const isPicker = mode === 'pick_coordinates' || mode === 'pick_pixel';

  useEffect(() => {
    void SystemAPI.getVirtualScreenBounds()
      .then(setVirtualBounds)
      .catch(() => undefined);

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
        window.setTimeout(() => {
          setRipples((prev) => prev.filter((r) => r.id !== evt.id));
        }, 420);
      },
    );

    return () => {
      unsubMode();
      unsubRipple();
    };
  }, []);

  const refreshPhysicalSample = useCallback(() => {
    if (samplingRef.current) return;
    samplingRef.current = true;
    void SystemAPI.getCursorInfo()
      .then((info) => {
        setSample(info);
      })
      .catch(() => undefined)
      .finally(() => {
        samplingRef.current = false;
      });
  }, []);

  const handleCancelPick = useCallback(() => {
    setMode('hidden');
    void SystemAPI.cancelOverlayPick().catch(() => undefined);
  }, []);

  const handleCommitPick = useCallback(() => {
    setMode('hidden');
    void SystemAPI.submitOverlayPickAtCursor().catch(() => {
      void SystemAPI.submitOverlayPick(sample.x, sample.y).catch(() => undefined);
    });
  }, [sample.x, sample.y]);

  useEffect(() => {
    if (!isPicker) return;
    refreshPhysicalSample();

    const onMove = (e: MouseEvent) => {
      setClientPos({ x: e.clientX, y: e.clientY });
      refreshPhysicalSample();
    };
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        handleCancelPick();
      }
    };
    window.addEventListener('mousemove', onMove);
    window.addEventListener('keydown', onKeyDown, true);
    return () => {
      window.removeEventListener('mousemove', onMove);
      window.removeEventListener('keydown', onKeyDown, true);
    };
  }, [isPicker, refreshPhysicalSample, handleCancelPick]);

  if (mode === 'hidden') return null;

  const readoutLeft = Math.min(clientPos.x + 16, Math.max(12, window.innerWidth - 210));
  const readoutTop = Math.min(clientPos.y + 16, Math.max(12, window.innerHeight - 64));

  return (
    <div
      className={`fixed inset-0 overflow-hidden ${
        isPicker ? 'cursor-crosshair bg-black/20' : 'pointer-events-none bg-transparent'
      }`}
      onClick={(e) => {
        if (!isPicker) return;
        e.preventDefault();
        handleCommitPick();
      }}
      onContextMenu={(e) => {
        if (!isPicker) return;
        e.preventDefault();
        handleCancelPick();
      }}
    >
      {/* Crisp 1px expanding click ripple rings */}
      {mode === 'ripple' &&
        ripples.map((r) => {
          const dpr = window.devicePixelRatio || 1;
          const left = (r.x - virtualBounds.x) / dpr;
          const top = (r.y - virtualBounds.y) / dpr;
          return (
            <div
              key={r.id}
              className="ripple-ring fixed rounded-full border border-[var(--accent)] pointer-events-none"
              style={{
                left,
                top,
                width: 28,
                height: 28,
              }}
            />
          );
        })}

      {/* Precision Multi-Monitor Crosshair Coordinate & Pixel Color Picker */}
      {isPicker && (
        <>
          <div className="nc-overlay-crosshair-v" style={{ left: clientPos.x }} />
          <div className="nc-overlay-crosshair-h" style={{ top: clientPos.y }} />

          <div
            className="nc-overlay-readout font-mono-tabular"
            style={{ left: readoutLeft, top: readoutTop }}
          >
            <span>
              {sample.x}, {sample.y}
            </span>
            {mode === 'pick_pixel' && (
              <>
                <span
                  className="inline-block h-3.5 w-3.5 rounded-xs border border-white/30 shrink-0"
                  style={{ backgroundColor: sample.hex }}
                />
                <span>{sample.hex}</span>
              </>
            )}
          </div>

          <div className="nc-overlay-hint">
            {mode === 'pick_pixel'
              ? 'Left-click anywhere to sample pixel color · Press Esc or right-click to cancel'
              : 'Left-click anywhere to capture coordinates · Press Esc or right-click to cancel'}
          </div>
        </>
      )}
    </div>
  );
}
