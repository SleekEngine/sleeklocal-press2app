import React from 'react';
import {
  ArrowLeft,
  Minus,
  Moon,
  Plus,
  QrCode,
  Redo2,
  Rocket,
  Save,
  Search,
  Square,
  Sun,
  Undo2,
  X
} from 'lucide-react';
import { desktopAPI } from '../api/bridge';
import type { UpdateCheckResult } from '../types';

export type StudioStep = 'connect' | 'design' | 'publish';
export type HomeTab = 'workspace' | 'starters' | 'mcp' | 'storage';

interface TitlebarProps {
  mode: 'home' | 'studio';
  homeTab?: HomeTab;
  onChangeHomeTab?: (tab: HomeTab) => void;
  liveRamMB?: number;
  updateInfo?: UpdateCheckResult | null;
  onOpenUpdates?: () => void;
  onQuickNewApp?: () => void;
  projectName?: string;
  projectAccent?: string;
  step?: StudioStep;
  resolvedTheme: 'light' | 'dark';
  canUndo?: boolean;
  canRedo?: boolean;
  savingSnapshot?: boolean;
  onBackHome?: () => void;
  onChangeStep?: (step: StudioStep) => void;
  onUndo?: () => void;
  onRedo?: () => void;
  onSaveSnapshot?: () => void;
  onOpenQR?: () => void;
  onToggleTheme: () => void;
  onOpenCommandSearch: () => void;
}

