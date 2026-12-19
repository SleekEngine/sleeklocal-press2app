import React, { useState } from 'react';
import {
  Database,
  History,
  Layers,
  Palette,
  Plus,
  Settings2,
  Smartphone,
  Sparkles
} from 'lucide-react';
import type {
  AppProject,
  Block,
  BlockCatalogItem,
  PreviewData,
  SecretStatusResult,
  SectionPresetMeta,
  SnapshotMeta,
  StarterKitMeta
} from '../types';
import { PhoneCanvas } from './PhoneCanvas';
import type { DeviceModel } from '../data/devices';
import { DesignLeftRail } from './design/DesignLeftRail';
import { DesignRightInspector } from './design/DesignRightInspector';
import { DesignAIHelperTab } from './design/DesignAIHelperTab';

interface DesignStudioProps {
  project: AppProject;
  activeScreenId: string;
  selectedBlockId: string | null;
  previewData: PreviewData;
  blockCatalog: BlockCatalogItem[];
  sectionPresets: SectionPresetMeta[];
  starters: StarterKitMeta[];
  snapshots: SnapshotMeta[];
  secrets: SecretStatusResult | null;
  demoMode: boolean;
  playMode: boolean;
  phoneDark: boolean;
  studioDark?: boolean;
  device: DeviceModel;
  devices: DeviceModel[];
  initialDevicePickerOpen?: boolean;
  onSelectScreen: (id: string) => void;
  onSelectBlock: (id: string | null) => void;
  onUpdateProject: (updated: AppProject, label?: string) => void;
  onTogglePlayMode: (play: boolean) => void;
  onToggleDemoMode: (demo: boolean) => void;
  onTogglePhoneDark: () => void;
  onSelectDevice: (deviceId: string) => void;
  onAddCustomDevice: (device: DeviceModel) => void;
  onDeleteCustomDevice: (deviceId: string) => void;
  onOpenQRModal: () => void;
  onCaptureScreenshot: () => void;
  onGoConnect: () => void;
  onGoPublish: () => void;
  onCreateSnapshot: (label: string) => Promise<void>;
  onRestoreSnapshot: (id: string) => Promise<void>;
  onDeleteSnapshot: (id: string) => Promise<void>;
  onApplyDaemonProject: (proj: AppProject) => Promise<void>;
  onRefreshSecrets: () => Promise<void>;
  onUndo: () => void;
  canUndo: boolean;
  initialRightTab?: 'design' | 'ai';
  initialLeftSection?: 'screens' | 'blocks' | 'tabs' | 'backups';
  initialAddTab?: 'blocks' | 'presets';
  initialAIPlanPrompt?: string;
  notify: (msg: string) => void;
}

