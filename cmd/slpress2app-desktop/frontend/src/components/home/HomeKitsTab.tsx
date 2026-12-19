import React, { useMemo, useState } from 'react';
import type { StarterKitMeta } from '../../types';
import { StarterMiniPreview } from '../StudioArt';

export interface HomeKitsTabProps {
  starters: StarterKitMeta[];
  busy: boolean;
  onCreateStarter: (starterId: string, name?: string) => Promise<void>;
}

export const HomeKitsTab: React.FC<HomeKitsTabProps> = ({ starters, busy, onCreateStarter }) => {
  const [starterCategory, setStarterCategory] = useState<'all' | 'Commerce' | 'Publishing & Media' | 'Services & Directory'>('all');

  const filteredStarters = useMemo(() => {
    if (starterCategory === 'all') return starters;
    return starters.filter((k) => k.group === starterCategory);
  }, [starters, starterCategory]);

  const runStarterCreate = onCreateStarter;

  return (
          <section style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
            <div style={{ display: 'flex', alignItems: 'flex-end', justifyContent: 'space-between', gap: 12, flexWrap: 'wrap' }}>
              <div>
                <h1 style={{ fontSize: 22, fontWeight: 600, letterSpacing: '-0.025em' }}>
                  Curated Offline Starter Kits ({starters.length || 10})
                </h1>
                <p style={{ color: 'var(--text-muted)', fontSize: 13 }}>
                  Lightweight instant starter templates — 100% customizable visually and ready for iOS &amp; Android export.
                </p>
              </div>
              <div className="filter-pills-row">
                {(['all', 'Commerce', 'Publishing & Media', 'Services & Directory'] as const).map((cat) => {
                  const count = cat === 'all' ? starters.length: starters.filter((k) => k.group === cat).length;
                  return (
                    <button
                      key={cat}
                      className={`filter-pill ${starterCategory === cat ? 'active': ''}`}
                      onClick={() => setStarterCategory(cat)}
                    >
                      {cat === 'all' ? `All (${count})`: `${cat} (${count})`}
                    </button>
);
                })}
              </div>
            </div>
            <div className="starter-grid">
              {filteredStarters.map((kit) => (
                <button key={kit.id} className="starter-card" disabled={busy} onClick={() => void runStarterCreate(kit.id)}>
                  <StarterMiniPreview kitId={kit.id} />
                  <div className="starter-meta" style={{ gap: 5 }}>
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 6 }}>
                      <span style={{ fontWeight: 600, fontSize: 13.5, color: 'var(--text)' }}>{kit.name}</span>
                      <span className="badge" style={{ fontSize: 10, padding: '1px 6px' }}>{kit.category}</span>
                    </div>
                    <p style={{ fontSize: 12, color: 'var(--text-muted)' }}>{kit.tagline}</p>
                    <p style={{ fontSize: 11, color: 'var(--text-soft)' }}>
                      {kit.screens} screens · {kit.recommended_for}
                    </p>
                  </div>
                </button>
))}
            </div>
          </section>
  );
};
