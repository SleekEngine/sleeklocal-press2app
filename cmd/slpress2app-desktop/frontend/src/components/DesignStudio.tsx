import React, { useEffect, useRef, useState } from 'react';
import {
  ArrowDown,
  ArrowLeft,
  ArrowUp,
  CheckCircle2,
  ChevronDown,
  ChevronRight,
  Copy,
  Database,
  Eye,
  EyeOff,
  History,
  KeyRound,
  Layers,
  ListChecks,
  Lock,
  Palette,
  Plus,
  RefreshCw,
  RotateCcw,
  Settings2,
  ShieldCheck,
  Smartphone,
  Sparkles,
  Square,
  Trash2,
  Unlock,
  Zap
} from 'lucide-react';
import type {
  AIChatResponse,
  AITestConnectionResponse,
  AppProject,
  Block,
  BlockCatalogItem,
  OllamaModelsResponse,
  PreviewData,
  SecretStatusResult,
  SectionPresetMeta,
  SnapshotMeta,
  StarterKitMeta
} from '../types';
import { desktopAPI } from '../api/bridge';
import { PhoneCanvas } from './PhoneCanvas';
import { BlockContentEditors } from './BlockContentEditors';
import type { DeviceModel } from '../data/devices';
import { MiniScreenThumbnail } from './StudioArt';
import { applyAppRename } from '../utils/projectNaming';
import { StudioSelect, ToggleSwitch } from './StudioControls';

const BRAND_SWATCHES = ['#0284C7', '#0EA5E9', '#0D9488', '#4F46E5', '#E11D48', '#D97706', '#111318'];
const SUPPORT_PHONE_RE = /^[+\d\s().-]{7,20}$/;
const SUPPORT_EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

function isValidSupportPhone(val: string): boolean {
  const s = val.trim();
  if (!s) return true;
  if (!SUPPORT_PHONE_RE.test(s)) return false;
  const digits = s.replace(/\D/g, '').length;
  return digits >= 7;
}