export const DesignStudio: React.FC<DesignStudioProps> = ({
  project,
  activeScreenId,
  selectedBlockId,
  previewData,
  blockCatalog,
  sectionPresets,
  snapshots,
  secrets,
  demoMode,
  playMode,
  phoneDark,
  studioDark = false,
  device,
  devices,
  initialDevicePickerOpen = false,
  onSelectScreen,
  onSelectBlock,
  onUpdateProject,
  onTogglePlayMode,
  onToggleDemoMode,
  onTogglePhoneDark,
  onSelectDevice,
  onAddCustomDevice,
  onDeleteCustomDevice,
  onOpenQRModal,
  onCaptureScreenshot,
  onGoConnect,
  onGoPublish,
  onCreateSnapshot,
  onRestoreSnapshot,
  onDeleteSnapshot,
  onApplyDaemonProject,
  onRefreshSecrets,
  onUndo,
  canUndo,
  initialRightTab = 'design',
  initialLeftSection = 'screens',
  initialAddTab = 'blocks',
  initialAIPlanPrompt = '',
  notify
}) => {
  const [leftSection, setLeftSection] = useState<'screens' | 'blocks' | 'tabs' | 'backups'>(initialLeftSection);
  const [addTab, setAddTab] = useState<'blocks' | 'presets'>(initialAddTab);
  const [rightTab, setRightTab] = useState<'design' | 'ai'>(initialRightTab);

  const screen = project.screens.find((s) => s.id === activeScreenId) || project.screens[0];
  const selectedBlock = screen?.blocks.find((b) => b.id === selectedBlockId) || null;
  const selectedIdx = selectedBlock ? screen.blocks.findIndex((b) => b.id === selectedBlock.id) : -1;

  const primaryHex = project.theme.primary_hex || '#0284C7';
  const tabScreens = project.screens.filter((s) => s.kind !== 'detail');
  const detailScreens = project.screens.filter((s) => s.kind === 'detail');

  const readinessCount = [
    project.source.mode !== 'sample' && Boolean(project.source.wp_url),
    Boolean(project.name && project.publish.bundle_id),
    snapshots.length > 0,
    Boolean(project.publish.last_exported_at)
  ].filter(Boolean).length;

  const mutateScreen = (fn: (blocks: Block[]) => Block[], label: string) => {
    const updated: AppProject = {
      ...project,
      screens: project.screens.map((s) => (s.id === screen.id ? { ...s, blocks: fn(s.blocks) } : s))
    };
    onUpdateProject(updated, label);
  };

  const updateSelectedBlock = (patch: Partial<Block>) => {
    if (!selectedBlock) return;
    mutateScreen(
      (blocks) => blocks.map((b) => (b.id === selectedBlock.id ? { ...b, ...patch } : b)),
      `Updated ${selectedBlock.title}`
    );
  };

  const addBlockFromCatalog = (item: BlockCatalogItem) => {
    const id = `blk-${Math.random().toString(36).slice(2, 8)}`;
    const defaultPropsByType: Record<string, Record<string, unknown>> = {
      bento_grid: {
        subtitle: 'Featured collections & curated drops',
        primary_tile: { badge: 'FEATURED', title: 'Workspace Studio', meta: '12 items · New', photo: 'keyboard' },
        secondary_tiles: [
          { badge: 'AUDIO', title: 'Studio Sound', meta: '$189', photo: 'headphones' },
          { badge: 'CRAFT', title: 'Morning Ritual', meta: '$64', photo: 'pourover' }
        ]
      },
      cta_banner: { subtitle: 'Tap to explore seasonal offers', cta_label: 'View Offer' },
      flash_sale_countdown: { subtitle: 'Up to 25% off studio picks', badge: 'FLASH SALE', hours_remaining: 11, cta_label: 'Shop Now' },
      post_detail: { enable_tts: true, show_font_controls: true, show_ugc_report: true },
      search_bar: { enable_barcode: false, recent_searches: ['Keyboard', 'Headphones', 'Pour-Over'] },
      profile_card: { enable_biometric: false, show_reorder: true, show_offline_saved: true, show_delete_account: true },
      rich_text: { body: 'Clean native mobile copy editable in one click.' },
      announcement_bar: { message: 'Free shipping over $75 · Code: SAVE10', code: 'SAVE10', dismissible: true },
      product_carousel: { mode: 'featured', limit: 6, hide_when_empty: true },
      stories_bar: {
        stories: [
          { id: 's1', label: 'New Drops', badge: 'NEW', headline: 'Winter Studio Drop', subtitle: 'Fresh tactile desk essentials.', cta_label: 'Shop Now', target: 'shop', color: '#0284C7' },
          { id: 's2', label: 'Flash Sale', badge: '20% OFF', headline: '48-Hour Studio Deals', subtitle: 'Save up to 20% on favorites.', cta_label: 'Shop Sale', target: 'shop', color: '#E11D48' },
          { id: 's3', label: 'Lookbook', badge: 'CURATED', headline: 'Calm Workspace Guide', subtitle: 'Minimal setups built for focus.', cta_label: 'Explore', target: 'shop', color: '#0D9488' }
        ]
      },
      tabbed_feed: { feed_kind: 'products', tabs: ['All', 'Desk', 'Audio', 'Home'], limit: 4 },
      promo_banner_grid: {
        layout: '2-up',
        banners: [
          { badge: 'LIMITED', title: 'Desk Essentials', subtitle: 'Up to 25% off', cta: 'Shop', photo: 'keyboard' },
          { badge: 'SPONSOR', title: 'Studio Audio', subtitle: 'Free 2-day shipping', cta: 'Explore', photo: 'headphones' }
        ]
      },
      brand_strip: { brands: ['Nordic', 'Kova', 'Aether', 'Loom', 'Solis', 'Vela'] },
      reviews_carousel: {
        style: 'card',
        limit: 6
      },
      video_spotlight: {
        video_url: '',
        duration: '1:45',
        subtitle: 'Paste your YouTube or Vimeo link',
        badge: 'VIDEO',
        photo: 'editorial'
      },
      faq_accordion: {
        items: [
          { q: 'How fast do orders ship?', a: 'Orders placed before 2 PM dispatch the same business day.' },
          { q: 'Does the app work offline?', a: 'Yes — recently viewed products and articles stay cached on your phone.' }
        ]
      },
      feature_cards: {
        items: [
          { title: 'Brand & Mobile Sprint', meta: '$490 · 5 days', desc: 'Polished native layouts tailored to your brand.' },
          { title: 'WordPress Speed Audit', meta: '$190 · 48 hrs', desc: 'REST API tuning and mobile caching setup.' }
        ]
      },
      contact_form: {
        subtitle: 'Send a quick note to our team.',
        button_label: 'Send Inquiry',
        fields: ['Name', 'Email', 'Message']
      },
      web_embed: { path: '/about', height: 380, hide_chrome: true },
      hero_slider: {
        badge: 'NEW COLLECTION',
        subtitle: 'Curated favorites synced live from your WordPress store.',
        cta_label: 'Shop Now',
        photo: 'heroDesk'
      },
      checkout_handoff: {
        button_label: 'Proceed to Secure Checkout',
        note: 'Secure checkout with full card, wallet & coupon support.'
      },
      trust_strip: {
        items: [
          { icon: 'truck', label: 'Free Shipping', sub: 'Over $75' },
          { icon: 'shield', label: '30-Day Returns', sub: 'Hassle-free' },
          { icon: 'clock', label: 'Support 9–6', sub: 'Live chat' }
        ]
      },
      spacer_divider: { size: 'md', show_divider: true }
    };
    const newBlock: Block = {
      id,
      type: item.type,
      title: item.label,
      data_binding: item.default_bind || 'custom',
      style_preset: 'minimal',
      accent: '',
      visible: true,
      locked: false,
      action:
        item.type === 'product_carousel' || item.type === 'tabbed_feed'
          ? { type: 'open_product', target: 'product_detail' }
          : item.type === 'announcement_bar' || item.type === 'promo_banner_grid' || item.type === 'brand_strip'
            ? { type: 'open_screen', target: 'shop' }
            : { type: 'none', target: '' },
      props: defaultPropsByType[item.type] || {}
    };
    mutateScreen((blocks) => [...blocks, newBlock], `Added ${item.label}`);
    onSelectBlock(id);
    setLeftSection('screens');
    notify(`Added ${item.label} to ${screen.title}.`);
  };

  const addSectionPreset = (preset: SectionPresetMeta) => {
    const inserted: Block[] = preset.blocks.map((tpl) => ({
      ...tpl,
      id: `blk-${Math.random().toString(36).slice(2, 8)}`,
      visible: true,
      locked: false,
      props: tpl.props ? { ...tpl.props } : {}
    }));
    mutateScreen((blocks) => [...blocks, ...inserted], `Inserted ${preset.name}`);
    if (inserted[0]) onSelectBlock(inserted[0].id);
    setLeftSection('screens');
    notify(`Inserted "${preset.name}" (${inserted.length} native blocks) onto ${screen.title}.`);
  };

  const moveBlock = (blockId: string, delta: -1 | 1) => {
    mutateScreen((blocks) => {
      const idx = blocks.findIndex((b) => b.id === blockId);
      if (idx < 0) return blocks;
      // Find nearest sibling in delta direction matching visibility so hidden blocks never cause a no-op.
      let target = idx + delta;
      if (blocks[idx].visible) {
        while (target >= 0 && target < blocks.length && !blocks[target].visible) {
          target += delta;
        }
      }
      if (target < 0 || target >= blocks.length) return blocks;
      const copy = [...blocks];
      const [item] = copy.splice(idx, 1);
      copy.splice(target, 0, item);
      return copy;
    }, 'Reordered block');
  };

  const duplicateBlock = (blockId: string) => {
    const src = screen.blocks.find((b) => b.id === blockId);
    if (!src) return;
    const copyId = `blk-${Math.random().toString(36).slice(2, 8)}`;
    const clone: Block = { ...src, id: copyId, title: `${src.title} Copy`, locked: false };
    mutateScreen((blocks) => {
      const idx = blocks.findIndex((b) => b.id === blockId);
      const out = [...blocks];
      out.splice(idx + 1, 0, clone);
      return out;
    }, `Duplicated ${src.title}`);
    onSelectBlock(copyId);
  };

  const deleteBlock = (blockId: string) => {
    mutateScreen((blocks) => blocks.filter((b) => b.id !== blockId), 'Deleted block');
    if (selectedBlockId === blockId) onSelectBlock(null);
  };

  const toggleScreenLock = () => {
    const updated: AppProject = {
      ...project,
      screens: project.screens.map((s) => (s.id === screen.id ? { ...s, locked: !s.locked } : s))
    };
    onUpdateProject(updated, `${screen.locked ? 'Unlocked' : 'AI-Locked'} ${screen.title}`);
    notify(
      screen.locked
        ? `Unlocked ${screen.title} for AI agents.`
        : `AI-Locked ${screen.title} — MCP agents cannot alter this screen.`
    );
  };

  return (
    <div className="velvet-workspace">
      <div className="velvet-dots" />

      {/* 1. Slim 58px Floating Left Glass Icon Dock with 9.5px Readable Labels */}
      <aside className="floating-icon-dock glass-panel">
        <button
          className={`dock-rail-btn ${leftSection === 'screens' ? 'active' : ''}`}
          onClick={() => setLeftSection('screens')}
        >
          <Smartphone size={15} />
          <span>Screens</span>
        </button>
        <button
          className={`dock-rail-btn ${leftSection === 'blocks' ? 'active' : ''}`}
          onClick={() => setLeftSection('blocks')}
        >
          <Plus size={15} />
          <span>Blocks</span>
        </button>
        <button
          className={`dock-rail-btn ${leftSection === 'tabs' ? 'active' : ''}`}
          onClick={() => setLeftSection('tabs')}
        >
          <Layers size={15} />
          <span>Tabs</span>
        </button>
        <button
          className="dock-rail-btn"
          onClick={() => {
            onSelectBlock(null);
            setRightTab('design');
          }}
          title="Edit global app theme"
        >
          <Palette size={15} />
          <span>Theme</span>
        </button>

        <div className="dock-rail-sep" />

        <button className="dock-rail-btn" onClick={onGoConnect}>
          <Database size={15} />
          <span>Data</span>
        </button>
        <button
          className={`dock-rail-btn ${leftSection === 'backups' ? 'active' : ''}`}
          onClick={() => setLeftSection('backups')}
        >
          <History size={15} />
          <span>Backups</span>
        </button>

        <button
          className="readiness-mini-pill"
          onClick={onGoPublish}
          title={`Quick Studio Readiness (${readinessCount}/4): Live Site, App Identity, Snapshot Backup, Exported Code. Click for full 16-point Store Pre-Flight.`}
        >
          <span className="status-dot" />
          <span>{readinessCount}/4</span>
        </button>
      </aside>

      <DesignLeftRail
        project={project}
        screen={screen}
        tabScreens={tabScreens}
        detailScreens={detailScreens}
        primaryHex={primaryHex}
        leftSection={leftSection}
        initialAddTab={initialAddTab}
        selectedBlockId={selectedBlockId}
        blockCatalog={blockCatalog}
        sectionPresets={sectionPresets}
        snapshots={snapshots}
        onSelectScreen={onSelectScreen}
        onSelectBlock={onSelectBlock}
        phoneDark={phoneDark}
        studioDark={studioDark}
        onUpdateProject={onUpdateProject}
        onMutateScreen={mutateScreen}
        onAddBlockFromCatalog={addBlockFromCatalog}
        onAddSectionPreset={addSectionPreset}
        onMoveBlock={moveBlock}
        onToggleScreenLock={toggleScreenLock}
        onSetLeftSection={setLeftSection}
        onSetRightTab={setRightTab}
        onCreateSnapshot={onCreateSnapshot}
        onRestoreSnapshot={onRestoreSnapshot}
        onDeleteSnapshot={onDeleteSnapshot}
        notify={notify}
      />

      {/* 3. Center Spatial Canvas Stage */}
      <PhoneCanvas
        project={project}
        screen={screen}
        selectedBlockId={selectedBlockId}
        previewData={previewData}
        demoMode={demoMode}
        playMode={playMode}
        phoneDark={phoneDark}
        device={device}
        devices={devices}
        initialPickerOpen={initialDevicePickerOpen}
        onSelectBlock={onSelectBlock}
        onSelectScreen={onSelectScreen}
        onTogglePlayMode={onTogglePlayMode}
        onToggleDemoMode={onToggleDemoMode}
        onTogglePhoneDark={onTogglePhoneDark}
        onSelectDevice={onSelectDevice}
        onAddCustomDevice={onAddCustomDevice}
        onDeleteCustomDevice={onDeleteCustomDevice}
        onOpenQRModal={onOpenQRModal}
        onCaptureScreenshot={onCaptureScreenshot}
        onMoveBlock={moveBlock}
        onDuplicateBlock={duplicateBlock}
        onDeleteBlock={deleteBlock}
        notify={notify}
      />

      {/* 4. Floating Right Glass Inspector (268px): [Design | ✦ AI Helper] */}
      <aside className="floating-right-sheet glass-panel">
        <div className="panel-header-tabs">
          <div className="pill-toggle">
            <button className={rightTab === 'design' ? 'active' : ''} onClick={() => setRightTab('design')}>
              <Settings2 size={12} />
              <span>Design</span>
            </button>
            <button className={rightTab === 'ai' ? 'active' : ''} onClick={() => setRightTab('ai')}>
              <Sparkles size={12} />
              <span>AI Helper</span>
            </button>
          </div>
        </div>

        <div className="panel-body">
          {rightTab === 'design' ? (
            <DesignRightInspector
              project={project}
              screen={screen}
              selectedBlock={selectedBlock}
              selectedIdx={selectedIdx}
              primaryHex={primaryHex}
              onSelectBlock={onSelectBlock}
              onUpdateProject={onUpdateProject}
              onUpdateSelectedBlock={updateSelectedBlock}
              onMoveBlock={moveBlock}
              onDuplicateBlock={duplicateBlock}
              onDeleteBlock={deleteBlock}
            />
          ) : (
            <DesignAIHelperTab
              project={project}
              screen={screen}
              activeScreenId={activeScreenId}
              secrets={secrets}
              canUndo={canUndo}
              initialAIPlanPrompt={initialAIPlanPrompt}
              onApplyDaemonProject={onApplyDaemonProject}
              onRefreshSecrets={onRefreshSecrets}
              onRestoreSnapshot={onRestoreSnapshot}
              onUndo={onUndo}
              notify={notify}
            />
          )}
        </div>
      </aside>
    </div>
  );
};
