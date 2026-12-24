import React, { Suspense, useEffect, useRef, useState } from 'react';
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
  CustomTemplateMeta,
  PreviewData,
  ProjectMediaItem,
  SecretStatusResult,
  SectionPresetMeta,
  SnapshotMeta,
  StarterKitMeta,
  SystemScreenId
} from '../types';
import { desktopAPI } from '../api/bridge';
import { PhoneCanvas } from './PhoneCanvas';
import type { SystemScreenSubState } from './phone/phoneTypes';
import type { DeviceModel } from '../data/devices';
import { DesignLeftRail } from './design/DesignLeftRail';
import { DesignRightInspector, type DesignLeftSection } from './design/DesignRightInspector';
const SaveKitModal = React.lazy(() =>
  import('./SaveKitModal').then((m) => ({ default: m.SaveKitModal }))
);
const DesignAIHelperTab = React.lazy(() =>
  import('./design/DesignAIHelperTab').then((m) => ({ default: m.DesignAIHelperTab }))
);

interface DesignStudioProps {
  project: AppProject;
  activeScreenId: string;
  activeSystemScreen?: SystemScreenId | null;
  onSelectSystemScreen?: (id: SystemScreenId | null) => void;
  initialDrawerOpen?: boolean;
  selectedBlockId: string | null;
  previewData: PreviewData;
  previewLoading?: boolean;
  blockCatalog: BlockCatalogItem[];
  sectionPresets: SectionPresetMeta[];
  starters: StarterKitMeta[];
  snapshots: SnapshotMeta[];
  projectMedia: ProjectMediaItem[];
  projectMediaMap: Record<string, string>;
  onRefreshProjectMedia: () => Promise<void>;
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
  onOpenAIAssistants?: () => void;
  onOpenSettings?: () => void;
  onRefreshLiveData?: () => Promise<void>;
  onCreateSnapshot: (label: string) => Promise<void>;
  onRestoreSnapshot: (id: string) => Promise<void>;
  onDeleteSnapshot: (id: string) => Promise<void>;
  onSaveAsTemplate?: (params: {
    app_slug: string;
    name: string;
    description: string;
    category: string;
    overwrite_slug?: string;
  }) => Promise<void>;
  customTemplates?: CustomTemplateMeta[];
  onApplyDaemonProject: (proj: AppProject) => Promise<void>;
  onRefreshSecrets: () => Promise<void>;
  onUndo: () => void;
  canUndo: boolean;
  initialRightTab?: 'design' | 'ai';
  initialLeftSection?: DesignLeftSection;
  initialAddTab?: 'blocks' | 'presets';
  initialAIPlanPrompt?: string;
  notify: (msg: string) => void;
}