function isValidSupportEmail(val: string): boolean {
  const s = val.trim();
  if (!s) return true;
  return SUPPORT_EMAIL_RE.test(s) && !/[<>'"`]/.test(s);
}

function blockDotColor(type: string, primaryHex: string): string {
  if (
    type === 'hero_slider' ||
    type === 'cta_banner' ||
    type === 'bento_grid' ||
    type === 'promo_banner_grid' ||
    type === 'stories_bar' ||
    type === 'video_spotlight'
  ) {
    return primaryHex || '#38BDF8';
  }
  if (type === 'flash_sale_countdown' || type === 'announcement_bar') return '#EF4444';
  if (
    type === 'product_grid' ||
    type === 'product_carousel' ||
    type === 'tabbed_feed' ||
    type === 'cart_summary' ||
    type === 'checkout_handoff' ||
    type === 'brand_strip'
  ) {
    return '#10B981';
  }
  if (type === 'posts_feed' || type === 'post_detail' || type === 'reviews_carousel') return '#F59E0B';
  return '#8B909A';
}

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
  const [blockCategoryFilter, setBlockCategoryFilter] = useState<string>('all');
  const [blockSearch, setBlockSearch] = useState('');
  const [rightTab, setRightTab] = useState<'design' | 'ai'>(initialRightTab);
  const [advancedOpen, setAdvancedOpen] = useState(false);

  // Built-in BYOK AI Engine state
  const [aiMode, setAiMode] = useState<'byok' | 'mcp'>('byok');
  const [aiProvider, setAiProvider] = useState<'gemini' | 'openai' | 'anthropic' | 'ollama'>('gemini');
  const [aiExecMode, setAiExecMode] = useState<'plan' | 'build'>('plan');
  const [aiPrompt, setAiPrompt] = useState('');
  const [aiBusy, setAiBusy] = useState(false);
  const activeAIReqId = useRef<string>('');
  const [ollamaInfo, setOllamaInfo] = useState<OllamaModelsResponse | null>(null);
  const [ollamaModel, setOllamaModel] = useState('');
  const [keyDrawerOpen, setKeyDrawerOpen] = useState(false);
  const [inlineKeyInput, setInlineKeyInput] = useState('');
  const [keyTestRes, setKeyTestRes] = useState<AITestConnectionResponse | null>(null);
  const [keyTesting, setKeyTesting] = useState(false);
  const [aiLastResponse, setAiLastResponse] = useState<AIChatResponse | null>(null);
  const [activityExpanded, setActivityExpanded] = useState(true);
  const [snapshotLabel, setSnapshotLabel] = useState('');

  const [addingScreen, setAddingScreen] = useState(false);
  const [newScreenTitle, setNewScreenTitle] = useState('');
  const [newScreenError, setNewScreenError] = useState('');

  // Validated drafts for Floating Support inputs so invalid/XSS strings never activate preview FAB or export broken links.
  const [waDraft, setWaDraft] = useState(project.publish.support_whatsapp || '');
  const [phoneDraft, setPhoneDraft] = useState(project.publish.support_phone || '');
  const [emailDraft, setEmailDraft] = useState(project.publish.support_email || '');

  useEffect(() => {
    setWaDraft(project.publish.support_whatsapp || '');
    setPhoneDraft(project.publish.support_phone || '');
    setEmailDraft(project.publish.support_email || '');
  }, [project.slug, project.publish.support_whatsapp, project.publish.support_phone, project.publish.support_email]);

  const waInvalid = !isValidSupportPhone(waDraft);
  const phoneInvalid = !isValidSupportPhone(phoneDraft);
  const emailInvalid = !isValidSupportEmail(emailDraft);

  useEffect(() => {
    if (aiProvider === 'ollama' && desktopAPI.isDesktop()) {
      void desktopAPI
        .discoverOllamaModels()
        .then((res) => {
          setOllamaInfo(res);
          if (res.models.length > 0 && !ollamaModel) {
            setOllamaModel(res.models[0]);
          }
        })
        .catch(() => {});
    }
  }, [aiProvider, ollamaModel]);

  const initialPlanRan = useRef(false);
  useEffect(() => {
    if (!initialAIPlanPrompt || initialPlanRan.current || !desktopAPI.isDesktop()) return;
    initialPlanRan.current = true;
    setAiPrompt(initialAIPlanPrompt);
    void desktopAPI
      .runAIChat({
        slug: project.slug,
        screen_id: activeScreenId || 'home',
        provider: 'gemini',
        mode: 'plan',
        prompt: initialAIPlanPrompt
      })
      .then((res) => setAiLastResponse(res))
      .catch(() => {});
  }, [initialAIPlanPrompt, project.slug, activeScreenId]);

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

  const handleAddScreen = (e: React.FormEvent) => {
    e.preventDefault();
    const title = newScreenTitle.trim();
    if (!title) return;
    const rawLower = title.toLowerCase();
    const reservedScreenIds = new Set([
      'index',
      'layout',
      '_layout',
      '_sitemap',
      '+not-found',
      '+html',
      'product',
      'post',
      'checkout',
      'login',
      'register',
      'account',
      'custom',
      'delete_account',
      'delete-account',
      'report_content',
      'report-content',
      'not_found',
      'not-found'
    ]);
    // Check leading '_' or '+' and exact reserved names BEFORE slug normalization strips prefixes.
    if (rawLower.startsWith('_') || rawLower.startsWith('+') || reservedScreenIds.has(rawLower)) {
      const msg = "Screen names starting with '_' or '+' and reserved routes like '_layout' or 'index' cannot be used.";
      setNewScreenError(msg);
      notify(msg);
      return;
    }
    const id = rawLower
      .replace(/[^a-z0-9]+/g, '_')
      .replace(/^_|_$/g, '');
    if (!id || reservedScreenIds.has(id)) {
      const msg = "Screen names starting with '_' or '+' and reserved routes like '_layout' or 'index' cannot be used.";
      setNewScreenError(msg);
      notify(msg);
      return;
    }
    if (project.screens.some((s) => s.id === id)) {
      const msg = `A screen named "${title}" already exists. Choose a unique screen name.`;
      setNewScreenError(msg);
      notify(msg);
      return;
    }
    setNewScreenError('');
    const updated: AppProject = {
      ...project,
      screens: [
        ...project.screens,
        {
          id,
          title,
          icon: 'layers',
          kind: 'tab',
          locked: false,
          blocks: [
            {
              id: `blk-${Math.random().toString(36).slice(2, 8)}`,
              type: 'header',
              title,
              data_binding: 'custom',
              style_preset: 'minimal',
              accent: '',
              visible: true,
              locked: false,
              action: { type: 'none', target: '' }
            }
          ]
        }
      ],
      bottom_tabs:
        project.bottom_tabs.length < 5
          ? [...project.bottom_tabs, { screen_id: id, label: title, icon: 'layers' }]
          : project.bottom_tabs
    };
    onUpdateProject(updated, `Added screen ${title}`);
    onSelectScreen(id);
    setNewScreenTitle('');
    setAddingScreen(false);
  };

  const runBYOKHelper = async () => {
    if (!aiPrompt.trim() || aiBusy) return;
    const reqId = `ai-${Date.now().toString(36)}`;
    activeAIReqId.current = reqId;
    setAiBusy(true);
    try {
      const res = await desktopAPI.runAIChat({
        request_id: reqId,
        slug: project.slug,
        screen_id: screen.id,
        provider: aiProvider,
        model: aiProvider === 'ollama' ? ollamaModel : '',
        mode: aiExecMode,
        prompt: aiPrompt.trim()
      });
      setAiLastResponse(res);
      setActivityExpanded(true);
      if (res.cancelled) {
        notify('Stopped AI request cleanly.');
      } else if (res.project) {
        await onApplyDaemonProject(res.project);
        notify(res.summary);
        setAiPrompt('');
      } else if (res.plan) {
        notify(`Prepared ${res.plan.steps.length}-step plan. Review and click Apply Plan.`);
      } else if (res.needs_configuration) {
        setKeyDrawerOpen(true);
        notify('Add an AI key or start local Ollama to run open-ended prompts.');
      }
    } catch (err) {
      notify(err instanceof Error ? err.message : 'AI Helper request failed');
    } finally {
      setAiBusy(false);
      activeAIReqId.current = '';
    }
  };

  const handleStopAI = async () => {
    const id = activeAIReqId.current;
    if (!id) return;
    try {
      await desktopAPI.cancelAIRequest(id);
    } catch {
      // ignore
    }
  };

  const handleApplyReviewedPlan = async () => {
    const ops = aiLastResponse?.plan?.ops;
    if (!ops || ops.length === 0 || aiBusy) return;
    setAiBusy(true);
    try {
      const res = await desktopAPI.applyAIPlan({
        slug: project.slug,
        label: aiLastResponse.plan?.summary || 'AI Plan',
        ops
      });
      setAiLastResponse(res);
      setActivityExpanded(true);
      if (res.project) {
        await onApplyDaemonProject(res.project);
      }
      notify(res.summary || 'Applied AI plan with automatic pre-edit snapshot.');
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Could not apply plan');
    } finally {
      setAiBusy(false);
    }
  };

  const handleSaveInlineKey = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!inlineKeyInput.trim()) return;
    const vaultKey = aiProvider === 'ollama' ? 'ollama_url' : aiProvider;
    try {
      await desktopAPI.setSecret(vaultKey, inlineKeyInput.trim());
      setInlineKeyInput('');
      await onRefreshSecrets();
      setKeyTestRes(null);
      notify(`Saved ${vaultKey} encrypted locally on Windows.`);
      if (aiProvider === 'ollama') {
        const disc = await desktopAPI.discoverOllamaModels().catch(() => null);
        if (disc) setOllamaInfo(disc);
      }
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Failed to save encrypted key');
    }
  };

  const handleTestInlineKey = async () => {
    setKeyTesting(true);
    try {
      const res = await desktopAPI.testAIConnection(aiProvider, aiProvider === 'ollama' ? ollamaModel : '');
      setKeyTestRes(res);
      notify(res.message);
      if (aiProvider === 'ollama' && res.models && res.models.length > 0) {
        setOllamaInfo({ url: '', reachable: res.ok, models: res.models, message: res.message });
        if (!ollamaModel) setOllamaModel(res.models[0]);
      }
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Test connection failed');
    } finally {
      setKeyTesting(false);
    }
  };

  const providerSecretKey = aiProvider === 'ollama' ? 'ollama_url' : aiProvider;
  const activeSecretEntry = (secrets?.providers || []).find((p) => p.provider === providerSecretKey);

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

      {/* 2. Floating 224px Left Visual Screens & Layers Sheet */}
      <aside className="floating-left-sheet glass-panel">
        {leftSection === 'screens' && (
          <>
            <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
              <div className="rail-header">
                <span>Screens ({project.screens.length})</span>
                <button
                  className="btn btn-ghost btn-icon-sm"
                  style={{ width: 20, height: 20 }}
                  onClick={() => setAddingScreen((v) => !v)}
                  title="Add screen"
                  aria-label="Add new screen"
                >
                  <Plus size={12} />
                </button>
              </div>

              {addingScreen && (
                <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                  <form onSubmit={handleAddScreen} style={{ display: 'flex', gap: 4 }}>
                    <input
                      className="input"
                      aria-label="New screen name"
                      aria-invalid={Boolean(newScreenError)}
                      maxLength={40}
                      style={{ height: 26, fontSize: 11.5, padding: '2px 7px' }}
                      placeholder="Screen name..."
                      value={newScreenTitle}
                      onChange={(e) => {
                        setNewScreenTitle(e.target.value);
                        if (newScreenError) setNewScreenError('');
                      }}
                      autoFocus
                    />
                    <button className="btn btn-soft btn-sm" style={{ height: 26 }} type="submit">
                      Add
                    </button>
                  </form>
                  {newScreenError && (
                    <div className="field-error-hint" role="alert" style={{ fontSize: 10.5, marginTop: 0 }}>
                      {newScreenError}
                    </div>
                  )}
                </div>
              )}

              {/* Live 2x2 Visual Mini-Screen Thumbnail Grid (reflects Primary Brand Color live!) */}
              <div className="mini-screens-grid">
                {tabScreens.slice(0, 4).map((s) => (
                  <button
                    key={s.id}
                    className={`mini-screen-card ${s.id === screen.id ? 'active' : ''}`}
                    onClick={() => {
                      onSelectScreen(s.id);
                      onSelectBlock(null);
                    }}
                  >
                    <MiniScreenThumbnail screen={s} primaryHex={primaryHex} dark={phoneDark} studioDark={studioDark} />
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '0 2px' }}>
                      <span style={{ fontSize: 10.5, fontWeight: s.id === screen.id ? 600 : 500, color: 'var(--text)' }}>
                        {s.title}
                      </span>
                      {s.locked && <Lock size={9} color="var(--warn)" />}
                    </div>
                  </button>
                ))}
              </div>

              {/* Any extra tab screens + detail pages in clean compact chips */}
              {(tabScreens.length > 4 || detailScreens.length > 0) && (
                <div style={{ display: 'flex', flexWrap: 'wrap', gap: 4 }}>
                  {[...tabScreens.slice(4), ...detailScreens].map((s) => {
                    const isActive = s.id === screen.id;
                    return (
                      <button
                        key={s.id}
                        className="btn btn-sm"
                        style={{
                          height: 24,
                          padding: '0 9px',
                          fontSize: 10.5,
                          ...(isActive
                            ? {
                                background: 'var(--accent-soft)',
                                borderColor: 'var(--accent)',
                                color: 'var(--accent-text)',
                                boxShadow: '0 0 0 1px var(--accent-soft)',
                                fontWeight: 600
                              }
                            : {})
                        }}
                        onClick={() => {
                          onSelectScreen(s.id);
                          onSelectBlock(null);
                        }}
                      >
                        {s.title}
                      </button>
                    );
                  })}
                </div>
              )}
            </div>

            <div style={{ height: 1, background: 'var(--glass-border)' }} />

            {/* Flat Blocks List on Current Screen */}
            <div style={{ flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column', gap: 7 }}>
              <div className="rail-header">
                <span>Blocks · {screen.title}</span>
                <button
                  className="btn btn-ghost btn-icon-sm"
                  style={{ width: 20, height: 20 }}
                  onClick={toggleScreenLock}
                  title={screen.locked ? 'Unlock screen for AI' : 'AI-Lock this screen'}
                  aria-label={screen.locked ? `Unlock ${screen.title} screen` : `AI-Lock ${screen.title} screen`}
                >
                  {screen.locked ? <Lock size={11} color="var(--warn)" /> : <Unlock size={11} />}
                </button>
              </div>

              <div className="blocks-scroll-list">
                {screen.blocks.map((blk) => (
                  <div
                    key={blk.id}
                    className={`outline-item ${selectedBlockId === blk.id ? 'active' : ''}`}
                    role="button"
                    tabIndex={0}
                    aria-pressed={selectedBlockId === blk.id}
                    onClick={() => {
                      onSelectBlock(blk.id);
                      setRightTab('design');
                    }}
                    onKeyDown={(e) => {
                      if (e.target !== e.currentTarget) return;
                      if (e.key === 'Enter' || e.key === ' ') {
                        e.preventDefault();
                        onSelectBlock(blk.id);
                        setRightTab('design');
                      }
                    }}
                  >
                    <span className="cat-dot" style={{ background: blockDotColor(blk.type, primaryHex) }} />
                    <span
                      style={{
                        flex: 1,
                        overflow: 'hidden',
                        textOverflow: 'ellipsis',
                        whiteSpace: 'nowrap',
                        opacity: blk.visible ? 1 : 0.45
                      }}
                    >
                      {blk.title}
                    </span>
                    {blk.locked && <Lock size={10} color="var(--warn)" />}
                    <button
                      className="btn btn-ghost btn-icon-sm"
                      style={{ width: 20, height: 20 }}
                      onClick={(e) => {
                        e.stopPropagation();
                        mutateScreen(
                          (blocks) => blocks.map((b) => (b.id === blk.id ? { ...b, visible: !b.visible } : b)),
                          'Toggled block visibility'
                        );
                      }}
                      title={blk.visible ? 'Hide block' : 'Show block'}
                      aria-label={blk.visible ? `Hide ${blk.title}` : `Show ${blk.title}`}
                    >
                      {blk.visible ? <Eye size={11} /> : <EyeOff size={11} />}
                    </button>
                  </div>
                ))}
              </div>

              <button
                className="btn btn-sm"
                style={{ width: '100%', marginTop: 4 }}
                onClick={() => setLeftSection('blocks')}
              >
                <Plus size={12} />
                <span>Add Block</span>
              </button>
            </div>
          </>
        )}

        {leftSection === 'blocks' && (
          <div style={{ flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column', gap: 8 }}>
            <div className="rail-header">
              <span>+ Add to {screen.title}</span>
              <button className="btn btn-ghost btn-sm" style={{ height: 22 }} onClick={() => setLeftSection('screens')}>
                Done
              </button>
            </div>
            <div className="seg-control" style={{ gridTemplateColumns: '1fr 1.15fr' }}>
              <button className={addTab === 'blocks' ? 'active' : ''} onClick={() => setAddTab('blocks')}>
                Blocks
              </button>
              <button className={addTab === 'presets' ? 'active' : ''} onClick={() => setAddTab('presets')}>
                Section Presets
              </button>
            </div>

            {addTab === 'blocks' ? (
              <>
                <input
                  className="input"
                  aria-label="Search native blocks"
                  style={{ height: 26, fontSize: 11, padding: '2px 8px' }}
                  placeholder={`Search ${blockCatalog.length} native blocks...`}
                  value={blockSearch}
                  onChange={(e) => setBlockSearch(e.target.value)}
                />
                <div style={{ display: 'flex', flexWrap: 'wrap', gap: 4 }}>
                  {(['all', 'Commerce', 'Conversion & Media', 'Content & Forms', 'Layout'] as const).map((cat) => {
                    const label =
                      cat === 'all'
                        ? `All (${blockCatalog.length})`
                        : cat === 'Conversion & Media'
                          ? 'Conversion'
                          : cat === 'Content & Forms'
                            ? 'Content'
                            : cat;
                    return (
                      <button
                        key={cat}
                        type="button"
                        className={`filter-pill ${blockCategoryFilter === cat ? 'active' : ''}`}
                        style={{ height: 21, padding: '0 7px', fontSize: 10 }}
                        onClick={() => setBlockCategoryFilter(cat)}
                      >
                        {label}
                      </button>
                    );
                  })}
                </div>
                <div className="blocks-scroll-list" style={{ gap: 6 }}>
                  {blockCatalog
                    .filter((item) => {
                      if (blockCategoryFilter !== 'all' && item.category !== blockCategoryFilter) return false;
                      if (blockSearch.trim()) {
                        const q = blockSearch.toLowerCase();
                        return (
                          item.label.toLowerCase().includes(q) ||
                          item.description.toLowerCase().includes(q) ||
                          item.type.toLowerCase().includes(q)
                        );
                      }
                      return true;
                    })
                    .map((item) => (
                      <button
                        key={item.type}
                        className="glass-card"
                        style={{
                          padding: '8px 9px',
                          borderRadius: 11,
                          textAlign: 'left',
                          cursor: 'pointer',
                          display: 'flex',
                          flexDirection: 'column',
                          gap: 2
                        }}
                        onClick={() => addBlockFromCatalog(item)}
                      >
                        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 4 }}>
                          <span style={{ fontWeight: 600, fontSize: 11.5, color: 'var(--text)' }}>+ {item.label}</span>
                          <span className="cat-dot" style={{ background: blockDotColor(item.type, primaryHex) }} />
                        </div>
                        <div style={{ fontSize: 10, color: 'var(--text-soft)', lineHeight: 1.35 }}>{item.description}</div>
                      </button>
                    ))}
                </div>
              </>
            ) : (
              <div className="blocks-scroll-list" style={{ gap: 7 }}>
                {sectionPresets.map((preset) => (
                  <button
                    key={preset.id}
                    className="glass-card"
                    style={{
                      padding: '10px 10px',
                      borderRadius: 11,
                      textAlign: 'left',
                      cursor: 'pointer',
                      display: 'flex',
                      flexDirection: 'column',
                      gap: 4
                    }}
                    onClick={() => addSectionPreset(preset)}
                  >
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                      <span style={{ fontWeight: 600, fontSize: 12, color: 'var(--text)' }}>{preset.name}</span>
                      <span className="badge badge-accent" style={{ fontSize: 9.5, padding: '1px 6px' }}>
                        {preset.blocks.length} {preset.blocks.length === 1 ? 'block' : 'blocks'}
                      </span>
                    </div>
                    <div style={{ fontSize: 10.5, color: 'var(--text-soft)', lineHeight: 1.35 }}>{preset.description}</div>
                    <div style={{ fontSize: 9.5, color: 'var(--accent-text)', fontWeight: 600 }}>{preset.category} · 1-click insert</div>
                  </button>
                ))}
              </div>
            )}
          </div>
        )}

        {leftSection === 'tabs' && (
          <div style={{ flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column', gap: 8 }}>
            <div className="rail-header">
              <span>Bottom Tab Bar</span>
            </div>
            <div>
              <span className="field-label" id="tab-bar-style-label" style={{ fontSize: 10.5 }}>Tab Bar Style</span>
              <div className="seg-control" role="group" aria-labelledby="tab-bar-style-label" style={{ gridTemplateColumns: '1fr 1fr 1fr' }}>
                {(
                  [
                    { id: 'standard', label: 'Standard' },
                    { id: 'floating_pill', label: 'Pill' },
                    { id: 'top_line', label: 'Top Line' }
                  ] as const
                ).map((st) => {
                  const activeStyle = project.theme.tab_bar_style || 'standard';
                  return (
                    <button
                      key={st.id}
                      type="button"
                      className={activeStyle === st.id ? 'active' : ''}
                      style={{ fontSize: 10.5, height: 24 }}
                      onClick={() =>
                        onUpdateProject(
                          { ...project, theme: { ...project.theme, tab_bar_style: st.id } },
                          `Set tab bar style to ${st.label}`
                        )
                      }
                    >
                      {st.label}
                    </button>
                  );
                })}
              </div>
            </div>
            <div className="blocks-scroll-list" style={{ gap: 7 }}>
              {project.bottom_tabs.map((t, idx) => (
                <div key={t.screen_id} className="glass-card" style={{ padding: 8, borderRadius: 11, display: 'flex', flexDirection: 'column', gap: 4 }}>
                  <input
                    className="input"
                    aria-label={`Tab label for ${t.screen_id}`}
                    maxLength={24}
                    style={{ height: 27, fontSize: 12 }}
                    value={t.label}
                    onChange={(e) => {
                      const label = e.target.value.slice(0, 24);
                      onUpdateProject(
                        {
                          ...project,
                          bottom_tabs: project.bottom_tabs.map((bt, i) => (i === idx ? { ...bt, label } : bt))
                        },
                        'Renamed bottom tab'
                      );
                    }}
                  />
                  <span className="mono" style={{ fontSize: 10, color: 'var(--text-soft)' }}>
                    → {t.screen_id}
                  </span>
                </div>
              ))}
            </div>
          </div>
        )}

        {leftSection === 'backups' && (
          <div style={{ flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column', gap: 8 }}>
            <div className="rail-header">
              <span>Backups ({snapshots.length})</span>
            </div>
            <form
              onSubmit={(e) => {
                e.preventDefault();
                const lbl = snapshotLabel.trim() || `Checkpoint (${screen.title})`;
                setSnapshotLabel('');
                void onCreateSnapshot(lbl).catch(() => {});
              }}
              style={{ display: 'flex', flexDirection: 'column', gap: 5 }}
            >
              <input
                className="input"
                aria-label="Snapshot label"
                maxLength={80}
                style={{ height: 27, fontSize: 11.5 }}
                placeholder="Snapshot label (optional)..."
                value={snapshotLabel}
                onChange={(e) => setSnapshotLabel(e.target.value)}
              />
              <button className="btn btn-soft btn-sm" type="submit">
                <Plus size={12} />
                <span>Create Manual Snapshot</span>
              </button>
            </form>
            <div className="blocks-scroll-list" style={{ gap: 7 }}>
              {snapshots.length === 0 ? (
                <div style={{ fontSize: 11.5, color: 'var(--text-soft)', textAlign: 'center', padding: 12 }}>
                  No snapshots yet. Every AI edit and manual checkpoint saves a restorable backup here.
                </div>
              ) : (
                snapshots.map((snap) => (
                  <div key={snap.id} className="glass-card" style={{ padding: 9, borderRadius: 11, display: 'flex', flexDirection: 'column', gap: 6 }}>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 4 }}>
                      <span style={{ fontWeight: 600, fontSize: 11.5, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                        {snap.label}
                      </span>
                      <span className={`badge ${snap.auto ? '' : 'badge-accent'}`} style={{ fontSize: 9, padding: '1px 5px', flexShrink: 0 }}>
                        {snap.auto ? 'Auto' : 'Manual'}
                      </span>
                    </div>
                    <div style={{ fontSize: 10, color: 'var(--text-soft)' }}>
                      {snap.created_at.slice(0, 19).replace('T', ' ')}
                    </div>
                    <div style={{ display: 'flex', gap: 5 }}>
                      <button
                        className="btn btn-sm"
                        style={{ flex: 1, height: 24, fontSize: 11 }}
                        onClick={() => void onRestoreSnapshot(snap.id).catch(() => {})}
                      >
                        <RotateCcw size={10} />
                        <span>Restore</span>
                      </button>
                      <button
                        className="btn btn-ghost btn-icon-sm"
                        style={{ color: 'var(--danger)' }}
                        onClick={() => void onDeleteSnapshot(snap.id).catch(() => {})}
                        title="Delete snapshot"
                        aria-label={`Delete snapshot ${snap.label}`}
                      >
                        <Trash2 size={11} />
                      </button>
                    </div>
                  </div>
                ))
              )}
            </div>
          </div>
        )}
      </aside>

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
            selectedBlock ? (
              <>
                {/* Clear Beginner Context Header + Quick Block Action Bar */}
                <div className="inspector-section">
                  <button
                    className="btn btn-ghost btn-sm"
                    style={{ width: 'fit-content', padding: '0 4px', height: 22, fontSize: 11, color: 'var(--accent-text)' }}
                    onClick={() => onSelectBlock(null)}
                  >
                    <ArrowLeft size={11} />
                    <span>App Theme</span>
                  </button>

                  <div>
                    <div style={{ fontWeight: 600, fontSize: 13 }}>Editing: {selectedBlock.title}</div>
                    <div className="mono" style={{ fontSize: 10.5, color: 'var(--text-soft)' }}>
                      {selectedBlock.type}
                    </div>
                  </div>

                  <div className="block-action-strip">
                    <button
                      className="btn btn-ghost btn-icon-sm"
                      onClick={() => moveBlock(selectedBlock.id, -1)}
                      disabled={selectedIdx <= 0}
                      title="Move up"
                      aria-label="Move block up"
                    >
                      <ArrowUp size={12} />
                    </button>
                    <button
                      className="btn btn-ghost btn-icon-sm"
                      onClick={() => moveBlock(selectedBlock.id, 1)}
                      disabled={selectedIdx >= screen.blocks.length - 1}
                      title="Move down"
                      aria-label="Move block down"
                    >
                      <ArrowDown size={12} />
                    </button>
                    <button
                      className="btn btn-ghost btn-icon-sm"
                      onClick={() => duplicateBlock(selectedBlock.id)}
                      title="Duplicate block"
                      aria-label="Duplicate block"
                    >
                      <Copy size={12} />
                    </button>
                    <button
                      className="btn btn-ghost btn-icon-sm"
                      onClick={() => updateSelectedBlock({ locked: !selectedBlock.locked })}
                      title={selectedBlock.locked ? 'Unlock for AI' : 'AI-Lock block'}
                      aria-label={selectedBlock.locked ? 'Unlock block for AI' : 'AI-Lock block'}
                    >
                      {selectedBlock.locked ? <Lock size={12} color="var(--warn)" /> : <Unlock size={12} />}
                    </button>
                    <button
                      className="btn btn-ghost btn-icon-sm"
                      style={{ marginLeft: 'auto', color: 'var(--danger)' }}
                      onClick={() => deleteBlock(selectedBlock.id)}
                      title="Delete block"
                      aria-label="Delete block"
                    >
                      <Trash2 size={12} />
                    </button>
                  </div>
                </div>

                {/* CONTENT */}
                <div className="inspector-section">
                  <div className="micro-heading">Content</div>
                  <div>
                    <label className="field-label" htmlFor="block-heading-input">Heading</label>
                    <input
                      id="block-heading-input"
                      className="input"
                      maxLength={120}
                      value={selectedBlock.title}
                      onChange={(e) => updateSelectedBlock({ title: e.target.value.slice(0, 120) })}
                    />
                  </div>
                  <div>
                    <label className="field-label" htmlFor="block-source-select">Data Source</label>
                    <StudioSelect
                      id="block-source-select"
                      ariaLabel="Block data source"
                      value={selectedBlock.data_binding}
                      onChange={(v) => updateSelectedBlock({ data_binding: v })}
                      options={[
                        { value: 'custom', label: 'Custom Static Content' },
                        { value: 'woo:featured', label: 'WooCommerce: Featured' },
                        { value: 'woo:newest', label: 'WooCommerce: Newest' },
                        { value: 'woo:on_sale', label: 'WooCommerce: On Sale' },
                        { value: 'woo:recent_viewed', label: 'WooCommerce: Recently Viewed' },
                        { value: 'woo:all', label: 'WooCommerce: All Products' },
                        { value: 'woo:categories', label: 'WooCommerce: Categories' },
                        { value: 'woo:cart', label: 'WooCommerce: Live Cart' },
                        { value: 'wp:latest_posts', label: 'WordPress: Latest Posts' },
                        { value: 'wp:account', label: 'WordPress: Account' }
                      ]}
                    />
                  </div>
                  {selectedBlock.type === 'cart_summary' && (
                    <div>
                      <label className="field-label" htmlFor="free-shipping-threshold-input">Free Shipping Goal ($)</label>
                      <input
                        id="free-shipping-threshold-input"
                        className="input mono"
                        type="number"
                        min={0}
                        max={10000}
                        value={Number(selectedBlock.props?.free_shipping_threshold ?? project.publish.free_shipping_threshold ?? 75)}
                        onChange={(e) => {
                          const val = Math.max(0, Number(e.target.value) || 0);
                          updateSelectedBlock({
                            props: { ...(selectedBlock.props || {}), free_shipping_threshold: val }
                          });
                        }}
                      />
                    </div>
                  )}
                  {selectedBlock.type === 'spacer_divider' && (
                    <>
                      <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr' }}>
                        {(['sm', 'md', 'lg'] as const).map((sz) => (
                          <button
                            key={sz}
                            type="button"
                            className={(selectedBlock.props?.size || 'md') === sz ? 'active' : ''}
                            onClick={() => updateSelectedBlock({ props: { ...(selectedBlock.props || {}), size: sz } })}
                          >
                            {sz.toUpperCase()}
                          </button>
                        ))}
                      </div>
                      <div className="switch-row">
                        <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Hairline Divider</span>
                        <ToggleSwitch
                          checked={selectedBlock.props?.show_divider !== false}
                          tone="accent"
                          label="Show hairline divider"
                          onChange={(next) => updateSelectedBlock({ props: { ...(selectedBlock.props || {}), show_divider: next } })}
                        />
                      </div>
                    </>
                  )}
                  {selectedBlock.type === 'promo_banner_grid' && (
                    <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
                      {(['1-up', '2-up'] as const).map((lay) => (
                        <button
                          key={lay}
                          type="button"
                          className={(selectedBlock.props?.layout || '2-up') === lay ? 'active' : ''}
                          onClick={() => updateSelectedBlock({ props: { ...(selectedBlock.props || {}), layout: lay } })}
                        >
                          {lay}
                        </button>
                      ))}
                    </div>
                  )}
                  {selectedBlock.type === 'post_detail' && (
                    <div className="switch-row">
                      <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Listen to Article (TTS)</span>
                      <ToggleSwitch
                        checked={Boolean(selectedBlock.props?.enable_tts ?? project.publish.enable_tts)}
                        tone="accent"
                        label="Listen to Article TTS"
                        onChange={(next) => {
                          const updated: AppProject = {
                            ...project,
                            publish: { ...project.publish, enable_tts: next },
                            screens: project.screens.map((s) =>
                              s.id === screen.id
                                ? {
                                    ...s,
                                    blocks: s.blocks.map((b) =>
                                      b.id === selectedBlock.id ? { ...b, props: { ...(b.props || {}), enable_tts: next } } : b
                                    )
                                  }
                                : s
                            )
                          };
                          onUpdateProject(updated, next ? 'Enabled Article TTS' : 'Disabled Article TTS');
                        }}
                      />
                    </div>
                  )}
                  {selectedBlock.type === 'search_bar' && (
                    <div className="switch-row">
                      <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Barcode / SKU Scanner</span>
                      <ToggleSwitch
                        checked={Boolean(selectedBlock.props?.enable_barcode ?? project.publish.enable_barcode)}
                        tone="accent"
                        label="Barcode SKU Scanner"
                        onChange={(next) => {
                          const updated: AppProject = {
                            ...project,
                            publish: { ...project.publish, enable_barcode: next },
                            screens: project.screens.map((s) =>
                              s.id === screen.id
                                ? {
                                    ...s,
                                    blocks: s.blocks.map((b) =>
                                      b.id === selectedBlock.id ? { ...b, props: { ...(b.props || {}), enable_barcode: next } } : b
                                    )
                                  }
                                : s
                            )
                          };
                          onUpdateProject(updated, next ? 'Enabled Barcode Scan' : 'Disabled Barcode Scan');
                        }}
                      />
                    </div>
                  )}
                  {selectedBlock.type === 'profile_card' && (
                    <div className="switch-row">
                      <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Biometric Unlock</span>
                      <ToggleSwitch
                        checked={Boolean(selectedBlock.props?.enable_biometric ?? project.publish.enable_biometric)}
                        tone="accent"
                        label="Biometric Unlock"
                        onChange={(next) => {
                          const updated: AppProject = {
                            ...project,
                            publish: { ...project.publish, enable_biometric: next },
                            screens: project.screens.map((s) =>
                              s.id === screen.id
                                ? {
                                    ...s,
                                    blocks: s.blocks.map((b) =>
                                      b.id === selectedBlock.id ? { ...b, props: { ...(b.props || {}), enable_biometric: next } } : b
                                    )
                                  }
                                : s
                            )
                          };
                          onUpdateProject(updated, next ? 'Enabled Biometric Lock' : 'Disabled Biometric Lock');
                        }}
                      />
                    </div>
                  )}
                  <BlockContentEditors
                    block={selectedBlock}
                    screens={project.screens}
                    onPatchProps={(patch) =>
                      updateSelectedBlock({
                        props: { ...(selectedBlock.props || {}), ...patch }
                      })
                    }
                    onPatchBlock={(patch) => updateSelectedBlock(patch)}
                  />
                </div>
                <div className="inspector-section">
                  <div className="micro-heading">Style</div>
                  <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
                    {['minimal', 'editorial', 'compact', 'elevated'].map((preset) => (
                      <button
                        key={preset}
                        className={selectedBlock.style_preset === preset ? 'active' : ''}
                        style={{ textTransform: 'capitalize' }}
                        onClick={() => updateSelectedBlock({ style_preset: preset })}
                      >
                        {preset}
                      </button>
                    ))}
                  </div>
                  <div>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 6 }}>
                      <span className="field-label" style={{ marginBottom: 0 }}>Accent</span>
                      <span className="hex-readout mono">{selectedBlock.accent || 'Inherit'}</span>
                    </div>
                    <div className="swatch-row">
                      <button
                        className="btn btn-sm"
                        style={{ height: 22, padding: '0 7px', fontSize: 10.5 }}
                        onClick={() => updateSelectedBlock({ accent: '' })}
                      >
                        Auto
                      </button>
                      {BRAND_SWATCHES.slice(0, 5).map((hex) => (
                        <button
                          key={hex}
                          className={`swatch ${selectedBlock.accent === hex ? 'active' : ''}`}
                          style={{ background: hex }}
                          onClick={() => updateSelectedBlock({ accent: hex })}
                          title={hex}
                          aria-label={`Select block accent ${hex}`}
                        />
                      ))}
                    </div>
                  </div>
                </div>

                {/* TAP ACTION */}
                <div className="inspector-section">
                  <div className="micro-heading">Tap Action</div>
                  <StudioSelect
                    ariaLabel="Tap action type"
                    value={selectedBlock.action?.type || 'none'}
                    onChange={(t) =>
                      updateSelectedBlock({
                        action: { type: t, target: selectedBlock.action?.target || '' }
                      })
                    }
                    options={[
                      { value: 'none', label: 'Do Nothing' },
                      { value: 'open_screen', label: 'Open Screen' },
                      { value: 'open_product', label: 'Open Product Detail' },
                      { value: 'open_post', label: 'Open Article Detail' },
                      { value: 'add_to_cart', label: 'Add to Cart' },
                      { value: 'open_url', label: 'Open Checkout / URL' },
                      { value: 'submit_form', label: 'Submit Form' }
                    ]}
                  />
                  {selectedBlock.action?.type === 'open_screen' && (
                    <StudioSelect
                      ariaLabel="Target screen"
                      value={selectedBlock.action.target}
                      onChange={(tgt) =>
                        updateSelectedBlock({ action: { ...selectedBlock.action, target: tgt } })
                      }
                      options={project.screens.map((s) => ({ value: s.id, label: `→ ${s.title}` }))}
                    />
                  )}
                  {(selectedBlock.action?.type === 'open_product' ||
                    selectedBlock.action?.type === 'open_post' ||
                    selectedBlock.action?.type === 'add_to_cart') && (
                    <div>
                      <label className="field-label" htmlFor="block-action-target-id" style={{ fontSize: 10.5 }}>
                        {selectedBlock.action.type === 'open_post' ? 'WordPress Post ID (optional)' : 'WooCommerce Product ID (optional)'}
                      </label>
                      <input
                        id="block-action-target-id"
                        className="input mono"
                        placeholder={
                          selectedBlock.action.type === 'open_post'
                            ? 'Numeric post ID (blank opens News tab)'
                            : 'Numeric product ID (blank opens Shop tab)'
                        }
                        value={selectedBlock.action.target}
                        onChange={(e) =>
                          updateSelectedBlock({
                            action: { ...selectedBlock.action, target: e.target.value.replace(/[^0-9]/g, '').slice(0, 12) }
                          })
                        }
                      />
                    </div>
                  )}
                  {selectedBlock.action?.type === 'open_url' && (
                    <input
                      className="input"
                      aria-label="Target URL"
                      placeholder="/checkout or https://..."
                      value={selectedBlock.action.target}
                      onChange={(e) =>
                        updateSelectedBlock({
                          action: { ...selectedBlock.action, target: e.target.value }
                        })
                      }
                    />
                  )}
                </div>

                {/* Collapsed Advanced Drawer */}
                <div>
                  <button
                    className="btn btn-ghost btn-sm"
                    style={{ width: '100%', justifyContent: 'space-between', padding: '0 4px' }}
                    onClick={() => setAdvancedOpen((v) => !v)}
                  >
                    <span className="micro-heading">Advanced / Code</span>
                    {advancedOpen ? <ChevronDown size={13} /> : <ChevronRight size={13} />}
                  </button>
                  {advancedOpen && (
                    <div style={{ display: 'flex', flexDirection: 'column', gap: 10, marginTop: 10 }}>
                      <div className="switch-row">
                        <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Lock Block</span>
                        <ToggleSwitch
                          checked={selectedBlock.locked}
                          tone="accent"
                          label="Lock Block"
                          onChange={(next) => updateSelectedBlock({ locked: next })}
                        />
                      </div>
                      {selectedBlock.type !== 'rich_text' &&
                        selectedBlock.type !== 'hero_slider' &&
                        selectedBlock.type !== 'cta_banner' &&
                        selectedBlock.type !== 'video_spotlight' &&
                        selectedBlock.type !== 'contact_form' &&
                        selectedBlock.type !== 'flash_sale_countdown' &&
                        selectedBlock.type !== 'header' && (
                          <div>
                            <label className="field-label" htmlFor="block-subtitle-textarea">Subtitle</label>
                            <textarea
                              id="block-subtitle-textarea"
                              className="textarea"
                              rows={2}
                              value={(selectedBlock.props?.subtitle as string) || ''}
                              onChange={(e) =>
                                updateSelectedBlock({
                                  props: {
                                    ...(selectedBlock.props || {}),
                                    subtitle: e.target.value
                                  }
                                })
                              }
                            />
                          </div>
                        )}
                    </div>
                  )}
                </div>
              </>
            ) : (
              /* App Theme & Brand Inspector */
              <>
                <div className="inspector-section">
                  <div className="micro-heading">Identity</div>
                  <div>
                    <label className="field-label" htmlFor="design-app-name-input">App Name</label>
                    <input
                      id="design-app-name-input"
                      className="input"
                      maxLength={80}
                      value={project.name}
                      onChange={(e) => onUpdateProject(applyAppRename(project, e.target.value), 'Updated app name')}
                    />
                  </div>
                </div>

                <div className="inspector-section">
                  <div className="micro-heading">Style</div>
                  <div>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 7 }}>
                      <span className="field-label" style={{ marginBottom: 0 }}>Primary Brand Color</span>
                      <span className="hex-readout mono">{project.theme.primary_hex.toUpperCase()}</span>
                    </div>
                    <div className="swatch-row">
                      {BRAND_SWATCHES.map((hex) => (
                        <button
                          key={hex}
                          className={`swatch ${project.theme.primary_hex.toLowerCase() === hex.toLowerCase() ? 'active' : ''}`}
                          style={{ background: hex }}
                          title={hex}
                          aria-label={`Select primary brand color ${hex}`}
                          onClick={() =>
                            onUpdateProject(
                              {
                                ...project,
                                theme: { ...project.theme, primary_hex: hex },
                                publish: { ...project.publish, icon_accent_hex: hex }
                              },
                              'Changed brand color'
                            )
                          }
                        />
                      ))}
                    </div>
                  </div>

                  <div>
                    <label className="field-label" htmlFor="design-typography-select">Typography</label>
                    <StudioSelect
                      id="design-typography-select"
                      ariaLabel="Typography"
                      value={project.theme.font_preset}
                      onChange={(v) =>
                        onUpdateProject({ ...project, theme: { ...project.theme, font_preset: v } }, 'Changed typography')
                      }
                      options={[
                        { value: 'Inter Clean', label: 'Inter Clean (Swiss Modern)' },
                        { value: 'Editorial Serif', label: 'Editorial Serif (Boutique)' },
                        { value: 'Geometric Sans', label: 'Geometric Sans (Retail)' }
                      ]}
                    />
                  </div>

                  <div>
                    <span className="field-label" id="design-radius-label">Card Radius</span>
                    <div className="seg-control" role="group" aria-labelledby="design-radius-label" style={{ gridTemplateColumns: '1fr 1fr 1fr' }}>
                      {[
                        { id: 'sharp', label: 'Sharp' },
                        { id: 'soft', label: 'Soft' },
                        { id: 'pill', label: 'Pill' }
                      ].map((r) => (
                        <button
                          key={r.id}
                          className={project.theme.radius === r.id ? 'active' : ''}
                          onClick={() =>
                            onUpdateProject({ ...project, theme: { ...project.theme, radius: r.id } }, 'Updated corners')
                          }
                        >
                          {r.label}
                        </button>
                      ))}
                    </div>
                  </div>
                </div>

                <div className="inspector-section">
                  <div className="micro-heading">Floating Support Button</div>
                  <div>
                    <label className="field-label" htmlFor="design-support-wa-input">WhatsApp Number</label>
                    <input
                      id="design-support-wa-input"
                      className="input mono"
                      maxLength={24}
                      aria-invalid={waInvalid}
                      placeholder="e.g. +1 555 123 4567"
                      value={waDraft}
                      onChange={(e) => {
                        const next = e.target.value.slice(0, 24);
                        setWaDraft(next);
                        if (isValidSupportPhone(next)) {
                          onUpdateProject(
                            { ...project, publish: { ...project.publish, support_whatsapp: next.trim() } },
                            'Updated Support WhatsApp'
                          );
                        } else if (project.publish.support_whatsapp) {
                          onUpdateProject(
                            { ...project, publish: { ...project.publish, support_whatsapp: '' } },
                            'Cleared invalid Support WhatsApp'
                          );
                        }
                      }}
                    />
                    {waInvalid && (
                      <div className="field-error-hint">
                        Enter a valid phone number (7–20 digits, +, spaces, hyphens, or parentheses only).
                      </div>
                    )}
                  </div>
                  <div>
                    <label className="field-label" htmlFor="design-support-phone-input">Support Phone (tel:)</label>
                    <input
                      id="design-support-phone-input"
                      className="input mono"
                      maxLength={24}
                      aria-invalid={phoneInvalid}
                      placeholder="e.g. +1 555 987 6543"
                      value={phoneDraft}
                      onChange={(e) => {
                        const next = e.target.value.slice(0, 24);
                        setPhoneDraft(next);
                        if (isValidSupportPhone(next)) {
                          onUpdateProject(
                            { ...project, publish: { ...project.publish, support_phone: next.trim() } },
                            'Updated Support Phone'
                          );
                        } else if (project.publish.support_phone) {
                          onUpdateProject(
                            { ...project, publish: { ...project.publish, support_phone: '' } },
                            'Cleared invalid Support Phone'
                          );
                        }
                      }}
                    />
                    {phoneInvalid && (
                      <div className="field-error-hint">
                        Enter a valid phone number (7–20 digits, +, spaces, hyphens, or parentheses only).
                      </div>
                    )}
                  </div>
                  <div>
                    <label className="field-label" htmlFor="design-support-email-input">Support Email (mailto:)</label>
                    <input
                      id="design-support-email-input"
                      className="input"
                      type="email"
                      maxLength={120}
                      aria-invalid={emailInvalid}
                      placeholder="support@yourstore.com"
                      value={emailDraft}
                      onChange={(e) => {
                        const next = e.target.value.slice(0, 120);
                        setEmailDraft(next);
                        if (isValidSupportEmail(next)) {
                          onUpdateProject(
                            { ...project, publish: { ...project.publish, support_email: next.trim() } },
                            'Updated Support Email'
                          );
                        } else if (project.publish.support_email) {
                          onUpdateProject(
                            { ...project, publish: { ...project.publish, support_email: '' } },
                            'Cleared invalid Support Email'
                          );
                        }
                      }}
                    />
                    {emailInvalid && (
                      <div className="field-error-hint">
                        Enter a valid email address (e.g. support@yourstore.com).
                      </div>
                    )}
                  </div>
                </div>

                <div className="inspector-section">
                  <div className="micro-heading">Safety</div>
                  <div className="switch-row">
                    <div>
                      <div style={{ fontSize: 12.5, fontWeight: 500, display: 'flex', alignItems: 'center', gap: 6 }}>
                        <Lock size={12} color={project.locked ? 'var(--accent)' : 'var(--text-soft)'} />
                        <span>{project.locked ? 'AI Lock: On' : 'AI Lock: Off'}</span>
                      </div>
                      <div style={{ fontSize: 11, color: 'var(--text-soft)', marginTop: 2 }}>
                        {project.locked ? 'Protected from AI edits' : 'AI agents can edit'}
                      </div>
                    </div>
                    <ToggleSwitch
                      checked={project.locked}
                      tone="accent"
                      label="App AI Lock"
                      onChange={(next) =>
                        onUpdateProject({ ...project, locked: next }, next ? 'AI-Locked app' : 'Unlocked app')
                      }
                    />
                  </div>
                </div>
              </>
            )
          ) : (
            /* AI Helper Tab (Built-In BYOK Engine + External MCP) */
            <>
              <div className="pill-toggle">
                <button className={aiMode === 'byok' ? 'active' : ''} onClick={() => setAiMode('byok')}>
                  Built-in AI
                </button>
                <button className={aiMode === 'mcp' ? 'active' : ''} onClick={() => setAiMode('mcp')}>
                  External AI Tools
                </button>
              </div>

              {aiMode === 'mcp' ? (
                <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
                  <div className="micro-heading">Connect External AI Editors</div>
                  <p style={{ fontSize: 12, color: 'var(--text-muted)' }}>
                    Connect Antigravity, Claude Code, Cursor, VS Code, Windsurf, or Codex to <code>{project.slug}</code>.
                  </p>
                  <pre className="terminal-card mono">{`{
  "command": "slpress2app",
  "args": ["mcp"]
}`}</pre>
                  <button
                    className="btn btn-sm"
                    onClick={() => {
                      void navigator.clipboard.writeText(
                        JSON.stringify(
                          { mcpServers: { 'sleeklocal-press2app': { command: 'slpress2app', args: ['mcp'] } } },
                          null,
                          2
                        )
                      );
                      notify('Copied MCP JSON config.');
                    }}
                  >
                    <Copy size={12} />
                    <span>Copy MCP Config</span>
                  </button>
                  <div className="glass-card" style={{ padding: 10, borderRadius: 11, display: 'flex', flexDirection: 'column', gap: 5, fontSize: 11.5 }}>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 6, fontWeight: 600 }}>
                      <ShieldCheck size={13} color="var(--ok)" />
                      <span>Active Guardrails</span>
                    </div>
                    <div style={{ color: 'var(--text-muted)' }}>App AI Lock: <strong style={{ color: 'var(--text)' }}>{project.locked ? 'ON' : 'Off'}</strong></div>
                    <div style={{ color: 'var(--text-muted)' }}>Screen ({screen.title}): <strong style={{ color: 'var(--text)' }}>{screen.locked ? 'Locked' : 'Unlocked'}</strong></div>
                    <div style={{ color: 'var(--text-muted)' }}>Secrets: <strong style={{ color: 'var(--ok)' }}>Redacted («hidden»)</strong></div>
                  </div>
                </div>
              ) : (
                <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
                  {/* Provider Dropdown + Inline Configure Key (DPAPI) toggle */}
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                      <span className="micro-heading">Provider</span>
                      <button
                        className="btn btn-ghost btn-sm"
                        style={{ height: 21, padding: '0 6px', fontSize: 10.5, color: 'var(--accent-text)' }}
                        onClick={() => setKeyDrawerOpen((v) => !v)}
                      >
                        <KeyRound size={11} />
                        <span>API Key</span>
                      </button>
                    </div>
                    <StudioSelect
                      value={aiProvider}
                      onChange={(v) => {
                        setAiProvider(v as 'gemini' | 'openai' | 'anthropic' | 'ollama');
                        setKeyTestRes(null);
                      }}
                      options={[
                        { value: 'gemini', label: 'Google Gemini (gemini-2.5-flash)' },
                        { value: 'openai', label: 'OpenAI (gpt-4o-mini)' },
                        { value: 'anthropic', label: 'Anthropic (claude-sonnet-4-5)' },
                        { value: 'ollama', label: 'Local Ollama (Auto-Discover)' }
                      ]}
                    />

                    {/* Live Discovered Ollama Model Picker */}
                    {aiProvider === 'ollama' && (
                      <div style={{ display: 'flex', gap: 5, alignItems: 'center' }}>
                        <div style={{ flex: 1 }}>
                          <StudioSelect
                            value={ollamaModel || ollamaInfo?.models?.[0] || 'llama3.2'}
                            onChange={setOllamaModel}
                            options={
                              ollamaInfo && ollamaInfo.models.length > 0
                                ? ollamaInfo.models.map((m) => ({ value: m, label: m }))
                                : [{ value: 'llama3.2', label: ollamaInfo?.reachable ? 'No models pulled' : 'Ollama offline (llama3.2)' }]
                            }
                          />
                        </div>
                        <button
                          className="btn btn-icon-sm"
                          title="Refresh Ollama /api/tags"
                          aria-label="Refresh Ollama models"
                          onClick={() =>
                            void desktopAPI
                              .discoverOllamaModels()
                              .then((r) => {
                                setOllamaInfo(r);
                                if (r.models[0]) setOllamaModel(r.models[0]);
                                notify(r.message || 'Checked local Ollama models.');
                              })
                              .catch(() => {})
                          }
                        >
                          <RefreshCw size={11} />
                        </button>
                      </div>
                    )}

                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', fontSize: 10.5, color: 'var(--text-soft)' }}>
                      <span>
                        Vault:{' '}
                        <strong style={{ color: activeSecretEntry?.configured || aiProvider === 'ollama' ? 'var(--ok)' : 'var(--warn)' }}>
                          {aiProvider === 'ollama'
                            ? ollamaInfo?.reachable
                              ? `Online (${ollamaInfo.models.length} models)`
                              : 'Local 127.0.0.1:11434'
                            : activeSecretEntry?.configured
                              ? `Key Saved (Encrypted) (${activeSecretEntry.masked})`
                              : 'Not configured'}
                        </strong>
                      </span>
                      {(project.locked || screen.locked) && (
                        <span className="badge badge-warn" style={{ fontSize: 9.5, padding: '1px 5px' }}>
                          <Lock size={9} /> Locked
                        </span>
                      )}
                    </div>
                  </div>

                  {/* Inline DPAPI Key Configuration Drawer */}
                  {keyDrawerOpen && (
                    <form
                      onSubmit={(e) => void handleSaveInlineKey(e)}
                      className="glass-card"
                      style={{ padding: 9, borderRadius: 11, display: 'flex', flexDirection: 'column', gap: 6 }}
                    >
                      <input
                        className="input"
                        type={aiProvider === 'ollama' ? 'text' : 'password'}
                        style={{ height: 27, fontSize: 11.5 }}
                        placeholder={
                          aiProvider === 'ollama'
                            ? 'http://127.0.0.1:11434'
                            : `Paste ${aiProvider} API key (encrypted on this PC)...`
                        }
                        value={inlineKeyInput}
                        onChange={(e) => setInlineKeyInput(e.target.value)}
                      />
                      <div style={{ display: 'flex', gap: 5 }}>
                        <button className="btn btn-soft btn-sm" style={{ flex: 1, height: 25 }} type="submit" disabled={!inlineKeyInput.trim()}>
                          Save Key
                        </button>
                        <button
                          className="btn btn-sm"
                          style={{ height: 25 }}
                          type="button"
                          disabled={keyTesting}
                          onClick={() => void handleTestInlineKey()}
                        >
                          <Zap size={10} />
                          <span>{keyTesting ? '...' : 'Test'}</span>
                        </button>
                      </div>
                      {keyTestRes && (
                        <div style={{ fontSize: 10.5, color: keyTestRes.ok ? 'var(--ok)' : 'var(--warn)' }}>
                          {keyTestRes.message}
                        </div>
                      )}
                    </form>
                  )}

                  {/* Clean Plan | Build Segmented Mode Toggle */}
                  <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
                    <button className={aiExecMode === 'plan' ? 'active' : ''} onClick={() => setAiExecMode('plan')}>
                      Plan
                    </button>
                    <button className={aiExecMode === 'build' ? 'active' : ''} onClick={() => setAiExecMode('build')}>
                      Build
                    </button>
                  </div>

                  <textarea
                    className="textarea"
                    rows={3}
                    placeholder={
                      aiExecMode === 'plan'
                        ? 'Plan edits first (0 mutations): e.g. "Add a weekend flash sale section & FAQ"...'
                        : 'Build with auto-snapshot: e.g. "Add a weekend promo banner" or "Switch to dark mode"...'
                    }
                    value={aiPrompt}
                    onChange={(e) => setAiPrompt(e.target.value)}
                  />

                  <div style={{ display: 'flex', gap: 6 }}>
                    <button
                      className="btn btn-soft btn-sm"
                      style={{ flex: 1 }}
                      onClick={() => void runBYOKHelper()}
                      disabled={!aiPrompt.trim() || aiBusy}
                    >
                      <Sparkles size={12} />
                      <span>
                        {aiBusy
                          ? aiExecMode === 'plan'
                            ? 'Planning...'
                            : 'Building...'
                          : aiExecMode === 'plan'
                            ? 'Generate Plan'
                            : 'Build (Auto-Snapshot)'}
                      </span>
                    </button>
                    {aiBusy && (
                      <button
                        className="btn btn-sm"
                        style={{ color: 'var(--danger)' }}
                        onClick={() => void handleStopAI()}
                        title="Stop AI request cleanly"
                      >
                        <Square size={11} />
                        <span>Stop</span>
                      </button>
                    )}
                  </div>

                  {/* TASKS / PLAN Card (vibra-code pattern) */}
                  {aiLastResponse?.plan && (
                    <div className="glass-card" style={{ padding: 10, borderRadius: 11, display: 'flex', flexDirection: 'column', gap: 8 }}>
                      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                        <span style={{ display: 'inline-flex', alignItems: 'center', gap: 5, fontSize: 11, fontWeight: 700, textTransform: 'uppercase', letterSpacing: '0.04em', color: 'var(--accent-text)' }}>
                          <ListChecks size={12} /> Tasks ({aiLastResponse.plan.steps.length})
                        </span>
                        <span className="badge" style={{ fontSize: 9.5 }}>0 Mutations</span>
                      </div>
                      <div style={{ fontSize: 11.5, fontWeight: 600 }}>{aiLastResponse.plan.summary}</div>
                      <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
                        {aiLastResponse.plan.steps.map((st, idx) => (
                          <div
                            key={idx}
                            style={{
                              padding: '6px 8px',
                              borderRadius: 8,
                              background: 'var(--recessed-bg)',
                              border: '1px solid var(--recessed-border)',
                              fontSize: 11
                            }}
                          >
                            <div style={{ fontWeight: 600 }}>
                              {idx + 1}. {st.action.replace(/_/g, ' ')} · <span className="mono">{st.target}</span>
                            </div>
                            <div style={{ color: 'var(--text-muted)', marginTop: 2 }}>{st.rationale}</div>
                          </div>
                        ))}
                      </div>
                      {aiLastResponse.plan.ops && aiLastResponse.plan.ops.length > 0 && (
                        <button
                          className="btn btn-soft btn-sm"
                          disabled={aiBusy}
                          onClick={() => void handleApplyReviewedPlan()}
                        >
                          <CheckCircle2 size={12} />
                          <span>Apply Plan (Auto-Snapshot)</span>
                        </button>
                      )}
                    </div>
                  )}

                  {/* Grouped Collapsible Activity Feed + Keep / Undo wired to Snapshot Restore */}
                  {aiLastResponse && aiLastResponse.changes && aiLastResponse.changes.length > 0 && (
                    <div className="glass-card" style={{ padding: 10, borderRadius: 11, display: 'flex', flexDirection: 'column', gap: 8 }}>
                      <button
                        className="btn btn-ghost btn-sm"
                        style={{ width: '100%', justifyContent: 'space-between', padding: '0 2px', height: 22 }}
                        onClick={() => setActivityExpanded((v) => !v)}
                      >
                        <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontSize: 11.5, fontWeight: 600, color: 'var(--ok)' }}>
                          <CheckCircle2 size={13} />
                          <span>
                            Applied {aiLastResponse.changes.length} {aiLastResponse.changes.length === 1 ? 'change' : 'changes'}
                          </span>
                        </span>
                        {activityExpanded ? <ChevronDown size={12} /> : <ChevronRight size={12} />}
                      </button>

                      {activityExpanded && (
                        <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                          {aiLastResponse.changes.map((ch, idx) => (
                            <div
                              key={idx}
                              style={{
                                fontSize: 11,
                                padding: '5px 7px',
                                borderRadius: 7,
                                background: 'var(--recessed-bg)',
                                color: 'var(--text-muted)'
                              }}
                            >
                              <strong style={{ color: 'var(--text)' }}>{ch.detail}</strong>{' '}
                              <span className="mono" style={{ fontSize: 10 }}>({ch.target})</span>
                            </div>
                          ))}
                        </div>
                      )}

                      <div style={{ display: 'flex', gap: 6 }}>
                        <button
                          className="btn btn-sm"
                          style={{ flex: 1 }}
                          onClick={() => {
                            setAiLastResponse(null);
                            notify('Kept AI changes.');
                          }}
                        >
                          Keep
                        </button>
                        <button
                          className="btn btn-sm"
                          style={{ flex: 1 }}
                          disabled={!aiLastResponse.snapshot_id && !canUndo}
                          onClick={() => {
                            if (aiLastResponse.snapshot_id) {
                              void onRestoreSnapshot(aiLastResponse.snapshot_id)
                                .then(() => setAiLastResponse(null))
                                .catch(() => {});
                            } else {
                              onUndo();
                              setAiLastResponse(null);
                            }
                          }}
                        >
                          <RotateCcw size={11} />
                          <span>Undo</span>
                        </button>
                      </div>
                    </div>
                  )}

                  {/* Setup Hint when using offline fallback or unconfigured provider */}
                  {aiLastResponse?.setup_hint && (
                    <div
                      style={{
                        padding: '8px 10px',
                        borderRadius: 9,
                        background: 'var(--recessed-bg)',
                        border: '1px solid var(--recessed-border)',
                        fontSize: 11,
                        color: 'var(--text-muted)'
                      }}
                    >
                      {aiLastResponse.setup_hint}
                    </div>
                  )}
                </div>
              )}
            </>
          )}
        </div>
      </aside>
    </div>
  );
};