export const Titlebar: React.FC<TitlebarProps> = ({
  mode,
  homeTab = 'workspace',
  onChangeHomeTab,
  liveRamMB = 0,
  updateInfo,
  onOpenUpdates,
  onQuickNewApp,
  projectName,
  projectAccent = '#0284C7',
  step = 'design',
  resolvedTheme,
  canUndo = false,
  canRedo = false,
  savingSnapshot = false,
  onBackHome,
  onChangeStep,
  onUndo,
  onRedo,
  onSaveSnapshot,
  onOpenQR,
  onToggleTheme,
  onOpenCommandSearch
}) => {
  if (mode === 'home') {
    const navItems: Array<{ id: HomeTab; label: string }> = [
      { id: 'workspace', label: 'Workspace' },
      { id: 'starters', label: 'Starter Kits' },
      { id: 'mcp', label: 'AI Assistants' },
      { id: 'storage', label: 'Storage' }
    ];

    return (
      <div className="floating-topbar-wrap">
        <header className="floating-topbar home-topbar">
          {/* Left: Single Brand Lockup */}
          <div className="hdr-left">
            <img
              src="./press2app-icon.svg"
              alt="SleekLocal Press2App"
              style={{ width: 26, height: 26, borderRadius: 7, flexShrink: 0 }}
            />
            <span style={{ fontWeight: 700, fontSize: 13.5, letterSpacing: '-0.02em' }}>SleekLocal</span>
            <span className="brand-pill">Press2App</span>
          </div>

          {/* Center: Floating Glass Pill Navigation */}
          <div className="hdr-center no-drag">
            <nav className="home-pill-nav">
              {navItems.map((item) => (
                <button
                  key={item.id}
                  className={`home-pill-btn ${homeTab === item.id ? 'active' : ''}`}
                  onClick={() => onChangeHomeTab?.(item.id)}
                >
                  {item.label}
                </button>
              ))}
            </nav>
          </div>

          {/* Right: Optional Calm Update Pill + Live RAM dot + Search + Theme + New App + Native Controls */}
          <div className="hdr-right no-drag">
            {updateInfo?.update_available && (
              <button
                className="update-pill"
                onClick={onOpenUpdates}
                title={`Update available: v${updateInfo.latest_version} (${updateInfo.channel} channel)`}
              >
                <span className="update-dot" />
                <span>Update · v{updateInfo.latest_version}</span>
              </button>
            )}
            <span
              className="ram-pill"
              title="Total live memory across Studio UI, WebView2, and local daemon (0 MB Node.js in Design Mode)"
            >
              <span className="status-dot" />
              <span>{liveRamMB > 0 ? `${liveRamMB} MB` : 'Ready'}</span>
            </span>

            <button
              className="btn btn-ghost btn-icon"
              onClick={onOpenCommandSearch}
              title="Quick search (Ctrl+K)"
              aria-label="Quick search"
            >
              <Search size={14} />
            </button>

            <button
              className="btn btn-ghost btn-icon"
              onClick={onToggleTheme}
              title={resolvedTheme === 'dark' ? 'Switch to Light mode' : 'Switch to Dark mode'}
              aria-label={resolvedTheme === 'dark' ? 'Switch to Light mode' : 'Switch to Dark mode'}
            >
              {resolvedTheme === 'dark' ? <Sun size={14} /> : <Moon size={14} />}
            </button>

            <button
              className={`btn btn-sm ${homeTab === 'workspace' || homeTab === 'storage' ? 'btn-soft' : 'btn-primary'}`}
              onClick={onQuickNewApp}
            >
              <Plus size={13} />
              <span>New App</span>
            </button>

            <div className="win-controls">
              <button className="win-btn" onClick={() => desktopAPI.windowMinimize()} title="Minimize" aria-label="Minimize window">
                <Minus size={13} />
              </button>
              <button className="win-btn" onClick={() => void desktopAPI.windowToggleMaximize()} title="Maximize" aria-label="Maximize window">
                <Square size={11} />
              </button>
              <button className="win-btn close" onClick={() => desktopAPI.windowClose()} title="Close (0 MB UI RAM)" aria-label="Close window">
                <X size={14} />
              </button>
            </div>
          </div>
        </header>
      </div>
    );
  }

  return (
    <div className="floating-topbar-wrap">
      <header className="floating-topbar">
        {/* Left: Back Home + App Identity */}
        <div className="hdr-left no-drag">
          <button className="btn btn-ghost btn-sm" onClick={onBackHome} style={{ padding: '0 8px' }}>
            <ArrowLeft size={13} />
            <span>Home</span>
          </button>
          <div className="hdr-divider" />
          <div
            style={{
              width: 23,
              height: 23,
              borderRadius: 7,
              background: `linear-gradient(145deg, ${projectAccent}, #0f172a)`,
              boxShadow: 'inset 0 1px 0 rgba(255,255,255,0.28)',
              color: '#fff',
              display: 'grid',
              placeItems: 'center',
              fontSize: 10,
              fontWeight: 700,
              flexShrink: 0
            }}
          >
            {(projectName || 'AP').slice(0, 2).toUpperCase()}
          </div>
          <span
            style={{
              fontWeight: 600,
              fontSize: 13,
              letterSpacing: '-0.01em',
              color: 'var(--text)',
              overflow: 'hidden',
              textOverflow: 'ellipsis',
              whiteSpace: 'nowrap'
            }}
          >
            {projectName}
          </span>
        </div>

        {/* Center: Recessed 3-Step Pill Stepper */}
        <div className="hdr-center no-drag">
          <div className="stepper">
            <button className={`step-btn ${step === 'connect' ? 'active' : ''}`} onClick={() => onChangeStep?.('connect')}>
              <span className="step-num">1</span>
              <span>Connect</span>
            </button>
            <button className={`step-btn ${step === 'design' ? 'active' : ''}`} onClick={() => onChangeStep?.('design')}>
              <span className="step-num">2</span>
              <span>Design</span>
            </button>
            <button className={`step-btn ${step === 'publish' ? 'active' : ''}`} onClick={() => onChangeStep?.('publish')}>
              <span className="step-num">3</span>
              <span>Publish</span>
            </button>
          </div>
        </div>

        {/* Right: Optional Update Pill · Undo/Redo · Snapshot · QR · Specular Publish · Theme · Window Controls */}
        <div className="hdr-right no-drag">
          {updateInfo?.update_available && (
            <button
              className="update-pill"
              onClick={onOpenUpdates}
              title={`Update available: v${updateInfo.latest_version} (${updateInfo.channel} channel)`}
            >
              <span className="update-dot" />
              <span>Update · v{updateInfo.latest_version}</span>
            </button>
          )}
          <button className="btn btn-ghost btn-icon-sm" onClick={onUndo} disabled={!canUndo} title="Undo (Ctrl+Z)" aria-label="Undo">
            <Undo2 size={13} />
          </button>
          <button className="btn btn-ghost btn-icon-sm" onClick={onRedo} disabled={!canRedo} title="Redo (Ctrl+Y)" aria-label="Redo">
            <Redo2 size={13} />
          </button>
          <button
            className="btn btn-ghost btn-icon-sm"
            onClick={onSaveSnapshot}
            disabled={savingSnapshot}
            title="Save Snapshot"
            aria-label="Save Snapshot"
          >
            <Save size={13} />
          </button>
          <button className="btn btn-sm" onClick={onOpenQR} title="Preview on real phone via Expo Go QR">
            <QrCode size={12} />
            <span>QR</span>
          </button>
          {step !== 'publish' && (
            <button
              className={`btn btn-sm ${step === 'design' ? 'btn-primary' : 'btn-soft'}`}
              onClick={() => onChangeStep?.('publish')}
            >
              <Rocket size={12} />
              <span>Publish</span>
            </button>
          )}

          <div className="hdr-divider" />

          <button
            className="btn btn-ghost btn-icon-sm"
            onClick={onToggleTheme}
            title={resolvedTheme === 'dark' ? 'Switch to Light mode' : 'Switch to Dark mode'}
            aria-label={resolvedTheme === 'dark' ? 'Switch to Light mode' : 'Switch to Dark mode'}
          >
            {resolvedTheme === 'dark' ? <Sun size={13} /> : <Moon size={13} />}
          </button>

          <div className="win-controls">
            <button className="win-btn" onClick={() => desktopAPI.windowMinimize()} title="Minimize" aria-label="Minimize window">
              <Minus size={13} />
            </button>
            <button className="win-btn" onClick={() => void desktopAPI.windowToggleMaximize()} title="Maximize" aria-label="Maximize window">
              <Square size={11} />
            </button>
            <button className="win-btn close" onClick={() => desktopAPI.windowClose()} title="Close (0 MB UI RAM)" aria-label="Close window">
              <X size={14} />
            </button>
          </div>
        </div>
      </header>
    </div>
  );
};