export const DesignStudio: React.FC<DesignStudioProps> = ({
  project,
  activeScreenId,
  activeSystemScreen = null,
  onSelectSystemScreen,
  initialDrawerOpen = false,
  selectedBlockId,
  previewData,
  previewLoading = false,
  blockCatalog,
  sectionPresets,
  starters,
  snapshots,
  projectMedia,
  projectMediaMap,
  onRefreshProjectMedia,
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
  onOpenAIAssistants,
  onOpenSettings,
  onRefreshLiveData,
  onCreateSnapshot,
  onRestoreSnapshot,
  onDeleteSnapshot,
  onSaveAsTemplate,
  customTemplates = [],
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
  const [leftSection, setLeftSection] = useState<DesignLeftSection>(initialLeftSection);
  const [rightTab, setRightTab] = useState<'design' | 'ai'>(initialRightTab);
  const [saveKitOpen, setSaveKitOpen] = useState(false);
  const [drawerOpen, setDrawerOpen] = useState(initialDrawerOpen);
  const [customIconDataUrl, setCustomIconDataUrl] = useState<string | undefined>(undefined);
  const [systemSubState, setSystemSubState] = useState<SystemScreenSubState>({
    welcomeSlideIdx: 0,
    authTab: 'login',
    emptyTab: 'cart',
    offlineTab: 'offline',
    legalTab: 'hub'
  });
  const patchSystemSubState = React.useCallback((patch: Partial<SystemScreenSubState>) => {
    setSystemSubState((prev) => ({ ...prev, ...patch }));
  }, []);
  const [guideDismissed, setGuideDismissed] = useState(false);
  const rightInspectorBodyRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    if (rightInspectorBodyRef.current) {
      rightInspectorBodyRef.current.scrollTop = 0;
    }
  }, [selectedBlockId, activeSystemScreen, activeScreenId, rightTab]);

  // Lazily load custom app icon data URL ONLY when Splash / Auth preview or Drawer is open (zero idle RAM overhead).
  useEffect(() => {
    if (!desktopAPI.isDesktop()) {
      setCustomIconDataUrl(undefined);
      return;
    }
    if (!project.publish.custom_icon_path || (!drawerOpen && activeSystemScreen !== 'splash' && activeSystemScreen !== 'auth')) {
      setCustomIconDataUrl(undefined);
      return;
    }
    let active = true;
    void desktopAPI
      .getCustomIcon(project.slug)
      .then((info) => {
        if (active) setCustomIconDataUrl(info.configured ? info.data_url : undefined);
      })
      .catch(() => {
        if (active) setCustomIconDataUrl(undefined);
      });
    return () => {
      active = false;
    };
  }, [project.slug, project.publish.custom_icon_path, drawerOpen, activeSystemScreen]);

  useEffect(() => {
    const hasDrawer =
      Boolean(project.theme.drawer_enabled) ||
      project.theme.navigation_mode === 'tabs_drawer' ||
      project.theme.navigation_mode === 'drawer_only';
    if (!hasDrawer && drawerOpen) {
      setDrawerOpen(false);
    }
  }, [project.theme.drawer_enabled, project.theme.navigation_mode, drawerOpen]);

  const screen = project.screens.find((s) => s.id === activeScreenId) || project.screens[0];
  const selectedBlock = screen?.blocks.find((b) => b.id === selectedBlockId) || null;
  const selectedIdx = selectedBlock ? screen.blocks.findIndex((b) => b.id === selectedBlock.id) : -1;

  const primaryHex = project.theme.primary_hex || '#2563EB';
  const tabScreens = project.screens.filter((s) => s.kind !== 'detail');
  const detailScreens = project.screens.filter((s) => s.kind === 'detail');

  // Offline deterministic 1-line "Next Step" Project Guide (replaces unlabeled 4/4 pill)
  const nextStepGuide: { label: string; onClick: () => void } | null = (() => {
    if (project.source.mode === 'sample' || !project.source.wp_url) {
      return { label: 'Connect WordPress or App-Only', onClick: onGoConnect };
    }
    if (!project.publish.custom_icon_path) {
      return { label: 'Upload your custom app icon', onClick: onGoPublish };
    }
    if (!project.publish.last_exported_at) {
      return { label: 'Run store checks & export code', onClick: onGoPublish };
    }
    return { label: 'Preview live on your phone', onClick: onOpenQRModal };
  })();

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
        subtitle: 'Watch our quick story and behind-the-scenes tour',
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
          { title: 'WordPress Speed Audit', meta: '$190 · 48 hrs', desc: 'Site speed optimization and mobile layout tuning.' }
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
      spacer_divider: { size: 'md', show_divider: true },
      pricing_tiers: {
        subtitle: 'Transparent plans — cancel or switch anytime',
        tiers: [
          {
            name: 'Essential',
            price: '$29',
            cycle: '/month',
            badge: 'STARTER',
            featured: false,
            features: ['Full mobile access', 'Instant booking & updates', 'Priority email support'],
            cta_label: 'Choose Essential'
          },
          {
            name: 'Pro All-Access',
            price: '$59',
            cycle: '/month',
            badge: 'MOST POPULAR',
            featured: true,
            features: ['Unlimited sessions & perks', 'Monthly guest pass', 'VIP early access'],
            cta_label: 'Join Pro'
          }
        ]
      },
      booking_slots: {
        subtitle: 'Pick a day and available slot — instant confirmation',
        service_label: '45-Min Session',
        dates: ['Today', 'Tomorrow', 'Thu 14', 'Fri 15', 'Sat 16'],
        slots: ['9:30 AM', '11:00 AM', '1:30 PM', '3:00 PM', '4:30 PM', '6:00 PM'],
        button_label: 'Confirm Reservation',
        booking_url: ''
      },
      team_grid: {
        layout: 'grid',
        members: [
          { name: 'Dr. Elena Vance', role: 'Lead Specialist', meta: '4.9★ · 12 yrs', initials: 'EV' },
          { name: 'Marcus Thorne', role: 'Senior Director', meta: '4.9★ · 9 yrs', initials: 'MT' },
          { name: 'Nadia Chen', role: 'Client Advisor', meta: '5.0★ · 8 yrs', initials: 'NC' },
          { name: 'Jordan Park', role: 'Program Coach', meta: '4.8★ · 7 yrs', initials: 'JP' }
        ]
      },
      location_hours: {
        status_label: 'Open Now',
        is_open: true,
        address: '420 Market St, Suite 300, San Francisco, CA',
        phone: '+1 (415) 555-0192',
        map_query: '420 Market St San Francisco CA',
        hours: [
          { day: 'Mon – Fri', time: '8:30 AM – 7:00 PM' },
          { day: 'Saturday', time: '9:00 AM – 5:00 PM' },
          { day: 'Sunday', time: '10:00 AM – 3:00 PM' }
        ]
      },
      stats_counter: {
        items: [
          { value: '12K+', label: 'Members', sub: 'Active community' },
          { value: '4.9★', label: 'Rating', sub: '1,400+ reviews' },
          { value: '24h', label: 'Response', sub: 'Direct support' }
        ]
      },
      loyalty_card: {
        program_name: 'Studio Rewards Pass',
        tier: 'GOLD MEMBER',
        points_label: '480 pts',
        stamps_filled: 6,
        stamps_total: 8,
        reward_label: '2 more visits until a complimentary reward',
        code: 'VIP20',
        cta_label: 'Copy Code'
      },
      schedule_timeline: {
        subtitle: 'Live chronological lineup',
        items: [
          { time: '09:00 AM', title: 'Opening Welcome & Check-In', meta: 'Main Hall · Coffee & badges', tag: 'LIVE' },
          { time: '10:30 AM', title: 'Core Workshop & Guided Session', meta: 'Studio A · 60 min', tag: 'FEATURED' },
          { time: '01:00 PM', title: 'Deep Dive & Live Q&A', meta: 'Room 204 · Interactive', tag: 'SESSION' }
        ]
      },
      legal_links: {
        subtitle: 'Transparent privacy, terms, and account controls',
        show_privacy: true,
        show_terms: true,
        show_refunds: true,
        show_accessibility: true,
        show_cookie_settings: true,
        show_delete_account: true
      },
      quick_action_grid: {
        columns: 4,
        items: [
          { label: 'New In', icon: 'sparkles', target: 'shop', color: '#2563EB' },
          { label: 'Deals', icon: 'tag', target: 'shop', color: '#DC2626' },
          { label: 'Bookings', icon: 'calendar', target: 'home', color: '#0F766E' },
          { label: 'Saved', icon: 'heart', target: 'profile', color: '#BE185D' }
        ]
      },
      listing_cards: {
        layout: 'stack',
        subtitle: 'Curated top listings',
        items: [
          {
            badge: 'FEATURED',
            price: '$1,280,000',
            title: 'Pacific Heights Modern Residence',
            location: 'San Francisco, CA',
            specs: ['3 Beds', '2.5 Baths', '2,140 sqft'],
            photo: 'realestate'
          },
          {
            badge: 'NEW',
            price: '$4,200 / mo',
            title: 'Sunlit Waterfront Loft',
            location: 'Marina District, CA',
            specs: ['2 Beds', '2 Baths', '1,380 sqft'],
            photo: 'travel'
          }
        ]
      }
    };
    const primaryTargetScreen =
      project.screens.find((s) => s.id === 'shop')?.id ||
      project.screens.find((s) => s.id !== screen.id)?.id ||
      screen.id;
    const defaultActionByType = (): Block['action'] => {
      if (item.type === 'product_carousel' || item.type === 'tabbed_feed') {
        return { type: 'open_product', target: 'product_detail' };
      }
      if (item.type === 'contact_form') {
        return { type: 'submit_form', target: '' };
      }
      if (
        item.type === 'announcement_bar' ||
        item.type === 'promo_banner_grid' ||
        item.type === 'brand_strip' ||
        item.type === 'hero_slider' ||
        item.type === 'cta_banner' ||
        item.type === 'bento_grid' ||
        item.type === 'flash_sale_countdown' ||
        item.type === 'video_spotlight'
      ) {
        return { type: 'open_screen', target: primaryTargetScreen };
      }
      return { type: 'none', target: '' };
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
      action: defaultActionByType(),
      props: defaultPropsByType[item.type] ? JSON.parse(JSON.stringify(defaultPropsByType[item.type])) : {}
    };
    onSelectSystemScreen?.(null);
    mutateScreen((blocks) => [...blocks, newBlock], `Added ${item.label}`);
    onSelectBlock(id);
    notify(`Added ${item.label} to ${screen.title}.`);
  };

  const deepCloneVal = <T,>(val: T): T => {
    if (typeof structuredClone === 'function') {
      try {
        return structuredClone(val);
      } catch {
        // fallback below
      }
    }
    return JSON.parse(JSON.stringify(val)) as T;
  };

  const addSectionPreset = (preset: SectionPresetMeta) => {
    const inserted: Block[] = preset.blocks.map((tpl) => ({
      ...tpl,
      id: `blk-${Math.random().toString(36).slice(2, 8)}`,
      visible: true,
      locked: false,
      action: tpl.action ? { ...tpl.action } : { type: 'none', target: '' },
      props: tpl.props ? deepCloneVal(tpl.props) : {}
    }));
    onSelectSystemScreen?.(null);
    mutateScreen((blocks) => [...blocks, ...inserted], `Inserted ${preset.name}`);
    if (inserted[0]) onSelectBlock(inserted[0].id);
    notify(`Inserted "${preset.name}" (${inserted.length} sections) onto ${screen.title}.`);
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
    const clone: Block = {
      ...src,
      id: copyId,
      title: `${src.title} Copy`,
      locked: false,
      action: src.action ? { ...src.action } : { type: 'none', target: '' },
      props: src.props ? deepCloneVal(src.props) : {}
    };
    mutateScreen((blocks) => {
      const idx = blocks.findIndex((b) => b.id === blockId);
      const out = [...blocks];
      out.splice(idx + 1, 0, clone);
      return out;
    }, `Duplicated ${src.title}`);
    onSelectBlock(copyId);
  };

  const deleteBlock = (blockId: string) => {
    mutateScreen((blocks) => blocks.filter((b) => b.id !== blockId), 'Deleted section');
    if (selectedBlockId === blockId) onSelectBlock(null);
  };

  const renamePage = (screenId: string, nextTitle: string) => {
    const clean = nextTitle.trim().slice(0, 40);
    if (!clean) return;
    onUpdateProject(
      {
        ...project,
        screens: project.screens.map((s) => (s.id === screenId ? { ...s, title: clean } : s))
      },
      `Renamed page to ${clean}`
    );
    notify(`Renamed page to "${clean}".`);
  };

  const movePage = (screenId: string, delta: -1 | 1) => {
    const idx = project.screens.findIndex((s) => s.id === screenId);
    const target = idx + delta;
    if (idx < 0 || target < 0 || target >= project.screens.length) return;
    const copy = [...project.screens];
    const [item] = copy.splice(idx, 1);
    copy.splice(target, 0, item);
    onUpdateProject({ ...project, screens: copy }, `Moved page ${item.title}`);
  };

  const deletePage = (screenId: string) => {
    if (screenId === 'home' || project.screens.length <= 1) {
      notify('The Home page cannot be deleted.');
      return;
    }
    const targetScreen = project.screens.find((s) => s.id === screenId);
    if (!targetScreen) return;
    const nextScreens = project.screens.filter((s) => s.id !== screenId);
    const nextTabs = project.bottom_tabs.filter((bt) => bt.screen_id !== screenId);
    onUpdateProject(
      {
        ...project,
        screens: nextScreens,
        bottom_tabs: nextTabs.length >= 1 ? nextTabs : [{ screen_id: nextScreens[0].id, label: nextScreens[0].title, icon: nextScreens[0].icon || 'home' }]
      },
      `Deleted page ${targetScreen.title}`
    );
    if (activeScreenId === screenId) {
      onSelectScreen(nextScreens[0].id);
      onSelectBlock(null);
    }
    notify(`Deleted page "${targetScreen.title}" (Ctrl+Z to undo).`);
  };

  const duplicatePage = (screenId: string) => {
    const src = project.screens.find((s) => s.id === screenId);
    if (!src) return;
    let suffix = 2;
    let nextId = `${src.id}_copy`;
    while (project.screens.some((s) => s.id === nextId)) {
      nextId = `${src.id}_copy_${suffix++}`;
    }
    const clonedBlocks = src.blocks.map((b, idx) => ({
      ...deepCloneVal(b),
      id: `blk-${Math.random().toString(36).slice(2, 8)}-${idx}`,
      locked: false,
      action: b.action ? deepCloneVal(b.action) : { type: 'none', target: '' },
      props: b.props ? deepCloneVal(b.props) : {}
    }));
    const copyScreen = {
      ...deepCloneVal(src),
      id: nextId,
      title: `${src.title} Copy`,
      locked: false,
      blocks: clonedBlocks
    };
    onUpdateProject(
      { ...project, screens: [...project.screens, copyScreen] },
      `Duplicated page ${src.title}`
    );
    onSelectScreen(nextId);
    notify(`Duplicated "${src.title}".`);
  };

  const resetPageToDefault = (screenId: string) => {
    const src = project.screens.find((s) => s.id === screenId);
    if (!src) return;
    const resetBlocks: Block[] = [
      {
        id: `blk-${Math.random().toString(36).slice(2, 8)}`,
        type: 'header',
        title: src.title,
        data_binding: 'custom',
        style_preset: 'minimal',
        accent: '',
        visible: true,
        locked: false,
        action: { type: 'none', target: '' }
      },
      {
        id: `blk-${Math.random().toString(36).slice(2, 8)}`,
        type: 'hero_slider',
        title: `Welcome to ${project.name}`,
        data_binding: 'custom',
        style_preset: 'minimal',
        accent: '',
        visible: true,
        locked: false,
        action: { type: 'none', target: '' },
        props: {
          badge: 'FEATURED',
          subtitle: 'Add sections from the left panel to customize this page.',
          cta_label: 'Get Started'
        }
      }
    ];
    onUpdateProject(
      {
        ...project,
        screens: project.screens.map((s) => (s.id === screenId ? { ...s, blocks: resetBlocks } : s))
      },
      `Reset ${src.title} page`
    );
    onSelectBlock(null);
    notify(`Reset "${src.title}" to a clean starter layout (Ctrl+Z to undo).`);
  };

  const toggleScreenLock = () => {
    const updated: AppProject = {
      ...project,
      screens: project.screens.map((s) => (s.id === screen.id ? { ...s, locked: !s.locked } : s))
    };
    onUpdateProject(updated, `${screen.locked ? 'Unlocked' : 'Protected'} ${screen.title}`);
    notify(
      screen.locked
        ? `Unlocked ${screen.title} for AI tools.`
        : `Protected ${screen.title} — AI tools cannot change this page.`
    );
  };

  return (
    <div className="velvet-workspace design-dots">

      {/* 1. Slim 58px Floating Left Icon Rail — All 6 icons open real Left Drawers */}
      <aside className="floating-icon-dock glass-panel">
        <button
          className={`dock-rail-btn ${leftSection === 'screens' ? 'active' : ''}`}
          onClick={() => setLeftSection('screens')}
        >
          <Smartphone size={15} />
          <span>Pages</span>
        </button>
        <button
          className={`dock-rail-btn ${leftSection === 'blocks' ? 'active' : ''}`}
          onClick={() => {
            onSelectSystemScreen?.(null);
            setLeftSection('blocks');
          }}
        >
          <Plus size={15} />
          <span>Add</span>
        </button>
        <button
          className={`dock-rail-btn ${leftSection === 'tabs' ? 'active' : ''}`}
          onClick={() => setLeftSection('tabs')}
        >
          <Layers size={15} />
          <span>Menu</span>
        </button>
        <button
          className={`dock-rail-btn ${leftSection === 'theme' ? 'active' : ''}`}
          onClick={() => setLeftSection('theme')}
          title="Edit global app theme"
        >
          <Palette size={15} />
          <span>Theme</span>
        </button>

        <div className="dock-rail-sep" />

        <button
          className={`dock-rail-btn ${leftSection === 'site' ? 'active' : ''}`}
          onClick={() => setLeftSection('site')}
          title="Inspect connected WordPress site & preview data"
        >
          <Database size={15} />
          <span>Site</span>
        </button>
        <button
          className={`dock-rail-btn ${leftSection === 'backups' ? 'active' : ''}`}
          onClick={() => setLeftSection('backups')}
        >
          <History size={15} />
          <span>Backups</span>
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
        activeSystemScreen={activeSystemScreen}
        onSelectSystemScreen={(id) => {
          onSelectSystemScreen?.(id);
          if (id) setDrawerOpen(false);
        }}
        onPreviewDrawer={() => {
          onSelectSystemScreen?.(null);
          onTogglePlayMode(true);
          setDrawerOpen(true);
        }}
        blockCatalog={blockCatalog}
        sectionPresets={sectionPresets}
        snapshots={snapshots}
        previewData={previewData}
        previewLoading={previewLoading}
        demoMode={demoMode}
        onToggleDemoMode={onToggleDemoMode}
        onRefreshLiveData={onRefreshLiveData}
        onSyncPhoneDark={(wantDark) => {
          if (wantDark !== phoneDark) onTogglePhoneDark();
        }}
        onSelectScreen={(id) => {
          onSelectSystemScreen?.(null);
          onSelectScreen(id);
        }}
        onSelectBlock={onSelectBlock}
        phoneDark={phoneDark}
        studioDark={studioDark}
        onUpdateProject={onUpdateProject}
        onMutateScreen={mutateScreen}
        onAddBlockFromCatalog={addBlockFromCatalog}
        onAddSectionPreset={addSectionPreset}
        onMoveBlock={moveBlock}
        onDeleteBlock={deleteBlock}
        onDuplicatePage={duplicatePage}
        onResetPage={resetPageToDefault}
        onRenamePage={renamePage}
        onMovePage={movePage}
        onDeletePage={deletePage}
        onToggleScreenLock={toggleScreenLock}
        onSetLeftSection={setLeftSection}
        onSetRightTab={setRightTab}
        onCreateSnapshot={onCreateSnapshot}
        onRestoreSnapshot={onRestoreSnapshot}
        onDeleteSnapshot={onDeleteSnapshot}
        onOpenSaveKitModal={onSaveAsTemplate ? () => setSaveKitOpen(true) : undefined}
        projectMedia={projectMedia}
        onRefreshProjectMedia={onRefreshProjectMedia}
        onGoConnect={onGoConnect}
        customIconDataUrl={customIconDataUrl}
        notify={notify}
      />

      {/* 3. Center Spatial Canvas Stage */}
      <PhoneCanvas
        project={project}
        screen={screen}
        activeSystemScreen={activeSystemScreen}
        systemSubState={systemSubState}
        onChangeSystemSubState={patchSystemSubState}
        onCloseSystemScreen={() => onSelectSystemScreen?.(null)}
        drawerOpen={drawerOpen}
        onSetDrawerOpen={setDrawerOpen}
        customIconDataUrl={customIconDataUrl}
        selectedBlockId={selectedBlockId}
        previewData={previewData}
        projectMediaMap={projectMediaMap}
        previewLoading={previewLoading}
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
        onGoConnect={onGoConnect}
        onMoveBlock={moveBlock}
        onDuplicateBlock={duplicateBlock}
        onDeleteBlock={deleteBlock}
        nextStepGuide={null}
        onDismissNextStepGuide={() => setGuideDismissed(true)}
        notify={notify}
      />

      {/* 4. Floating Right Glass Inspector (268px): [Inspector | ✦ AI Helper] */}
      <aside className="floating-right-sheet glass-panel">
        <div className="panel-header-tabs">
          <div className="pill-toggle">
            <button className={rightTab === 'design' ? 'active' : ''} onClick={() => setRightTab('design')}>
              <Settings2 size={12} />
              <span>Inspector</span>
            </button>
            <button className={rightTab === 'ai' ? 'active' : ''} onClick={() => setRightTab('ai')}>
              <Sparkles size={12} />
              <span>AI Helper</span>
            </button>
          </div>
        </div>

        <div className="panel-body" ref={rightInspectorBodyRef}>
          {rightTab === 'design' ? (
            <DesignRightInspector
              project={project}
              screen={screen}
              activeSystemScreen={activeSystemScreen}
              systemSubState={systemSubState}
              onChangeSystemSubState={patchSystemSubState}
              onSelectSystemScreen={(id) => {
                onSelectBlock(null);
                onSelectSystemScreen?.(id);
                if (id) setDrawerOpen(false);
              }}
              onCloseSystemScreen={() => onSelectSystemScreen?.(null)}
              onOpenLeftSection={(sec) => {
                if (sec === 'blocks') onSelectSystemScreen?.(null);
                setLeftSection(sec);
              }}
              onToggleScreenLock={toggleScreenLock}
              previewData={previewData}
              projectMedia={projectMedia}
              customIconDataUrl={customIconDataUrl}
              onRefreshProjectMedia={onRefreshProjectMedia}
              onGoConnect={onGoConnect}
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
            <Suspense fallback={<div style={{ padding: 14, fontSize: 12, color: 'var(--text-soft)' }}>Loading AI Helper…</div>}>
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
                onOpenAIAssistants={onOpenAIAssistants}
                onOpenSettings={onOpenSettings}
                onToggleAppLock={() =>
                  onUpdateProject(
                    { ...project, locked: !project.locked },
                    project.locked ? 'Unlocked app for AI' : 'Protected app from AI edits'
                  )
                }
                onToggleScreenLock={toggleScreenLock}
                notify={notify}
              />
            </Suspense>
          )}
        </div>
      </aside>

      {onSaveAsTemplate && saveKitOpen && (
        <Suspense fallback={null}>
          <SaveKitModal
            open={saveKitOpen}
            appSlug={project.slug}
            appName={project.name}
            defaultCategory={starters.find((s) => s.id === project.starter_kit)?.group || 'Custom'}
            existingTemplates={customTemplates}
            onSave={onSaveAsTemplate}
            onClose={() => setSaveKitOpen(false)}
          />
        </Suspense>
      )}
    </div>
  );
};
