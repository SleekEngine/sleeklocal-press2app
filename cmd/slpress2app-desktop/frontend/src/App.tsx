import React, { Suspense, lazy, useCallback, useEffect, useRef, useState } from 'react';
import { Camera, X } from 'lucide-react';
import { desktopAPI } from './api/bridge';
import { applyAppRename, isRawHostAppName } from './utils/projectNaming';
import type {
  AppInfo,
  AppProject,
  AppSummary,
  BlockCatalogItem,
  DaemonStatusInfo,
  LocalPressDiscoveryResult,
  LocalPressSite,
  PreviewData,
  PreviewQRState,
  SecretStatusResult,
  SectionPresetMeta,
  SnapshotMeta,
  StarterKitMeta,
  UpdateCheckResult
} from './types';
import { Titlebar, type HomeTab, type StudioStep } from './components/Titlebar';
import type { PublishTab } from './components/PublishStep';

const HomeDashboard = lazy(() => import('./components/HomeDashboard').then((m) => ({ default: m.HomeDashboard })));
const ConnectStep = lazy(() => import('./components/ConnectStep').then((m) => ({ default: m.ConnectStep })));
const DesignStudio = lazy(() => import('./components/DesignStudio').then((m) => ({ default: m.DesignStudio })));
const PublishStep = lazy(() => import('./components/PublishStep').then((m) => ({ default: m.PublishStep })));
const QRModal = lazy(() => import('./components/QRModal').then((m) => ({ default: m.QRModal })));
const UpdateModal = lazy(() => import('./components/UpdateModal').then((m) => ({ default: m.UpdateModal })));
import {
  BUILTIN_DEVICES,
  DEFAULT_DEVICE_ID,
  loadCustomDevices,
  saveCustomDevices,
  type DeviceModel
} from './data/devices';

const EMPTY_PREVIEW: PreviewData = {
  site_name: 'Nordic Goods',
  site_url: 'offline://sample',
  live: false,
  source_label: 'Sample Data',
  currency_symbol: '$',
  categories: [
    { id: 'desk', name: 'Desk', count: 18, icon: 'monitor' },
    { id: 'audio', name: 'Audio', count: 12, icon: 'headphones' },
    { id: 'home', name: 'Home', count: 21, icon: 'home' }
  ],
  products: [
    {
      id: 'p1',
      name: 'Aero Mechanical Keyboard',
      price: '$129.00',
      regular_price: '$159.00',
      category: 'Desk',
      badge: '20% Off',
      rating: 4.9,
      in_stock: true,
      short_desc: 'CNC aluminum compact keyboard with hot-swap tactile switches.'
    },
    {
      id: 'p2',
      name: 'Studio Monitor Headphones',
      price: '$189.00',
      category: 'Audio',
      badge: 'Bestseller',
      rating: 4.8,
      in_stock: true,
      short_desc: 'Neutral acoustic tuning with 42-hour battery.'
    }
  ],
  posts: [
    {
      id: 'mp1',
      title: 'Designing a Distraction-Free Desk Setup',
      excerpt: 'Three tactile upgrades that turn any corner into a calm workspace.',
      category: 'Journal',
      date: '2026-12-15',
      author: 'Nordic Editorial',
      read_time: '3 min read'
    }
  ]
};

function toAppSlug(raw: string): string {
  const cleaned = raw
.toLowerCase()
.replace(/[^a-z0-9]+/g, '-')
.replace(/^-+|-+$/g, '');
  return cleaned || 'my-app';
}

function pickUniqueAppName(baseName: string, existingApps: AppSummary[]): string {
  const cleanBase = baseName.trim() || 'My Mobile App';
  const takenSlugs = new Set(existingApps.map((a) => a.slug.toLowerCase()));
  const takenNames = new Set(existingApps.map((a) => a.name.trim().toLowerCase()));
  if (!takenSlugs.has(toAppSlug(cleanBase)) && !takenNames.has(cleanBase.toLowerCase())) {
    return cleanBase;
  }
  for (let i = 2; i < 1000; i++) {
    const candidate = `${cleanBase} ${i}`;
    if (!takenSlugs.has(toAppSlug(candidate)) && !takenNames.has(candidate.toLowerCase())) {
      return candidate;
    }
  }
  return `${cleanBase} ${Date.now() % 10000}`;
}

