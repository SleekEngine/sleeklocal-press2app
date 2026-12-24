import React, { Suspense } from 'react';
import {
  Database,
  Layers,
  Lock,
  Palette,
  Plus,
  Smartphone,
  Unlock
} from 'lucide-react';
import type { AppProject, Block, PreviewData, ProjectMediaItem, Screen, SystemScreenId } from '../../types';
import type { SystemScreenSubState } from '../phone/phoneTypes';
import { ToggleSwitch } from '../StudioControls';

const SelectedBlockInspector = React.lazy(() =>
  import('./SelectedBlockInspector').then((m) => ({ default: m.SelectedBlockInspector }))
);
const SystemScreensInspector = React.lazy(() =>
  import('./SystemScreensInspector').then((m) => ({ default: m.SystemScreensInspector }))
);

const COMMERCE_KITS = new Set([
  'modern-shop',
  'boutique-fashion',
  'grocery-quick-add',
  'restaurant-cafe',
  'electronics-megastore'
]);

export type DesignLeftSection = 'screens' | 'blocks' | 'tabs' | 'theme' | 'site' | 'backups';

export interface DesignRightInspectorProps {
  project: AppProject;
  screen: Screen;
  activeSystemScreen?: SystemScreenId | null;
  systemSubState?: SystemScreenSubState;
  onChangeSystemSubState?: (patch: Partial<SystemScreenSubState>) => void;
  onSelectSystemScreen?: (id: SystemScreenId | null) => void;
  onCloseSystemScreen?: () => void;
  onOpenLeftSection?: (sec: DesignLeftSection) => void;
  onToggleScreenLock?: () => void;
  previewData?: PreviewData;
  projectMedia?: ProjectMediaItem[];
  customIconDataUrl?: string;
  onRefreshProjectMedia?: () => Promise<void>;
  onGoConnect?: () => void;
  selectedBlock: Block | null;
  selectedIdx: number;
  primaryHex: string;
  onSelectBlock: (id: string | null) => void;
  onUpdateProject: (updated: AppProject, label?: string) => void;
  onUpdateSelectedBlock: (patch: Partial<Block>) => void;
  onMoveBlock: (blockId: string, delta: -1 | 1) => void;
  onDuplicateBlock: (blockId: string) => void;
  onDeleteBlock: (blockId: string) => void;
}

