import React, { useEffect, useMemo, useState } from 'react';
import { AlertTriangle, BookmarkPlus, CheckCircle2, Download, FolderOpen, Trash2, Upload, X } from 'lucide-react';
import type { CustomTemplateMeta, StarterKitMeta } from '../../types';
import { desktopAPI } from '../../api/bridge';
import { StarterMiniPreview } from '../StudioArt';

export type StarterCategoryFilter =
  | 'all'
  | 'Commerce'
  | 'Services & Booking'
  | 'Publishing & Media'
  | 'Community & Lifestyle'
  | 'My Kits';

export interface HomeKitsTabProps {
  starters: StarterKitMeta[];
  customTemplates: CustomTemplateMeta[];
  initialCategory?: StarterCategoryFilter;
  busy: boolean;
  onCreateStarter: (starterId: string, name?: string) => Promise<void>;
  onDeleteTemplate: (slug: string) => Promise<void>;
  onExportTemplate: (slug: string) => Promise<string | null>;
  onImportTemplate: () => Promise<void>;
}

const CustomKitMiniPreview: React.FC<{ kit: CustomTemplateMeta }> = ({ kit }) => {
  const accent = kit.accent_hex || '#2563EB';
  const gradEnd = kit.color_style === 'gradient' && kit.gradient_end_hex ? kit.gradient_end_hex : '#0f172a';
  const isDark = kit.theme_mode === 'dark' || kit.surface_mood === 'midnight';
  const isWarm = !isDark && kit.surface_mood === 'warm_paper';
  const screenBg = isDark ? '#0f1219' : isWarm ? '#faf8f5' : '#f8fafc';
  const cardBg = isDark ? '#181e2c' : isWarm ? '#fffdf9' : '#ffffff';
  const borderCol = isDark ? 'rgba(255,255,255,0.1)' : 'rgba(15,23,42,0.09)';
  const ink = isDark ? '#f8fafc' : '#0f172a';

  return (
    <div
      className="starter-stage"
      style={{
        background: `linear-gradient(145deg, ${accent} 0%, ${gradEnd} 100%)`
      }}
    >
      <div
        style={{
          width: 192,
          height: 160,
          borderRadius: '22px 22px 0 0',
          padding: '5px 5px 0',
          background: 'linear-gradient(145deg, #475060 0%, #161922 45%, #2b313e 100%)',
          boxShadow: '0 14px 30px rgba(0, 0, 0, 0.42), inset 0 1px 0 rgba(255, 255, 255, 0.28)',
          display: 'flex',
          flexDirection: 'column'
        }}
      >
        <div
          style={{
            flex: 1,
            borderRadius: '17px 17px 0 0',
            background: screenBg,
            padding: '7px 8px 6px',
            display: 'flex',
            flexDirection: 'column',
            gap: 5,
            color: ink,
            overflow: 'hidden'
          }}
        >
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 4 }}>
            <span
              style={{
                fontSize: 7.2,
                fontWeight: 800,
                overflow: 'hidden',
                textOverflow: 'ellipsis',
                whiteSpace: 'nowrap'
              }}
            >
              {kit.name}
            </span>
            <span
              style={{
                fontSize: 5.5,
                fontWeight: 700,
                padding: '1px 5px',
                borderRadius: 99,
                background: `${accent}26`,
                color: accent,
                flexShrink: 0
              }}
            >
              MY KIT
            </span>
          </div>
          <div
            style={{
              height: 38,
              borderRadius: 7,
              background: `linear-gradient(135deg, ${accent}, ${gradEnd})`,
              padding: '5px 7px',
              display: 'flex',
              flexDirection: 'column',
              justifyContent: 'flex-end',
              color: '#ffffff'
            }}
          >
            <span style={{ fontSize: 6.5, fontWeight: 700 }}>
              {kit.screens} {kit.screens === 1 ? 'page' : 'pages'} · {kit.blocks} sections
            </span>
          </div>
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 5, flex: 1 }}>
            <div
              style={{
                borderRadius: 6,
                background: cardBg,
                border: `1px solid ${borderCol}`,
                padding: 4,
                display: 'flex',
                flexDirection: 'column',
                justifyContent: 'flex-end',
                gap: 2
              }}
            >
              <div style={{ height: 4, width: '70%', borderRadius: 99, background: accent, opacity: 0.75 }} />
              <div style={{ height: 3, width: '50%', borderRadius: 99, background: borderCol }} />
            </div>
            <div
              style={{
                borderRadius: 6,
                background: cardBg,
                border: `1px solid ${borderCol}`,
                padding: 4,
                display: 'flex',
                flexDirection: 'column',
                justifyContent: 'flex-end',
                gap: 2
              }}
            >
              <div style={{ height: 4, width: '64%', borderRadius: 99, background: accent, opacity: 0.55 }} />
              <div style={{ height: 3, width: '48%', borderRadius: 99, background: borderCol }} />
            </div>
          </div>
        </div>
      </div>
      <span className="starter-use-cue">Use Kit →</span>
    </div>
  );
};