export const App: React.FC = () => {
  const [resolvedTheme, setResolvedTheme] = useState<'light' | 'dark'>('light');
  const [bootError, setBootError] = useState<string | null>(null);
  const [bootNonce, setBootNonce] = useState(0);
  const [appInfo, setAppInfo] = useState<AppInfo | null>(null);
  const [daemon, setDaemon] = useState<DaemonStatusInfo | null>(null);
  const [apps, setApps] = useState<AppSummary[]>([]);
  const [starters, setStarters] = useState<StarterKitMeta[]>([]);
  const [blockCatalog, setBlockCatalog] = useState<BlockCatalogItem[]>([]);
  const [sectionPresets, setSectionPresets] = useState<SectionPresetMeta[]>([]);
  const [localPress, setLocalPress] = useState<LocalPressDiscoveryResult>({ installed: false, sites: [] });
  const [secrets, setSecrets] = useState<SecretStatusResult | null>(null);
  const [updateInfo, setUpdateInfo] = useState<UpdateCheckResult | null>(null);
  const [updateChannel, setUpdateChannel] = useState<'stable' | 'beta'>('stable');
  const [updateModalOpen, setUpdateModalOpen] = useState(false);
  const [checkingUpdate, setCheckingUpdate] = useState(false);

  const [activeProject, setActiveProject] = useState<AppProject | null>(null);
  const [homeTab, setHomeTab] = useState<HomeTab>('workspace');
  const [step, setStep] = useState<StudioStep>('design');
  const [activeScreenId, setActiveScreenId] = useState<string>('home');
  const [selectedBlockId, setSelectedBlockId] = useState<string | null>(null);
  const [snapshots, setSnapshots] = useState<SnapshotMeta[]>([]);
  const [previewData, setPreviewData] = useState<PreviewData>(EMPTY_PREVIEW);

  // Canvas dock state (14 built-in 2026 models + locally persisted custom devices)
  const [playMode, setPlayMode] = useState(false);
  const [demoMode, setDemoMode] = useState(true);
  const [phoneDark, setPhoneDark] = useState(false);
  const [customDevices, setCustomDevices] = useState<DeviceModel[]>(() => loadCustomDevices());
  const [activeDeviceId, setActiveDeviceId] = useState<string>(DEFAULT_DEVICE_ID);
  const [initialDevicePickerOpen, setInitialDevicePickerOpen] = useState(false);
  const [initialRightTab, setInitialRightTab] = useState<'design' | 'ai'>('design');
  const [initialLeftSection, setInitialLeftSection] = useState<'screens' | 'blocks' | 'tabs' | 'backups'>('screens');
  const [initialAddTab, setInitialAddTab] = useState<'blocks' | 'presets'>('blocks');
  const [initialPublishTab, setInitialPublishTab] = useState<PublishTab>('launch');
  const [initialAIPlanPrompt, setInitialAIPlanPrompt] = useState<string>('');
  const [initialDeleteSlug, setInitialDeleteSlug] = useState<string>('');

  const allDevices = React.useMemo(() => [...BUILTIN_DEVICES,...customDevices], [customDevices]);
  const activeDevice = React.useMemo(
    () => allDevices.find((d) => d.id === activeDeviceId) || BUILTIN_DEVICES.find((d) => d.id === DEFAULT_DEVICE_ID) || BUILTIN_DEVICES[0],
    [allDevices, activeDeviceId]
);

  // Undo / Redo stacks
  const [undoStack, setUndoStack] = useState<AppProject[]>([]);
  const [redoStack, setRedoStack] = useState<AppProject[]>([]);

  // Modals & notifications
  const [qrOpen, setQrOpen] = useState(false);
  const [qrState, setQrState] = useState<PreviewQRState | null>(null);
  const [searchOpen, setSearchOpen] = useState(false);
  const [searchQuery, setSearchQuery] = useState('');
  const [toastMsg, setToastMsg] = useState('');
  const toastTimer = useRef<number | null>(null);
  const saveTimer = useRef<number | null>(null);
  const pendingSaveProjectRef = useRef<AppProject | null>(null);
  const creatingAppRef = useRef<boolean>(false);
  const savingSnapshotRef = useRef<boolean>(false);
  const lastSnapshotAtRef = useRef<number>(0);
  const snapshotCooldownTimer = useRef<number | null>(null);
  const [savingSnapshot, setSavingSnapshot] = useState(false);
  const searchReturnFocusRef = useRef<HTMLElement | null>(null);

  const clearPendingAutosave = useCallback(() => {
    if (saveTimer.current !== null) {
      window.clearTimeout(saveTimer.current);
      saveTimer.current = null;
    }
    pendingSaveProjectRef.current = null;
  }, []);

  const flushPendingAutosave = useCallback(async (): Promise<void> => {
    if (saveTimer.current !== null) {
      window.clearTimeout(saveTimer.current);
      saveTimer.current = null;
    }
    const pending = pendingSaveProjectRef.current;
    pendingSaveProjectRef.current = null;
    if (pending && desktopAPI.isDesktop()) {
      await desktopAPI.saveApp(pending).catch(() => {});
    }
  }, []);

  useEffect(() => {
    return () => {
      void flushPendingAutosave();
      if (toastTimer.current !== null) window.clearTimeout(toastTimer.current);
      if (snapshotCooldownTimer.current !== null) window.clearTimeout(snapshotCooldownTimer.current);
    };
  }, [flushPendingAutosave]);

  const notify = useCallback((msg: string) => {
    setToastMsg(msg);
    if (toastTimer.current) window.clearTimeout(toastTimer.current);
    toastTimer.current = window.setTimeout(() => setToastMsg(''), 3200);
  }, []);

  const persistCustomDevices = useCallback((next: DeviceModel[]) => {
    saveCustomDevices(next);
    if (desktopAPI.isDesktop()) {
      void desktopAPI.saveCustomDevices(next).catch(() => {});
    }
  }, []);

  const handleAddCustomDevice = useCallback(
    (dev: DeviceModel) => {
      setCustomDevices((prev) => {
        const next = [...prev.filter((d) => d.id !== dev.id), dev];
        persistCustomDevices(next);
        return next;
      });
    },
    [persistCustomDevices]
  );

  const handleDeleteCustomDevice = useCallback(
    (deviceId: string) => {
      setCustomDevices((prev) => {
        const next = prev.filter((d) => d.id !== deviceId);
        persistCustomDevices(next);
        return next;
      });
      if (activeDeviceId === deviceId) {
        setActiveDeviceId(DEFAULT_DEVICE_ID);
      }
      notify('Removed custom device.');
    },
    [activeDeviceId, notify, persistCustomDevices]
  );

  const applyThemeDOM = useCallback((pref: 'light' | 'dark' | 'system') => {
    const resolved: 'light' | 'dark' =
      pref === 'system'
        ? window.matchMedia('(prefers-color-scheme: dark)').matches
          ? 'dark'
: 'light'
: pref;
    setResolvedTheme(resolved);
    document.documentElement.setAttribute('data-theme', resolved);
    if (desktopAPI.isDesktop()) {
      void desktopAPI.syncNativeTitlebar(pref, resolved).catch(() => {});
    }
  }, []);

  const refreshApps = useCallback(async () => {
    try {
      const list = await desktopAPI.listApps();
      setApps(list || []);
    } catch {
      // ignore during startup
    }
  }, []);

  const refreshSecrets = useCallback(async () => {
    try {
      const st = await desktopAPI.getSecretStatus();
      setSecrets(st);
    } catch {
      // ignore
    }
  }, []);

  const loadPreviewForProject = useCallback(async (url: string, starterKit: string, forceDemo = false) => {
    try {
      const target = forceDemo || !url ? `sample:${starterKit}`: url;
      const data = await desktopAPI.fetchPreviewData(target);
      setPreviewData(data);
    } catch {
      setPreviewData(EMPTY_PREVIEW);
    }
  }, []);

  const openAppBySlug = useCallback(
    async (slug: string, targetStep: StudioStep = 'design', targetScreenId?: string) => {
      flushPendingAutosave();
      try {
        const proj = await desktopAPI.getApp(slug);
        setActiveProject(proj);
        setStep(targetStep);
        const chosenScreen =
          targetScreenId && proj.screens.some((s) => s.id === targetScreenId)
            ? targetScreenId
: proj.screens[0]?.id || 'home';
        setActiveScreenId(chosenScreen);
        setSelectedBlockId(null);
        setUndoStack([]);
        setRedoStack([]);
        setPhoneDark(proj.theme.mode === 'dark' || document.documentElement.dataset.theme === 'dark');
        const isSample = proj.source.mode === 'sample' || !proj.source.wp_url;
        setDemoMode(isSample);
        void loadPreviewForProject(proj.source.wp_url, proj.starter_kit, isSample);
        const snaps = await desktopAPI.listSnapshots(slug).catch(() => []);
        setSnapshots(snaps);
      } catch (err) {
        notify(err instanceof Error ? err.message: 'Failed to open app');
      }
    },
    [flushPendingAutosave, loadPreviewForProject, notify]
);

  useEffect(() => {
    let mounted = true;
    const boot = async () => {
      if (!desktopAPI.isDesktop()) {
        applyThemeDOM('light');
        return;
      }
      setBootError(null);
      try {
        const [infoRes, catRes, pressRes, stRes, secRes, devsRes] = await Promise.allSettled([
          desktopAPI.getAppInfo(),
          desktopAPI.getCatalog(),
          desktopAPI.listLocalPressSites(),
          desktopAPI.getDaemonStatus(),
          desktopAPI.getSecretStatus(),
          desktopAPI.listCustomDevices()
        ]);
        if (!mounted) return;

        const bootFailures: string[] = [];
        let info: AppInfo | null = null;
        if (infoRes.status === 'fulfilled') {
          info = infoRes.value;
          setAppInfo(info);
        } else {
          bootFailures.push(
            infoRes.reason instanceof Error ? infoRes.reason.message: 'Could not load app info'
);
        }

        if (catRes.status === 'fulfilled' && catRes.value) {
          setStarters(catRes.value.starters || []);
          setBlockCatalog(catRes.value.blocks || []);
          setSectionPresets(catRes.value.section_presets || []);
        } else if (catRes.status === 'rejected') {
          bootFailures.push(
            catRes.reason instanceof Error ? catRes.reason.message: 'Could not load starter catalog'
);
        }

        if (pressRes.status === 'fulfilled' && pressRes.value) {
          setLocalPress(pressRes.value);
        }
        if (stRes.status === 'fulfilled') {
          setDaemon(stRes.value);
        } else {
          setDaemon(null);
        }
        if (secRes.status === 'fulfilled') {
          setSecrets(secRes.value);
        }
        if (devsRes.status === 'fulfilled' && Array.isArray(devsRes.value)) {
          const daemonDevs = devsRes.value;
          if (daemonDevs.length > 0) {
            setCustomDevices(daemonDevs);
            saveCustomDevices(daemonDevs);
          } else {
            const cachedDevs = loadCustomDevices();
            if (cachedDevs.length > 0) {
              void desktopAPI.saveCustomDevices(cachedDevs).catch(() => {});
            }
          }
        }

        const initialTheme = (info?.theme === 'dark' || info?.theme === 'light' || info?.theme === 'system'
          ? info.theme
          : 'light') as 'light' | 'dark' | 'system';
        applyThemeDOM(initialTheme);
        if (initialTheme === 'dark') {
          setPhoneDark(true);
        }

        // Silent background GitHub Releases check (5s timeout, 6h cache, graceful offline fallback)
        const updatePromise = desktopAPI
.checkForUpdates(false)
.then((upd) => {
            if (mounted && upd) {
              setUpdateInfo(upd);
              if (upd.channel === 'stable' || upd.channel === 'beta') {
                setUpdateChannel(upd.channel);
              }
            }
          })
.catch(() => {});
        void desktopAPI
.getUpdateChannel()
.then((chRes) => {
            if (mounted && (chRes.channel === 'stable' || chRes.channel === 'beta')) {
              setUpdateChannel(chRes.channel);
            }
          })
.catch(() => {});

        const loadAppsSafely = async () => {
          try {
            const list = await desktopAPI.listApps();
            if (mounted) setApps(list || []);
          } catch (err) {
            bootFailures.push(
              err instanceof Error ? err.message: 'Could not connect to slpress2appd daemon'
);
          }
        };

        const initialView = info?.initial_view || '';
        if (initialView === 'home:starters') {
          setHomeTab('starters');
          await Promise.all([loadAppsSafely(), updatePromise]);
        } else if (initialView === 'home:mcp') {
          setHomeTab('mcp');
          await Promise.all([loadAppsSafely(), updatePromise]);
        } else if (initialView === 'home:storage') {
          setHomeTab('storage');
          await Promise.all([loadAppsSafely(), updatePromise]);
        } else if (initialView === 'home:updates') {
          setHomeTab('workspace');
          const [, upd] = await Promise.all([
            loadAppsSafely(),
            desktopAPI.checkForUpdates(true).catch(() => null)
          ]);
          if (mounted) {
            if (upd) setUpdateInfo(upd);
            setUpdateModalOpen(true);
          }
        } else if (initialView && initialView.startsWith('home:delete:')) {
          setHomeTab('workspace');
          const targetSlug = initialView.slice('home:delete:'.length).trim();
          await Promise.all([loadAppsSafely(), updatePromise]);
          if (mounted && targetSlug) {
            setInitialDeleteSlug(targetSlug);
          }
        } else if (initialView && initialView.startsWith('studio:')) {
          const parts = initialView.split(':');
          const slug = parts[1];
          const targetStep = (parts[2] as StudioStep) || 'design';
          const targetScreen = parts[3] || undefined;
          const modeHint = parts[4] || '';
          if (slug) {
            if (targetStep === 'publish' && (targetScreen === 'identity' || targetScreen === 'android' || targetScreen === 'ios' || targetScreen === 'launch')) {
              setInitialPublishTab(targetScreen);
            }
            if (modeHint === 'ai') {
              setInitialRightTab('ai');
            } else if (modeHint === 'ai-plan') {
              setInitialRightTab('ai');
              setInitialAIPlanPrompt('Add a flash sale countdown and product row');
            } else if (modeHint === 'backups') {
              setInitialLeftSection('backups');
            } else if (modeHint === 'play-android') {
              setPlayMode(true);
              setActiveDeviceId('galaxy-a55');
            } else if (modeHint === 'device-picker') {
              setInitialDevicePickerOpen(true);
            } else if (modeHint === 'android-360') {
              setActiveDeviceId('galaxy-a55');
            } else if (modeHint === 'tablet-744') {
              setActiveDeviceId('tablet-mini');
            } else if (modeHint === 'custom-device') {
              const demoCustom: DeviceModel = {
                id: 'custom-motorola-edge-60',
                label: 'Motorola Edge 60',
                shortLabel: 'Motorola Edge 60',
                group: 'custom',
                width: 412,
                height: 920,
                dpr: '3x',
                unit: 'dp',
                frameStyle: 'android-punch',
                cornerRadius: 24,
                tagline: 'Custom Device',
                custom: true
              };
              setCustomDevices((prev) => {
                const next = [...prev.filter((d) => d.id !== demoCustom.id), demoCustom];
                saveCustomDevices(next);
                return next;
              });
              setActiveDeviceId(demoCustom.id);
            } else if (modeHint === 'presets') {
              setInitialLeftSection('blocks');
              setInitialAddTab('presets');
            }
            await Promise.all([openAppBySlug(slug, targetStep, targetStep === 'publish' ? undefined: targetScreen), updatePromise]);
            if (modeHint === 'qr') {
              setQrOpen(true);
              const qst = await desktopAPI.getPreviewQRStatus().catch(() => null);
              if (mounted && qst) setQrState(qst);
            }
          }
        } else {
          await Promise.all([loadAppsSafely(), updatePromise]);
        }

        if (mounted && bootFailures.length > 0) {
          setBootError(bootFailures[0]);
        }

        if (mounted) {
          requestAnimationFrame(() => {
            requestAnimationFrame(() => {
              void desktopAPI.signalBenchViewReady(initialView || 'home').catch(() => {});
            });
          });
        }
      } catch (err) {
        const msg = err instanceof Error ? err.message: 'Startup error';
        if (mounted) setBootError(msg);
        notify(msg);
      }
    };
    void boot();
    return () => {
      mounted = false;
    };
  }, [applyThemeDOM, bootNonce, notify, openAppBySlug]);

  const handleUndo = useCallback(() => {
    if (!activeProject || undoStack.length === 0) return;
    clearPendingAutosave();
    const current = activeProject;
    const prev = undoStack[undoStack.length - 1];
    setUndoStack((s) => s.slice(0, -1));
    setRedoStack((s) => [...s, current]);
    setActiveProject(prev);
    void desktopAPI
.saveApp(prev)
.then((saved) => {
        setActiveProject((cur) => (cur && cur.slug === saved.slug ? saved: cur));
        return refreshApps();
      })
.then(() => notify('Reverted last change.'))
.catch((err) => {
        setActiveProject(current);
        setUndoStack((s) => [...s, prev]);
        setRedoStack((s) => s.slice(0, -1));
        notify(err instanceof Error ? err.message: 'Could not save undo state');
      });
  }, [activeProject, clearPendingAutosave, notify, refreshApps, undoStack]);

  const handleRedo = useCallback(() => {
    if (!activeProject || redoStack.length === 0) return;
    clearPendingAutosave();
    const current = activeProject;
    const next = redoStack[redoStack.length - 1];
    setRedoStack((s) => s.slice(0, -1));
    setUndoStack((s) => [...s, current]);
    setActiveProject(next);
    void desktopAPI
.saveApp(next)
.then((saved) => {
        setActiveProject((cur) => (cur && cur.slug === saved.slug ? saved: cur));
        return refreshApps();
      })
.catch((err) => {
        setActiveProject(current);
        setRedoStack((s) => [...s, next]);
        setUndoStack((s) => s.slice(0, -1));
        notify(err instanceof Error ? err.message: 'Could not save redo state');
      });
  }, [activeProject, clearPendingAutosave, notify, redoStack, refreshApps]);

  const closeCommandSearch = useCallback(() => {
    setSearchOpen(false);
    setSearchQuery('');
    const prev = searchReturnFocusRef.current;
    searchReturnFocusRef.current = null;
    if (prev && typeof prev.focus === 'function') {
      window.requestAnimationFrame(() => prev.focus());
    }
  }, []);

  const openCommandSearch = useCallback(() => {
    searchReturnFocusRef.current = document.activeElement as HTMLElement | null;
    setSearchOpen(true);
  }, []);

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && searchOpen) {
        e.preventDefault();
        e.stopPropagation();
        closeCommandSearch();
        return;
      }
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        if (searchOpen) {
          closeCommandSearch();
        } else {
          openCommandSearch();
        }
        return;
      }
      // Do not hijack native text undo/redo inside editable form fields
      const activeEl = document.activeElement as HTMLElement | null;
      const tag = activeEl?.tagName?.toLowerCase() || '';
      const isEditable =
        tag === 'input' ||
        tag === 'textarea' ||
        tag === 'select' ||
        Boolean(activeEl?.isContentEditable);
      if (isEditable || !activeProject) return;

      const key = e.key.toLowerCase();
      if ((e.ctrlKey || e.metaKey) && key === 'z' && !e.shiftKey && undoStack.length > 0) {
        e.preventDefault();
        handleUndo();
      } else if (
        (e.ctrlKey || e.metaKey) &&
        (key === 'y' || (e.shiftKey && key === 'z')) &&
        redoStack.length > 0
) {
        e.preventDefault();
        handleRedo();
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [activeProject, closeCommandSearch, handleRedo, handleUndo, openCommandSearch, redoStack.length, searchOpen, undoStack.length]);

  const toggleTheme = () => {
    const next: 'light' | 'dark' = resolvedTheme === 'dark' ? 'light': 'dark';
    applyThemeDOM(next);
    if (desktopAPI.isDesktop()) {
      void desktopAPI.setTheme(next).catch(() => {});
    }
  };

  const handleUpdateProject = useCallback(
    (updated: AppProject) => {
      if (activeProject) {
        setUndoStack((prev) => [...prev.slice(-24), activeProject]);
        setRedoStack([]);
      }
      setActiveProject(updated);
      clearPendingAutosave();
      pendingSaveProjectRef.current = updated;
      saveTimer.current = window.setTimeout(() => {
        saveTimer.current = null;
        const toSave = pendingSaveProjectRef.current || updated;
        pendingSaveProjectRef.current = null;
        void desktopAPI
.saveApp(toSave)
.then(() => refreshApps())
.catch((err) => notify(err instanceof Error ? err.message: 'Save failed'));
      }, 220);
    },
    [activeProject, clearPendingAutosave, notify, refreshApps]
);

  const handleCreateFromStarter = async (starterId: string, customName?: string) => {
    if (creatingAppRef.current) return;
    creatingAppRef.current = true;
    const kit = starters.find((k) => k.id === starterId);
    const baseName = customName || kit?.name || 'My Mobile App';
    const name = pickUniqueAppName(baseName, apps);
    try {
      const created = await desktopAPI.createApp({
        name,
        starter_kit: starterId,
        source_mode: 'sample'
      });
      await refreshApps();
      await openAppBySlug(created.slug, 'design');
      notify(`Created "${created.name}".`);
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Could not create app');
    } finally {
      creatingAppRef.current = false;
    }
  };

  const refreshLocalPress = useCallback(async () => {
    if (!desktopAPI.isDesktop()) return;
    try {
      const res = await desktopAPI.listLocalPressSites();
      setLocalPress(res);
    } catch {
      // ignore
    }
  }, []);

  // Keep RAM pill aligned with settled Desktop + WebView2 + Daemon Private Working Set
  useEffect(() => {
    if (!desktopAPI.isDesktop()) return;
    const poll = () => {
      void desktopAPI.getAppInfo().then((info) => setAppInfo(info)).catch(() => {});
      void desktopAPI.getDaemonStatus().then((st) => setDaemon(st)).catch(() => {});
    };
    const timer = window.setInterval(poll, 12000);
    return () => window.clearInterval(timer);
  }, []);

  useEffect(() => {
    if (!desktopAPI.isDesktop()) return;
    const t = window.setTimeout(() => {
      void desktopAPI.getAppInfo().then((info) => setAppInfo(info)).catch(() => {});
      void desktopAPI.getDaemonStatus().then((st) => setDaemon(st)).catch(() => {});
    }, 1200);
    return () => window.clearTimeout(t);
  }, [step, activeProject?.slug]);

  const handleCreateFromURL = async (url: string, pressSite?: LocalPressSite) => {
    if (creatingAppRef.current) return;
    creatingAppRef.current = true;
    try {
      let baseName = pressSite ? pressSite.name : url.replace(/^https?:\/\//, '').split('/')[0];
      let starterKit = pressSite && !pressSite.has_woocommerce ? 'news-magazine' : 'modern-shop';
      let diagSiteName = pressSite?.name || '';
      if (!pressSite && desktopAPI.isDesktop()) {
        try {
          const d = await desktopAPI.diagnoseWordPress(url);
          if (d?.healthy) {
            if (d.site_name && !isRawHostAppName(d.site_name)) {
              baseName = d.site_name;
              diagSiteName = d.site_name;
            }
            if (!d.woo_store_api_ready) {
              starterKit = d.recommended_starter || 'news-magazine';
            }
          }
        } catch {
          // fallback to host name; Doctor inside 1. Connect will refine once online
        }
      }
      const name = pickUniqueAppName(baseName || 'WordPress App', apps);
      let created = await desktopAPI.createApp({
        name,
        starter_kit: starterKit,
        source_mode: pressSite ? 'press_local' : 'wp_live',
        wp_url: url,
        press_slug: pressSite?.slug
      });
      if (diagSiteName && !isRawHostAppName(diagSiteName) && isRawHostAppName(created.name)) {
        created = applyAppRename(created, diagSiteName);
        await desktopAPI.saveApp(created).catch(() => {});
      }
      await refreshApps();
      await openAppBySlug(created.slug, 'connect');
      notify(`Created "${created.name}" connected to ${url}.`);
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Could not connect URL');
    } finally {
      creatingAppRef.current = false;
    }
  };

  const handleDeleteApp = async (slug: string) => {
    try {
      await desktopAPI.deleteApp(slug);
      await refreshApps();
      notify(`Deleted app "${slug}".`);
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Delete failed');
      throw err;
    }
  };

  const handleCloneApp = async (slug: string, targetName: string) => {
    if (creatingAppRef.current) return;
    creatingAppRef.current = true;
    try {
      const uniqueName = pickUniqueAppName(targetName, apps);
      const cloned = await desktopAPI.cloneApp(slug, uniqueName);
      await refreshApps();
      notify(`Cloned into "${cloned.name}".`);
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Clone failed');
    } finally {
      creatingAppRef.current = false;
    }
  };

  const handleTogglePin = async (app: AppSummary) => {
    try {
      await desktopAPI.updateAppMeta({ slug: app.slug, pinned: !app.pinned });
      await refreshApps();
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Pin update failed');
    }
  };

  const handleCaptureScreenshot = async () => {
    if (!activeProject) return;
    try {
      const pack = await desktopAPI.exportStoreScreenshots(activeProject.slug, phoneDark ? 'dark': 'light');
      notify(`Captured ${pack.files.length} store PNGs -> ${pack.output_dir}`);
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Screenshot export failed');
    }
  };

  const handleOpenQR = async () => {
    setQrOpen(true);
    try {
      const st = await desktopAPI.getPreviewQRStatus();
      setQrState(st);
    } catch {
      // ignore
    }
  };

  const createSnapshotGuarded = useCallback(
    async (label: string, toastText?: string) => {
      if (!activeProject) return;
      const now = Date.now();
      if (savingSnapshotRef.current || now - lastSnapshotAtRef.current < 1500) {
        return;
      }
      savingSnapshotRef.current = true;
      lastSnapshotAtRef.current = now;
      setSavingSnapshot(true);
      try {
        await flushPendingAutosave();
        const snap = await desktopAPI.createSnapshot(activeProject.slug, label);
        setSnapshots((prev) => [snap, ...prev]);
        notify(toastText || `Saved snapshot "${label}".`);
      } catch (err) {
        lastSnapshotAtRef.current = 0;
        notify(err instanceof Error ? err.message : 'Could not save snapshot');
      } finally {
        const remaining = Math.max(0, 1500 - (Date.now() - lastSnapshotAtRef.current));
        if (snapshotCooldownTimer.current !== null) {
          window.clearTimeout(snapshotCooldownTimer.current);
        }
        if (remaining > 0) {
          snapshotCooldownTimer.current = window.setTimeout(() => {
            snapshotCooldownTimer.current = null;
            savingSnapshotRef.current = false;
            setSavingSnapshot(false);
          }, remaining);
        } else {
          savingSnapshotRef.current = false;
          setSavingSnapshot(false);
        }
      }
    },
    [activeProject, flushPendingAutosave, notify]
  );

  const handleSaveSnapshot = async () => {
    await createSnapshotGuarded('Manual save', 'Saved snapshot checkpoint.');
  };

  const handleCheckUpdates = async (force = true) => {
    if (!desktopAPI.isDesktop()) return;
    setCheckingUpdate(true);
    try {
      const upd = await desktopAPI.checkForUpdates(force);
      setUpdateInfo(upd);
      if (upd.channel === 'stable' || upd.channel === 'beta') {
        setUpdateChannel(upd.channel);
      }
      if (force) {
        notify(
          upd.offline
            ? 'Offline — update check paused quietly.'
: upd.update_available
              ? `Update v${upd.latest_version} is available.`
: `You are up to date (v${upd.current_version}).`
);
      }
    } catch {
      // Never show nagging error banners when offline
    } finally {
      setCheckingUpdate(false);
    }
  };

  const handleChangeUpdateChannel = async (ch: 'stable' | 'beta') => {
    const prevChannel = updateChannel;
    setUpdateChannel(ch);
    if (!desktopAPI.isDesktop()) return;
    try {
      await desktopAPI.setUpdateChannel(ch);
      await handleCheckUpdates(true);
    } catch (err) {
      setUpdateChannel(prevChannel);
      notify(err instanceof Error ? err.message: 'Could not change update channel');
    }
  };

  const liveRamMB = Math.round((appInfo?.memory_mb || 0) + (daemon?.memory_mb || 0));

  return (
    <div className="studio-mesh">
      {/* Floating Top Studio Bar (Direction C Velvet Studio) */}
      <Titlebar
        mode={activeProject ? 'studio': 'home'}
        homeTab={homeTab}
        onChangeHomeTab={setHomeTab}
        liveRamMB={liveRamMB}
        updateInfo={updateInfo}
        onOpenUpdates={() => setUpdateModalOpen(true)}
        onQuickNewApp={() => void handleCreateFromStarter('modern-shop')}
        projectName={activeProject?.name}
        projectAccent={activeProject?.theme.primary_hex}
        step={step}
        resolvedTheme={resolvedTheme}
        canUndo={undoStack.length > 0}
        canRedo={redoStack.length > 0}
        savingSnapshot={savingSnapshot}
        onBackHome={() => {
          void flushPendingAutosave();
          setActiveProject(null);
          setPreviewData(EMPTY_PREVIEW);
          setSnapshots([]);
          void refreshApps();
        }}
        onChangeStep={setStep}
        onUndo={handleUndo}
        onRedo={handleRedo}
        onSaveSnapshot={() => void handleSaveSnapshot()}
        onOpenQR={() => void handleOpenQR()}
        onToggleTheme={toggleTheme}
        onOpenCommandSearch={openCommandSearch}
      />

      <Suspense fallback={null}>
      {!activeProject ? (
        <HomeDashboard
          activeTab={homeTab}
          onChangeTab={setHomeTab}
          bootError={bootError}
          onRetryBoot={() => setBootNonce((n) => n + 1)}
          initialDeleteSlug={initialDeleteSlug}
          appInfo={appInfo}
          daemon={daemon}
          apps={apps}
          starters={starters}
          localPress={localPress}
          secrets={secrets}
          updateInfo={updateInfo}
          updateChannel={updateChannel}
          checkingUpdate={checkingUpdate}
          onOpenUpdates={() => setUpdateModalOpen(true)}
          onChangeUpdateChannel={handleChangeUpdateChannel}
          onCheckUpdatesNow={() => handleCheckUpdates(true)}
          onOpenApp={(slug, targetStep) => void openAppBySlug(slug, targetStep)}
          onCreateFromURL={handleCreateFromURL}
          onCreateFromStarter={handleCreateFromStarter}
          onDeleteApp={handleDeleteApp}
          onCloneApp={handleCloneApp}
          onTogglePin={handleTogglePin}
          onRefreshSecrets={refreshSecrets}
          notify={notify}
        />
): (
        <div style={{ flex: 1, display: 'flex', flexDirection: 'column', minHeight: 0 }}>
          {step === 'connect' && (
            <ConnectStep
              project={activeProject}
              localPress={localPress}
              onUpdateProject={handleUpdateProject}
              onRefreshPreviewData={async (url, kit) => {
                const useDemo = !url;
                setDemoMode(useDemo);
                await loadPreviewForProject(url, kit, useDemo);
              }}
              onRefreshLocalPress={refreshLocalPress}
              onGoDesign={() => setStep('design')}
              onGoPublish={() => setStep('publish')}
              notify={notify}
            />
)}

          {step === 'design' && (
            <DesignStudio
              project={activeProject}
              activeScreenId={activeScreenId}
              selectedBlockId={selectedBlockId}
              previewData={previewData}
              blockCatalog={blockCatalog}
              sectionPresets={sectionPresets}
              starters={starters}
              snapshots={snapshots}
              secrets={secrets}
              demoMode={demoMode}
              playMode={playMode}
              phoneDark={phoneDark}
              studioDark={resolvedTheme === 'dark'}
              device={activeDevice}
              devices={allDevices}
              initialDevicePickerOpen={initialDevicePickerOpen}
              onSelectScreen={(id) => {
                setActiveScreenId(id);
                setSelectedBlockId(null);
              }}
              onSelectBlock={setSelectedBlockId}
              onUpdateProject={handleUpdateProject}
              onTogglePlayMode={setPlayMode}
              onToggleDemoMode={(demo) => {
                setDemoMode(demo);
                void loadPreviewForProject(activeProject.source.wp_url, activeProject.starter_kit, demo);
              }}
              onTogglePhoneDark={() => setPhoneDark((v) => !v)}
              onSelectDevice={(id) => setActiveDeviceId(id)}
              onAddCustomDevice={handleAddCustomDevice}
              onDeleteCustomDevice={handleDeleteCustomDevice}
              onOpenQRModal={() => void handleOpenQR()}
              onCaptureScreenshot={() => void handleCaptureScreenshot()}
              onGoConnect={() => setStep('connect')}
              onGoPublish={() => setStep('publish')}
              onCreateSnapshot={async (label) => {
                await createSnapshotGuarded(label, `Saved snapshot "${label}".`);
              }}
              onRestoreSnapshot={async (id) => {
                clearPendingAutosave();
                try {
                  const restored = await desktopAPI.restoreSnapshot(activeProject.slug, id);
                  setActiveProject(restored);
                  const snaps = await desktopAPI.listSnapshots(activeProject.slug).catch(() => snapshots);
                  setSnapshots(snaps);
                  void refreshApps();
                  notify('Restored snapshot cleanly.');
                } catch (err) {
                  notify(err instanceof Error ? err.message: 'Could not restore snapshot');
                  throw err;
                }
              }}
              onDeleteSnapshot={async (id) => {
                try {
                  await desktopAPI.deleteSnapshot(activeProject.slug, id);
                  setSnapshots((prev) => prev.filter((s) => s.id !== id));
                  notify('Deleted snapshot.');
                } catch (err) {
                  notify(err instanceof Error ? err.message: 'Could not delete snapshot');
                  throw err;
                }
              }}
              onApplyDaemonProject={async (proj) => {
                clearPendingAutosave();
                setActiveProject(proj);
                const snaps = await desktopAPI.listSnapshots(proj.slug).catch(() => snapshots);
                setSnapshots(snaps);
                void refreshApps();
              }}
              onRefreshSecrets={refreshSecrets}
              onUndo={handleUndo}
              canUndo={undoStack.length > 0}
              initialRightTab={initialRightTab}
              initialLeftSection={initialLeftSection}
              initialAddTab={initialAddTab}
              initialAIPlanPrompt={initialAIPlanPrompt}
              notify={notify}
            />
)}

          {step === 'publish' && (
            <PublishStep
              project={activeProject}
              localPress={localPress}
              initialTab={initialPublishTab}
              onUpdateProject={handleUpdateProject}
              onFlushSave={flushPendingAutosave}
              onGoConnect={() => setStep('connect')}
              notify={notify}
            />
)}
        </div>
)}

      {/* On-Demand LAN QR Preview Modal */}
      {qrOpen && (
        <QRModal
          open={qrOpen}
          slug={activeProject?.slug || 'app'}
          wpUrl={activeProject?.source?.wp_url || ''}
          qrState={qrState}
          onUpdateState={setQrState}
          onStart={async () => {
            const st = await desktopAPI.startPreviewQR(activeProject?.slug || '');
            setQrState(st);
          }}
          onStop={async () => {
            const st = await desktopAPI.stopPreviewQR();
            setQrState(st);
          }}
          onRestartClean={async () => {
            const st = await desktopAPI.restartPreviewQRClean(activeProject?.slug || '');
            setQrState(st);
          }}
          notify={notify}
          onClose={() => setQrOpen(false)}
        />
)}

      {/* Calm Velvet Glass App Updates Modal */}
      {updateModalOpen && (
        <UpdateModal
          open={updateModalOpen}
          currentVersion={appInfo?.version || '0.1.0'}
          channel={updateChannel}
          updateInfo={updateInfo}
          checking={checkingUpdate}
          onChangeChannel={handleChangeUpdateChannel}
          onCheckNow={() => handleCheckUpdates(true)}
          onClose={() => setUpdateModalOpen(false)}
        />
)}
      </Suspense>

      {/* Quick Search Palette (Ctrl+K) */}
      {searchOpen && (
        <div className="modal-backdrop" onClick={closeCommandSearch}>
          <div
            className="modal-card"
            role="dialog"
            aria-modal="true"
            aria-labelledby="cmd-search-title"
            onClick={(e) => e.stopPropagation()}
          >
            <span id="cmd-search-title" className="sr-only">
              Quick Command Search
            </span>
            <div style={{ padding: 12, borderBottom: '1px solid var(--glass-border)', display: 'flex', alignItems: 'center', gap: 8 }}>
              <input
                className="input"
                aria-label="Jump to an app or screen"
                placeholder="Jump to an app or screen..."
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                autoFocus
              />
              <button
                type="button"
                className="btn btn-ghost btn-icon"
                onClick={closeCommandSearch}
                title="Close command search (Esc)"
                aria-label="Close command search"
              >
                <X size={15} />
              </button>
            </div>
            <div style={{ padding: 10, maxHeight: 280, overflowY: 'auto', display: 'flex', flexDirection: 'column', gap: 3 }}>
              {apps
.filter((a) => !searchQuery || a.name.toLowerCase().includes(searchQuery.toLowerCase()))
.map((a) => (
                  <button
                    key={a.slug}
                    className="outline-item"
                    onClick={() => {
                      closeCommandSearch();
                      void openAppBySlug(a.slug, 'design');
                    }}
                  >
                    <strong>{a.name}</strong>
                    <span style={{ marginLeft: 'auto', fontSize: 11, color: 'var(--text-soft)' }}>{a.starter_kit}</span>
                  </button>
))}
              {activeProject &&
                activeProject.screens
.filter((s) => !searchQuery || s.title.toLowerCase().includes(searchQuery.toLowerCase()))
.map((s) => (
                    <button
                      key={s.id}
                      className="outline-item"
                      onClick={() => {
                        setStep('design');
                        setActiveScreenId(s.id);
                        closeCommandSearch();
                      }}
                    >
                      <span>Screen: {s.title}</span>
                    </button>
))}
            </div>
          </div>
        </div>
)}

      {toastMsg && (
        <div className="toast">
          <Camera
            size={12}
            style={{ marginRight: 6, verticalAlign: -1, display: toastMsg.includes('Captured') ? 'inline': 'none' }}
          />
          {toastMsg}
        </div>
)}
    </div>
);
};

export default App;