export const DesignRightInspector: React.FC<DesignRightInspectorProps> = ({
  project,
  screen,
  activeSystemScreen = null,
  systemSubState,
  onChangeSystemSubState,
  onSelectSystemScreen,
  onCloseSystemScreen,
  onOpenLeftSection,
  onToggleScreenLock,
  previewData,
  projectMedia = [],
  customIconDataUrl,
  onRefreshProjectMedia,
  onGoConnect,
  selectedBlock,
  selectedIdx,
  onSelectBlock,
  onUpdateProject,
  onUpdateSelectedBlock,
  onMoveBlock,
  onDuplicateBlock,
  onDeleteBlock
}) => {
  const hasCommerceCapability = Boolean(
    project.source.woo_store_api_ready ||
      (previewData?.live && previewData.products.length > 0) ||
      COMMERCE_KITS.has(project.starter_kit)
  );

  if (activeSystemScreen) {
    return (
      <Suspense fallback={<div style={{ padding: 14, fontSize: 12, color: 'var(--text-soft)' }}>Loading screen editor…</div>}>
        <SystemScreensInspector
          project={project}
          systemScreen={activeSystemScreen}
          subState={systemSubState}
          onChangeSubState={onChangeSystemSubState}
          projectMedia={projectMedia}
          onRefreshProjectMedia={onRefreshProjectMedia}
          onGoConnect={onGoConnect}
          onUpdateProject={onUpdateProject}
          onCloseSystemScreen={() => onCloseSystemScreen?.()}
        />
      </Suspense>
    );
  }

  if (selectedBlock) {
    return (
      <Suspense fallback={<div style={{ padding: 14, fontSize: 12, color: 'var(--text-soft)' }}>Loading section inspector…</div>}>
        <SelectedBlockInspector
          project={project}
          screen={screen}
          selectedBlock={selectedBlock}
          selectedIdx={selectedIdx}
          hasCommerceCapability={hasCommerceCapability}
          projectMedia={projectMedia}
          customIconDataUrl={customIconDataUrl}
          onRefreshProjectMedia={onRefreshProjectMedia}
          onGoConnect={onGoConnect}
          onSelectSystemScreen={onSelectSystemScreen}
          onSelectBlock={onSelectBlock}
          onUpdateProject={onUpdateProject}
          onUpdateSelectedBlock={onUpdateSelectedBlock}
          onMoveBlock={onMoveBlock}
          onDuplicateBlock={onDuplicateBlock}
          onDeleteBlock={onDeleteBlock}
        />
      </Suspense>
    );
  }

  const isBottomTab = project.bottom_tabs.some((bt) => bt.screen_id === screen.id);
  const totalSections = screen.blocks.length;
  const visibleSections = screen.blocks.filter((b) => b.visible).length;
  const hiddenSections = Math.max(0, totalSections - visibleSections);

  return (
    <>
      {/* Calm Current Page Overview Card (Zero Duplicated Theme Controls) */}
      <div className="inspector-section">
        <div className="micro-heading">Current Page Overview</div>
        <div
          className="glass-card"
          style={{
            padding: 11,
            borderRadius: 12,
            display: 'flex',
            flexDirection: 'column',
            gap: 8
          }}
        >
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 7, minWidth: 0 }}>
              <Smartphone size={14} color="var(--accent)" style={{ flexShrink: 0 }} />
              <span
                style={{
                  fontWeight: 700,
                  fontSize: 13.5,
                  color: 'var(--text)',
                  overflow: 'hidden',
                  textOverflow: 'ellipsis',
                  whiteSpace: 'nowrap'
                }}
              >
                {screen.title}
              </span>
            </div>
            <span className={`badge ${isBottomTab ? 'badge-accent' : ''}`} style={{ fontSize: 9.5, flexShrink: 0 }}>
              {isBottomTab ? 'Bottom Tab' : screen.kind === 'detail' ? 'Detail Page' : 'Inner Page'}
            </span>
          </div>

          <div style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 11.5, color: 'var(--text-muted)' }}>
            <span>
              <strong style={{ color: 'var(--text)' }}>{totalSections}</strong>{' '}
              {totalSections === 1 ? 'section' : 'sections'}
            </span>
            {hiddenSections > 0 && (
              <span style={{ color: 'var(--text-soft)' }}>· {hiddenSections} hidden</span>
            )}
          </div>

          <div style={{ fontSize: 11, color: 'var(--text-soft)', lineHeight: 1.45 }}>
            Click any section on the phone preview or in the left outline to edit its content and styling.
          </div>
        </div>
      </div>

      {/* Quick 1-Click Left-Drawer Shortcuts */}
      <div className="inspector-section">
        <div className="micro-heading">Quick Actions</div>
        <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
          <button
            type="button"
            className="btn btn-soft btn-sm"
            style={{ width: '100%', justifyContent: 'flex-start', height: 30, padding: '0 10px' }}
            onClick={() => onOpenLeftSection?.('blocks')}
          >
            <Plus size={13} />
            <span>Add Section</span>
          </button>
          <button
            type="button"
            className="btn btn-sm"
            style={{ width: '100%', justifyContent: 'flex-start', height: 30, padding: '0 10px' }}
            onClick={() => onOpenLeftSection?.('theme')}
          >
            <Palette size={13} />
            <span>Edit App Theme</span>
          </button>
          <button
            type="button"
            className="btn btn-sm"
            style={{ width: '100%', justifyContent: 'flex-start', height: 30, padding: '0 10px' }}
            onClick={() => onOpenLeftSection?.('tabs')}
          >
            <Layers size={13} />
            <span>Edit Tabs &amp; Menu</span>
          </button>
          <button
            type="button"
            className="btn btn-sm"
            style={{ width: '100%', justifyContent: 'flex-start', height: 30, padding: '0 10px' }}
            onClick={() => onOpenLeftSection?.('site')}
          >
            <Database size={13} />
            <span>Manage Site Data</span>
          </button>
        </div>
      </div>

      {/* Page Lock Toggle */}
      <div className="inspector-section">
        <div className="micro-heading">Page Protection</div>
        <div className="switch-row">
          <div>
            <div style={{ fontSize: 12, fontWeight: 500, display: 'flex', alignItems: 'center', gap: 6 }}>
              {screen.locked ? <Lock size={12} color="var(--warn)" /> : <Unlock size={12} color="var(--text-soft)" />}
              <span>Page Lock</span>
            </div>
            <div style={{ fontSize: 10.5, color: 'var(--text-soft)', marginTop: 2 }}>
              {screen.locked ? `AI tools cannot edit "${screen.title}"` : `AI tools can edit "${screen.title}"`}
            </div>
          </div>
          <ToggleSwitch
            checked={Boolean(screen.locked)}
            tone="warn"
            label={`Protect ${screen.title} page from AI edits`}
            onChange={() => {
              if (onToggleScreenLock) {
                onToggleScreenLock();
              } else {
                onUpdateProject(
                  {
                    ...project,
                    screens: project.screens.map((s) => (s.id === screen.id ? { ...s, locked: !s.locked } : s))
                  },
                  `${screen.locked ? 'Unlocked' : 'Protected'} ${screen.title}`
                );
              }
            }}
          />
        </div>
      </div>
    </>
  );
};