export const HomeKitsTab: React.FC<HomeKitsTabProps> = ({
  starters,
  customTemplates,
  initialCategory = 'all',
  busy,
  onCreateStarter,
  onDeleteTemplate,
  onExportTemplate,
  onImportTemplate
}) => {
  const [starterCategory, setStarterCategory] = useState<StarterCategoryFilter>(initialCategory);

  useEffect(() => {
    setStarterCategory(initialCategory);
  }, [initialCategory]);

  const filteredStarters = useMemo(() => {
    if (starterCategory === 'My Kits') return [];
    if (starterCategory === 'all') return starters;
    return starters.filter((k) => k.id !== 'blank-canvas' && k.group === starterCategory);
  }, [starters, starterCategory]);

  const runStarterCreate = onCreateStarter;
  const [deleteKitTarget, setDeleteKitTarget] = useState<CustomTemplateMeta | null>(null);
  const [deletingKit, setDeletingKit] = useState(false);
  const [lastExportedPath, setLastExportedPath] = useState<string | null>(null);

  useEffect(() => {
    if (!deleteKitTarget) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && !deletingKit) {
        e.preventDefault();
        setDeleteKitTarget(null);
      }
    };
    window.addEventListener('keydown', onKeyDown, true);
    return () => window.removeEventListener('keydown', onKeyDown, true);
  }, [deleteKitTarget, deletingKit]);

  return (
    <section style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
      <div style={{ display: 'flex', alignItems: 'flex-end', justifyContent: 'space-between', gap: 12, flexWrap: 'wrap' }}>
        <div>
          <h1 style={{ fontSize: 22, fontWeight: 600, letterSpacing: '-0.025em' }}>
            {starterCategory === 'My Kits'
              ? `My Saved Kits (${customTemplates.length})`
              : `Starter Kits (${starters.length || 20})`}
          </h1>
          <p style={{ color: 'var(--text-muted)', fontSize: 13 }}>
            {starterCategory === 'My Kits'
              ? 'Reusable templates saved from your designs — private site links are removed automatically so you can share them safely.'
              : 'Ready-made mobile app templates — customize everything visually and connect your WordPress site anytime.'}
          </p>
        </div>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
          <div className="filter-pills-row">
            {(
              ['all', 'Commerce', 'Services & Booking', 'Publishing & Media', 'Community & Lifestyle', 'My Kits'] as const
            ).map((cat) => {
              const count =
                cat === 'all'
                  ? starters.length
                  : cat === 'My Kits'
                    ? customTemplates.length
                    : starters.filter((k) => k.id !== 'blank-canvas' && k.group === cat).length;
              return (
                <button
                  key={cat}
                  type="button"
                  className={`filter-pill ${starterCategory === cat ? 'active' : ''}`}
                  onClick={() => setStarterCategory(cat)}
                >
                  {cat === 'all' ? `All (${count})` : `${cat} (${count})`}
                </button>
              );
            })}
          </div>
          <button
            type="button"
            className="btn btn-sm"
            disabled={busy}
            onClick={() => void onImportTemplate()}
            title="Import a saved starter kit file"
          >
            <Upload size={12} />
            <span>Import Starter Kit</span>
          </button>
        </div>
      </div>

      {starterCategory === 'My Kits' ? (
        customTemplates.length === 0 ? (
          <div
            className="glass-card"
            style={{
              padding: 36,
              textAlign: 'center',
              display: 'flex',
              flexDirection: 'column',
              alignItems: 'center',
              gap: 10
            }}
          >
            <div
              style={{
                width: 40,
                height: 40,
                borderRadius: 12,
                background: 'var(--accent-soft)',
                color: 'var(--accent)',
                display: 'grid',
                placeItems: 'center'
              }}
            >
              <BookmarkPlus size={18} />
            </div>
            <div style={{ fontWeight: 600, fontSize: 14.5 }}>No custom starter kits yet</div>
            <div style={{ fontSize: 12.5, color: 'var(--text-muted)', maxWidth: 420 }}>
              Open any app and click <strong>Save as Starter Kit</strong> (from Home or <strong>2. Design → Backups</strong>),
              or import a saved starter kit file.
            </div>
            <button
              type="button"
              className="btn btn-soft btn-sm"
              style={{ marginTop: 4 }}
              disabled={busy}
              onClick={() => void onImportTemplate()}
            >
              <Upload size={12} />
              <span>Import Starter Kit</span>
            </button>
          </div>
        ) : (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
            {lastExportedPath && (
              <div
                className="glass-card"
                style={{
                  padding: '10px 14px',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  gap: 10,
                  flexWrap: 'wrap',
                  borderColor: 'rgba(16, 185, 129, 0.35)'
                }}
              >
                <div style={{ display: 'flex', alignItems: 'center', gap: 8, minWidth: 0, fontSize: 12 }}>
                  <CheckCircle2 size={14} color="var(--ok)" style={{ flexShrink: 0 }} />
                  <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                    Saved starter kit file: <strong className="mono">{lastExportedPath.split(/[\\/]/).pop()}</strong>
                  </span>
                </div>
                <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                  <button
                    type="button"
                    className="btn btn-soft btn-sm"
                    onClick={() => {
                      const hasSep = /[\\/]/.test(lastExportedPath);
                      const folder = hasSep ? lastExportedPath.replace(/[\\/][^\\/]+$/, '') : lastExportedPath;
                      if (folder) {
                        void desktopAPI.openFolder(folder).catch(() => {});
                      }
                    }}
                  >
                    <FolderOpen size={12} />
                    <span>Open Folder</span>
                  </button>
                  <button
                    type="button"
                    className="btn btn-ghost btn-icon-sm"
                    aria-label="Dismiss export banner"
                    onClick={() => setLastExportedPath(null)}
                  >
                    <X size={12} />
                  </button>
                </div>
              </div>
            )}
          <div className="starter-grid">
            {customTemplates.map((kit) => (
              <div
                key={kit.slug}
                className="starter-card"
                role="button"
                tabIndex={0}
                aria-label={`Create app from custom starter kit ${kit.name}`}
                onClick={() => !busy && void runStarterCreate(`custom:${kit.slug}`, kit.name)}
                onKeyDown={(e) => {
                  if (e.target !== e.currentTarget || busy) return;
                  if (e.key === 'Enter' || e.key === ' ') {
                    e.preventDefault();
                    void runStarterCreate(`custom:${kit.slug}`, kit.name);
                  }
                }}
              >
                <CustomKitMiniPreview kit={kit} />
                <div className="starter-meta" style={{ gap: 5 }}>
                  <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 6 }}>
                    <span
                      style={{
                        fontWeight: 600,
                        fontSize: 13.5,
                        color: 'var(--text)',
                        overflow: 'hidden',
                        textOverflow: 'ellipsis',
                        whiteSpace: 'nowrap'
                      }}
                    >
                      {kit.name}
                    </span>
                    <span className="badge" style={{ fontSize: 10, padding: '1px 6px' }}>
                      {kit.category}
                    </span>
                  </div>
                  <p
                    style={{
                      fontSize: 12,
                      color: 'var(--text-muted)',
                      overflow: 'hidden',
                      textOverflow: 'ellipsis',
                      whiteSpace: 'nowrap'
                    }}
                  >
                    {kit.description}
                  </p>
                  <div
                    style={{
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'space-between',
                      gap: 6,
                      marginTop: 2
                    }}
                  >
                    <span style={{ fontSize: 10.5, color: 'var(--text-soft)' }}>
                      {kit.screens} {kit.screens === 1 ? 'page' : 'pages'} · {kit.blocks} sections
                    </span>
                    <div
                      style={{ display: 'inline-flex', alignItems: 'center', gap: 2 }}
                      onClick={(e) => e.stopPropagation()}
                    >
                      <button
                        type="button"
                        className="btn btn-ghost btn-icon-sm"
                        title="Export Starter Kit"
                        aria-label={`Export ${kit.name} starter kit`}
                        onClick={() => {
                          void onExportTemplate(kit.slug)
                            .then((savedPath) => {
                              if (savedPath) setLastExportedPath(savedPath);
                            })
                            .catch(() => {});
                        }}
                      >
                        <Download size={12} />
                      </button>
                      <button
                        type="button"
                        className="btn btn-ghost btn-icon-sm"
                        style={{ color: 'var(--danger)' }}
                        title="Delete custom starter kit"
                        aria-label={`Delete ${kit.name}`}
                        onClick={() => setDeleteKitTarget(kit)}
                      >
                        <Trash2 size={12} />
                      </button>
                    </div>
                  </div>
                </div>
              </div>
            ))}
          </div>
          </div>
        )
      ) : (
        <div className="starter-grid">
          {filteredStarters.map((kit) => {
            const isWooKit = kit.group === 'Commerce';
            return (
              <button
                key={kit.id}
                className="starter-card"
                disabled={busy}
                onClick={() => void runStarterCreate(kit.id)}
              >
                <StarterMiniPreview kitId={kit.id} />
                <div className="starter-meta" style={{ gap: 5 }}>
                  <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 6 }}>
                    <span style={{ fontWeight: 600, fontSize: 13.5, color: 'var(--text)' }}>{kit.name}</span>
                    <span className="badge" style={{ fontSize: 10, padding: '1px 6px' }}>
                      {kit.category}
                    </span>
                  </div>
                  <p style={{ fontSize: 12, color: 'var(--text-muted)' }}>{kit.tagline}</p>
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6, marginTop: 2 }}>
                    <span style={{ fontSize: 10.5, color: 'var(--text-soft)' }}>
                      {kit.screens} {kit.screens === 1 ? 'page' : 'pages'}
                    </span>
                    <span className="badge badge-accent" style={{ fontSize: 9.5, padding: '1px 6px' }}>
                      {kit.id === 'blank-canvas'
                        ? 'Visual Template'
                        : isWooKit
                          ? 'WooCommerce + WordPress'
                          : 'WordPress Pages & Forms'}
                    </span>
                  </div>
                </div>
              </button>
            );
          })}
        </div>
      )}

      {deleteKitTarget && (
        <div
          className="modal-backdrop"
          onClick={() => !deletingKit && setDeleteKitTarget(null)}
        >
          <div
            className="modal-card"
            role="dialog"
            aria-modal="true"
            aria-labelledby="delete-kit-modal-title"
            style={{ width: 420, padding: 20, display: 'flex', flexDirection: 'column', gap: 14 }}
            onClick={(e) => e.stopPropagation()}
          >
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                <AlertTriangle size={16} color="var(--danger)" />
                <strong id="delete-kit-modal-title" style={{ fontSize: 14.5 }}>Delete Custom Starter Kit?</strong>
              </div>
              <button
                type="button"
                className="btn btn-ghost btn-icon-sm"
                aria-label="Cancel delete starter kit"
                disabled={deletingKit}
                onClick={() => setDeleteKitTarget(null)}
              >
                <X size={14} />
              </button>
            </div>
            <p style={{ fontSize: 12.5, color: 'var(--text-muted)', lineHeight: 1.5 }}>
              Permanently remove <strong>{deleteKitTarget.name}</strong> ({deleteKitTarget.screens} {deleteKitTarget.screens === 1 ? 'page' : 'pages'}, {deleteKitTarget.blocks} sections) from My Kits? Existing apps created from this kit will not be affected.
            </p>
            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8 }}>
              <button
                type="button"
                className="btn btn-sm"
                disabled={deletingKit}
                onClick={() => setDeleteKitTarget(null)}
              >
                Cancel
              </button>
              <button
                type="button"
                className="btn btn-danger btn-sm"
                disabled={deletingKit}
                onClick={() => {
                  const slug = deleteKitTarget.slug;
                  setDeletingKit(true);
                  void onDeleteTemplate(slug)
                    .finally(() => {
                      setDeletingKit(false);
                      setDeleteKitTarget(null);
                    });
                }}
              >
                <Trash2 size={12} />
                <span>{deletingKit ? 'Deleting...' : 'Delete Starter Kit'}</span>
              </button>
            </div>
          </div>
        </div>
      )}
    </section>
  );
};
