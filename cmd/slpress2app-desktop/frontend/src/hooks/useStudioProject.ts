import React, { useCallback, useEffect, useRef, useState } from 'react';
import { desktopAPI } from '../api/bridge';
import { applyAppRename, isRawHostAppName } from '../utils/projectNaming';
import type {
  AppInfo,
  AppProject,
  AppSummary,
  BlockCatalogItem,
  CustomTemplateMeta,
  DaemonStatusInfo,
  LocalPressDiscoveryResult,
  LocalPressSite,
  PreviewData,
  PreviewQRState,
  ProjectMediaItem,
  SecretStatusResult,
  SectionPresetMeta,
  SnapshotMeta,
  StarterKitMeta,
  SystemScreenId,
  UpdateCheckResult
} from '../types';
import type { HomeTab, StudioStep } from '../components/Titlebar';
import type { PublishTab } from '../components/PublishStep';
import type { OnboardingWizardResult } from '../components/home/OnboardingWizardModal';
import type { StarterCategoryFilter } from '../components/home/HomeKitsTab';
import {
  BUILTIN_DEVICES,
  DEFAULT_DEVICE_ID,
  loadCustomDevices,
  saveCustomDevices,
  type DeviceModel
} from '../data/devices';
import { EMPTY_PREVIEW, pickUniqueAppName } from './studioDefaults';

export { EMPTY_PREVIEW };

export function useStudioProject() {
  const [resolvedTheme, setResolvedTheme] = useState<'light' | 'dark'>('light');
  const [bootError, setBootError] = useState<string | null>(null);
  const [bootNonce, setBootNonce] = useState(0);
  const [appInfo, setAppInfo] = useState<AppInfo | null>(null);
  const [daemon, setDaemon] = useState<DaemonStatusInfo | null>(null);
  const [apps, setApps] = useState<AppSummary[]>([]);
  const [starters, setStarters] = useState<StarterKitMeta[]>([]);
  const [customTemplates, setCustomTemplates] = useState<CustomTemplateMeta[]>([]);
  const [initialStarterCategory, setInitialStarterCategory] = useState<StarterCategoryFilter>('all');
  const [blockCatalog, setBlockCatalog] = useState<BlockCatalogItem[]>([]);
  const [sectionPresets, setSectionPresets] = useState<SectionPresetMeta[]>([]);
  const [localPress, setLocalPress] = useState<LocalPressDiscoveryResult>({ installed: false, sites: [] });
  const [secrets, setSecrets] = useState<SecretStatusResult | null>(null);
  const [updateInfo, setUpdateInfo] = useState<UpdateCheckResult | null>(null);
  const [updateChannel, setUpdateChannel] = useState<'stable' | 'beta'>('stable');
  const [updateModalOpen, setUpdateModalOpen] = useState(false);
  const [onboardingOpen, setOnboardingOpen] = useState(false);
  const [checkingUpdate, setCheckingUpdate] = useState(false);

  const [activeProject, setActiveProject] = useState<AppProject | null>(null);
  const [homeTab, setHomeTab] = useState<HomeTab>('workspace');
  const [step, setStep] = useState<StudioStep>('design');
  const [activeScreenId, setActiveScreenId] = useState<string>('home');
  const [activeSystemScreen, setActiveSystemScreen] = useState<SystemScreenId | null>(null);
  const [initialDrawerOpen, setInitialDrawerOpen] = useState(false);
  const [selectedBlockId, setSelectedBlockId] = useState<string | null>(null);
  const [snapshots, setSnapshots] = useState<SnapshotMeta[]>([]);
  const [projectMedia, setProjectMedia] = useState<ProjectMediaItem[]>([]);
  const [previewData, setPreviewData] = useState<PreviewData>(EMPTY_PREVIEW);
  const [previewLoading, setPreviewLoading] = useState(false);
  const [saveStatus, setSaveStatus] = useState<'saved' | 'saving' | 'error'>('saved');

  // Canvas dock state (14 built-in 2026 models + locally persisted custom devices)
  const [playMode, setPlayMode] = useState(false);
  const [demoMode, setDemoMode] = useState(true);
  const [phoneDark, setPhoneDark] = useState(false);
  const [customDevices, setCustomDevices] = useState<DeviceModel[]>(() => loadCustomDevices());
  const [activeDeviceId, setActiveDeviceId] = useState<string>(DEFAULT_DEVICE_ID);
  const [initialDevicePickerOpen, setInitialDevicePickerOpen] = useState(false);
  const [initialRightTab, setInitialRightTab] = useState<'design' | 'ai'>('design');
  const [initialLeftSection, setInitialLeftSection] = useState<'screens' | 'blocks' | 'tabs' | 'theme' | 'site' | 'backups'>('screens');
  const [initialAddTab, setInitialAddTab] = useState<'blocks' | 'presets'>('blocks');
  const [initialPublishTab, setInitialPublishTab] = useState<PublishTab>('identity');
  const [initialAIPlanPrompt, setInitialAIPlanPrompt] = useState<string>('');
  const [initialDeleteSlug, setInitialDeleteSlug] = useState<string>('');

  const allDevices = React.useMemo(() => [...BUILTIN_DEVICES,...customDevices], [customDevices]);
  const activeDevice = React.useMemo(
    () => allDevices.find((d) => d.id === activeDeviceId) || BUILTIN_DEVICES.find((d) => d.id === DEFAULT_DEVICE_ID) || BUILTIN_DEVICES[0],
    [allDevices, activeDeviceId]
);

  // Undo / Redo stacks (with human-readable labels & 600ms typing coalescing)
  const [undoStack, setUndoStack] = useState<Array<{ project: AppProject; label: string }>>([]);
  const [redoStack, setRedoStack] = useState<Array<{ project: AppProject; label: string }>>([]);
  const lastUndoCoalesceRef = useRef<{ at: number; targetKey: string; structSig: string }>({
    at: 0,
    targetKey: '',
    structSig: ''
  });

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
  const previewReqSeqRef = useRef<number>(0);
  const openAppReqSeqRef = useRef<number>(0);
  const saveSeqRef = useRef<number>(0);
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
      const seq = ++saveSeqRef.current;
      try {
        await desktopAPI.saveApp(pending);
        if (seq === saveSeqRef.current) setSaveStatus('saved');
      } catch {
        if (seq === saveSeqRef.current) setSaveStatus('error');
      }
    } else {
      setSaveStatus('saved');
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

  const refreshCustomTemplates = useCallback(async () => {
    if (!desktopAPI.isDesktop()) return;
    try {
      const list = await desktopAPI.listTemplates();
      setCustomTemplates(Array.isArray(list) ? list : []);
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
    const seq = ++previewReqSeqRef.current;
    setPreviewLoading(true);
    try {
      const target = forceDemo || !url ? `sample:${starterKit}` : url;
      const data = await desktopAPI.fetchPreviewData(target);
      if (seq === previewReqSeqRef.current) {
        if (!forceDemo && url && !data.live && starterKit && starterKit !== 'modern-shop') {
          const kitSample = await desktopAPI.fetchPreviewData(`sample:${starterKit}`).catch(() => data);
          if (seq === previewReqSeqRef.current) {
            setPreviewData({ ...kitSample, notice: data.notice || kitSample.notice });
          }
        } else {
          setPreviewData(data);
        }
      }
    } catch {
      const kitSample = await desktopAPI.fetchPreviewData(`sample:${starterKit || 'modern-shop'}`).catch(() => EMPTY_PREVIEW);
      if (seq === previewReqSeqRef.current) {
        setPreviewData(kitSample);
      }
    } finally {
      if (seq === previewReqSeqRef.current) {
        setPreviewLoading(false);
      }
    }
  }, []);

  const projectMediaMap = React.useMemo(() => {
    const out: Record<string, string> = {};
    for (const item of projectMedia) {
      out[item.asset_ref] = item.data_url;
    }
    return out;
  }, [projectMedia]);

  const clearProjectMedia = useCallback(() => {
    setProjectMedia([]);
  }, []);

  const refreshProjectMedia = useCallback(async (slugOverride?: string) => {
    const slug = slugOverride || activeProject?.slug;
    if (!slug || !desktopAPI.isDesktop()) {
      setProjectMedia([]);
      return;
    }
    try {
      const items = await desktopAPI.listProjectMedia(slug);
      setProjectMedia(Array.isArray(items) ? items : []);
    } catch {
      setProjectMedia([]);
    }
  }, [activeProject?.slug]);

  const openAppBySlug = useCallback(
    async (slug: string, targetStep: StudioStep = 'design', targetScreenId?: string): Promise<boolean> => {
      const openSeq = ++openAppReqSeqRef.current;
      ++saveSeqRef.current;
      await flushPendingAutosave();
      setProjectMedia([]);
      setSnapshots([]);
      setPreviewData(EMPTY_PREVIEW);
      setActiveSystemScreen(null);
      try {
        const proj = await desktopAPI.getApp(slug);
        if (openSeq !== openAppReqSeqRef.current) return false;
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
        const [snaps, mediaItems] = await Promise.all([
          desktopAPI.listSnapshots(slug).catch(() => []),
          desktopAPI.listProjectMedia(slug).catch(() => []),
          loadPreviewForProject(proj.source.wp_url, proj.starter_kit, isSample)
        ]);
        if (openSeq !== openAppReqSeqRef.current) return false;
        setSnapshots(snaps);
        setProjectMedia(Array.isArray(mediaItems) ? mediaItems : []);
        return true;
      } catch (err) {
        if (openSeq === openAppReqSeqRef.current) {
          notify(err instanceof Error ? err.message: 'Failed to open app');
        }
        return false;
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
        const info = await desktopAPI.getAppInfo();
        if (!mounted) return;
        setAppInfo(info);
        const isDirectStudio = Boolean(info?.initial_view && info.initial_view.startsWith('studio:'));
        const [catRes, pressRes, stRes, secRes, devsRes, tplRes] = await Promise.allSettled([
          desktopAPI.getCatalog(),
          isDirectStudio ? Promise.resolve({ installed: false, sites: [] }) : desktopAPI.listLocalPressSites(),
          desktopAPI.getDaemonStatus(),
          desktopAPI.getSecretStatus(),
          desktopAPI.listCustomDevices(),
          desktopAPI.listTemplates()
        ]);
        if (!mounted) return;

        const bootFailures: string[] = [];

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
        if (tplRes.status === 'fulfilled' && Array.isArray(tplRes.value)) {
          setCustomTemplates(tplRes.value);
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

        const loadAppsSafely = async (): Promise<AppSummary[]> => {
          try {
            const list = await desktopAPI.listApps();
            const safeList = Array.isArray(list) ? list : [];
            if (mounted) setApps(safeList);
            return safeList;
          } catch (err) {
            bootFailures.push(
              err instanceof Error ? err.message : 'Could not connect to the Press2App background service. Click Retry to reconnect.'
            );
            return [];
          }
        };

        const initialView = info?.initial_view || '';
        if (initialView === 'home:onboarding') {
          setHomeTab('workspace');
          await Promise.all([loadAppsSafely(), updatePromise]);
          if (mounted) setOnboardingOpen(true);
        } else if (initialView === 'home:starters') {
          setHomeTab('starters');
          setInitialStarterCategory('all');
          await Promise.all([loadAppsSafely(), updatePromise]);
        } else if (initialView === 'home:my-kits') {
          setHomeTab('starters');
          setInitialStarterCategory('My Kits');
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
            } else if (modeHint === 'tabs') {
              setInitialLeftSection('tabs');
            } else if (modeHint === 'theme') {
              setInitialLeftSection('theme');
            } else if (modeHint === 'site') {
              setInitialLeftSection('site');
            } else if (modeHint === 'blocks') {
              setInitialLeftSection('blocks');
              setInitialAddTab('blocks');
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
            } else if (modeHint === 'drawer-open') {
              setPlayMode(true);
              setInitialDrawerOpen(true);
            } else if (modeHint === 'sys-splash') {
              setActiveSystemScreen('splash');
            } else if (modeHint === 'sys-welcome') {
              setActiveSystemScreen('welcome');
            } else if (modeHint === 'sys-auth') {
              setActiveSystemScreen('auth');
            } else if (modeHint === 'sys-empty') {
              setActiveSystemScreen('empty');
            } else if (modeHint === 'sys-offline') {
              setActiveSystemScreen('offline');
            } else if (modeHint === 'sys-legal') {
              setActiveSystemScreen('legal');
            }
            const [openedOk] = await Promise.all([
              openAppBySlug(slug, targetStep, targetStep === 'publish' ? undefined : targetScreen),
              updatePromise
            ]);
            if (!openedOk) {
              await loadAppsSafely();
            }
            if (modeHint === 'spacing') {
              const openedProj = await desktopAPI.getApp(slug).catch(() => null);
              const firstPick =
                openedProj?.screens?.[0]?.blocks?.find((b) => b.type === 'category_strip') ||
                openedProj?.screens?.[0]?.blocks?.find((b) => b.type === 'hero_slider') ||
                openedProj?.screens?.[0]?.blocks?.[0];
              if (mounted && firstPick) {
                setSelectedBlockId(firstPick.id);
              }
            }
            if (modeHint === 'qr') {
              setQrOpen(true);
              const qst = await desktopAPI.getPreviewQRStatus().catch(() => null);
              if (mounted && qst) setQrState(qst);
            }
          }
        } else {
          const [listNow] = await Promise.all([loadAppsSafely(), updatePromise]);
          if (mounted) {
            try {
              const seen = window.localStorage.getItem('press2app_onboarding_done') === '1';
              if (!seen && Array.isArray(listNow) && listNow.length === 0) {
                setOnboardingOpen(true);
              }
            } catch {
              // ignore storage errors
            }
          }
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
    const seq = ++saveSeqRef.current;
    lastUndoCoalesceRef.current = { at: 0, targetKey: '', structSig: '' };
    const current = activeProject;
    const entry = undoStack[undoStack.length - 1];
    const prev = entry.project;
    setUndoStack((s) => s.slice(0, -1));
    setRedoStack((s) => [...s.slice(-14), { project: current, label: entry.label }]);
    setActiveProject(prev);
    setSaveStatus('saving');
    if (prev.theme.mode === 'dark' || prev.theme.mode === 'light') {
      setPhoneDark(prev.theme.mode === 'dark');
    }
    void desktopAPI
      .saveApp(prev)
      .then((saved) => {
        if (seq !== saveSeqRef.current) return;
        setSaveStatus('saved');
        setActiveProject((cur) => (cur && cur.slug === saved.slug ? saved : cur));
        return refreshApps();
      })
      .then(() => {
        if (seq !== saveSeqRef.current) return;
        notify(entry.label ? `Undid: ${entry.label}` : 'Reverted last change.');
      })
      .catch((err) => {
        if (seq !== saveSeqRef.current) return;
        setSaveStatus('error');
        setActiveProject(current);
        setUndoStack((s) => [...s.slice(-14), entry]);
        setRedoStack((s) => s.slice(0, -1));
        notify(err instanceof Error ? err.message : 'Could not save undo state');
      });
  }, [activeProject, clearPendingAutosave, notify, refreshApps, undoStack]);

  const handleRedo = useCallback(() => {
    if (!activeProject || redoStack.length === 0) return;
    clearPendingAutosave();
    const seq = ++saveSeqRef.current;
    lastUndoCoalesceRef.current = { at: 0, targetKey: '', structSig: '' };
    const current = activeProject;
    const entry = redoStack[redoStack.length - 1];
    const next = entry.project;
    setRedoStack((s) => s.slice(0, -1));
    setUndoStack((s) => [...s.slice(-14), { project: current, label: entry.label }]);
    setActiveProject(next);
    setSaveStatus('saving');
    if (next.theme.mode === 'dark' || next.theme.mode === 'light') {
      setPhoneDark(next.theme.mode === 'dark');
    }
    void desktopAPI
      .saveApp(next)
      .then((saved) => {
        if (seq !== saveSeqRef.current) return;
        setSaveStatus('saved');
        setActiveProject((cur) => (cur && cur.slug === saved.slug ? saved : cur));
        return refreshApps();
      })
      .then(() => {
        if (seq !== saveSeqRef.current) return;
        notify(entry.label ? `Redid: ${entry.label}` : 'Redid last change.');
      })
      .catch((err) => {
        if (seq !== saveSeqRef.current) return;
        setSaveStatus('error');
        setActiveProject(current);
        setRedoStack((s) => [...s.slice(-14), entry]);
        setUndoStack((s) => s.slice(0, -1));
        notify(err instanceof Error ? err.message : 'Could not save redo state');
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
    if (apps.length === 0) {
      void refreshApps();
    }
    setSearchOpen(true);
  }, [apps.length, refreshApps]);

  const handleRetrySave = useCallback(() => {
    if (!activeProject) return;
    clearPendingAutosave();
    const seq = ++saveSeqRef.current;
    setSaveStatus('saving');
    void desktopAPI
      .saveApp(activeProject)
      .then((saved) => {
        if (seq !== saveSeqRef.current) return;
        setSaveStatus('saved');
        setActiveProject((cur) => (cur && cur.slug === saved.slug ? saved : cur));
        notify('Saved changes.');
        return refreshApps();
      })
      .catch((err) => {
        if (seq !== saveSeqRef.current) return;
        setSaveStatus('error');
        notify(err instanceof Error ? err.message : 'Save failed — try again.');
      });
  }, [activeProject, clearPendingAutosave, notify, refreshApps]);

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && searchOpen) {
        e.preventDefault();
        e.stopPropagation();
        closeCommandSearch();
        return;
      }
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
        if (!searchOpen && document.querySelector('[role="dialog"][aria-modal="true"]')) {
          return;
        }
        e.preventDefault();
        if (searchOpen) {
          closeCommandSearch();
        } else {
          openCommandSearch();
        }
        return;
      }
      // Do not hijack native text undo/redo inside editable form fields or behind open modals/popovers
      const activeEl = document.activeElement as HTMLElement | null;
      const tag = activeEl?.tagName?.toLowerCase() || '';
      const isEditable =
        tag === 'input' ||
        tag === 'textarea' ||
        tag === 'select' ||
        Boolean(activeEl?.isContentEditable);
      const modalOrPopoverOpen =
        playMode ||
        searchOpen ||
        qrOpen ||
        updateModalOpen ||
        onboardingOpen ||
        Boolean(
          document.querySelector(
            '[role="dialog"][aria-modal="true"], .modal-backdrop, .photo-picker-popover, .device-popover, .studio-select-menu, [data-nav-icon-picker="true"]'
          )
        );
      if (isEditable || modalOrPopoverOpen || step !== 'design' || !activeProject) return;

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
  }, [
    activeProject,
    closeCommandSearch,
    handleRedo,
    handleUndo,
    onboardingOpen,
    openCommandSearch,
    playMode,
    qrOpen,
    redoStack.length,
    searchOpen,
    step,
    undoStack.length,
    updateModalOpen
  ]);

  const toggleTheme = () => {
    const next: 'light' | 'dark' = resolvedTheme === 'dark' ? 'light': 'dark';
    applyThemeDOM(next);
    if (desktopAPI.isDesktop()) {
      void desktopAPI.setTheme(next).catch(() => {});
    }
  };

  const handleUpdateProject = useCallback(
    (updated: AppProject, label?: string) => {
      if (activeProject) {
        const now = Date.now();
        const editLabel = (label || '').trim();
        const structSig = updated.screens
          .map((s) => `${s.id}:${s.blocks.map((b) => b.id).join(',')}`)
          .join('|');
        const prevStructSig = activeProject.screens
          .map((s) => `${s.id}:${s.blocks.map((b) => b.id).join(',')}`)
          .join('|');
        const targetKey = `${editLabel}|${activeScreenId}|${selectedBlockId || activeSystemScreen || ''}`;
        const prev = lastUndoCoalesceRef.current;
        const canCoalesce =
          now - prev.at <= 600 &&
          prev.targetKey === targetKey &&
          prev.structSig === structSig &&
          prevStructSig === structSig &&
          undoStack.length > 0;
        lastUndoCoalesceRef.current = { at: now, targetKey, structSig };
        if (!canCoalesce) {
          setUndoStack((prevStack) => [
            ...prevStack.slice(-14),
            { project: activeProject, label: editLabel || 'Edit' }
          ]);
        }
        setRedoStack([]);
      }
      setActiveProject(updated);
      setSaveStatus('saving');
      clearPendingAutosave();
      const seq = ++saveSeqRef.current;
      pendingSaveProjectRef.current = updated;
      saveTimer.current = window.setTimeout(() => {
        saveTimer.current = null;
        const toSave = pendingSaveProjectRef.current || updated;
        pendingSaveProjectRef.current = null;
        void desktopAPI
          .saveApp(toSave)
          .then(() => {
            if (seq !== saveSeqRef.current) return;
            setSaveStatus('saved');
            return refreshApps();
          })
          .catch((err) => {
            if (seq !== saveSeqRef.current) return;
            setSaveStatus('error');
            notify(err instanceof Error ? err.message : 'Save failed');
          });
      }, 220);
    },
    [
      activeProject,
      activeScreenId,
      activeSystemScreen,
      clearPendingAutosave,
      notify,
      refreshApps,
      selectedBlockId,
      undoStack.length
    ]
  );

  const handleSkipOnboarding = useCallback(() => {
    try {
      window.localStorage.setItem('press2app_onboarding_done', '1');
    } catch {
      // ignore
    }
    setOnboardingOpen(false);
  }, []);

  const handleCompleteOnboarding = async (res: OnboardingWizardResult) => {
    if (creatingAppRef.current) return;
    creatingAppRef.current = true;
    try {
      const name = pickUniqueAppName(res.name || 'My Mobile App', apps);
      const created = await desktopAPI.createApp({
        name,
        starter_kit: res.starterKit,
        source_mode: res.sourceMode,
        wp_url: res.wpUrl || '',
        press_slug: res.pressSite?.slug || ''
      });
      const styled: AppProject = {
        ...created,
        theme: {
          ...created.theme,
          primary_hex: res.mood.primary_hex,
          dark_hex: res.mood.dark_hex,
          color_style: res.mood.color_style,
          gradient_end_hex: res.mood.gradient_end_hex,
          gradient_angle: res.mood.gradient_angle,
          surface_mood: res.mood.surface_mood,
          mode: res.mood.mode,
          font_preset: res.mood.font_preset,
          radius: res.mood.radius,
          density: res.mood.density
        },
        publish: {
          ...created.publish,
          icon_accent_hex: res.mood.primary_hex
        }
      };
      await desktopAPI.saveApp(styled);
      try {
        window.localStorage.setItem('press2app_onboarding_done', '1');
      } catch {
        // ignore
      }
      setOnboardingOpen(false);
      await refreshApps();
      await openAppBySlug(created.slug, 'design');
      notify(`Created "${styled.name}" with ${res.mood.label} mood.`);
    } finally {
      creatingAppRef.current = false;
    }
  };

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
    const appName = apps.find((a) => a.slug === slug)?.name || slug;
    try {
      await desktopAPI.deleteApp(slug);
      await refreshApps();
      notify(`Deleted "${appName}".`);
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Could not delete app');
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
      notify(`Duplicated into "${cloned.name}".`);
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Could not duplicate app');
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
      notify(`Saved ${pack.files.length} store preview images.`);
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Could not save store preview images');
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
        notify(toastText || `Saved backup "${label}".`);
      } catch (err) {
        lastSnapshotAtRef.current = 0;
        notify(err instanceof Error ? err.message : 'Could not save backup');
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
    await createSnapshotGuarded('Manual save', 'Saved backup point.');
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

  const handleSaveTemplate = async (params: {
    app_slug: string;
    name: string;
    description: string;
    category: string;
    overwrite_slug?: string;
  }) => {
    await flushPendingAutosave();
    const meta = await desktopAPI.saveTemplate(params);
    await refreshCustomTemplates();
    notify(params.overwrite_slug ? `Updated "${meta.name}" in My Kits.` : `Saved "${meta.name}" to My Kits.`);
  };

  const handleDeleteTemplate = async (slug: string) => {
    try {
      await desktopAPI.deleteTemplate(slug);
      setCustomTemplates((prev) => prev.filter((t) => t.slug !== slug));
      notify('Deleted custom starter kit.');
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Could not delete starter kit');
    }
  };

  const handleExportTemplate = async (slug: string): Promise<string | null> => {
    try {
      const res = await desktopAPI.exportTemplateFile(slug);
      if (res?.cancelled) return null;
      const outPath = res.output_path || '';
      const fileName = outPath.split(/[\\/]/).pop() || `${slug}.p2akit.json`;
      notify(`Saved starter kit "${res.name || slug}".`);
      return outPath || fileName;
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Could not export starter kit');
      return null;
    }
  };

  const handleImportTemplate = async () => {
    try {
      const res = await desktopAPI.importTemplateFile();
      if (res?.cancelled) return;
      await refreshCustomTemplates();
      setHomeTab('starters');
      setInitialStarterCategory('My Kits');
      notify(`Imported "${res.name}" into My Kits.`);
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Could not import starter kit');
    }
  };

  const liveRamMB = Math.round((appInfo?.memory_mb || 0) + (daemon?.memory_mb || 0));


  return {
    resolvedTheme,
    bootError,
    setBootNonce,
    appInfo,
    daemon,
    apps,
    starters,
    customTemplates,
    initialStarterCategory,
    blockCatalog,
    sectionPresets,
    localPress,
    secrets,
    updateInfo,
    updateChannel,
    updateModalOpen,
    setUpdateModalOpen,
    onboardingOpen,
    setOnboardingOpen,
    checkingUpdate,
    activeProject,
    setActiveProject,
    homeTab,
    setHomeTab,
    step,
    setStep,
    activeScreenId,
    setActiveScreenId,
    activeSystemScreen,
    setActiveSystemScreen,
    initialDrawerOpen,
    selectedBlockId,
    setSelectedBlockId,
    snapshots,
    setSnapshots,
    projectMedia,
    projectMediaMap,
    clearProjectMedia,
    refreshProjectMedia,
    previewData,
    setPreviewData,
    previewLoading,
    saveStatus,
    playMode,
    setPlayMode,
    demoMode,
    setDemoMode,
    phoneDark,
    setPhoneDark,
    activeDevice,
    allDevices,
    setActiveDeviceId,
    initialDevicePickerOpen,
    initialRightTab,
    initialLeftSection,
    initialAddTab,
    initialPublishTab,
    setInitialPublishTab,
    initialAIPlanPrompt,
    initialDeleteSlug,
    undoStack,
    redoStack,
    qrOpen,
    setQrOpen,
    qrState,
    setQrState,
    searchOpen,
    searchQuery,
    setSearchQuery,
    toastMsg,
    savingSnapshot,
    liveRamMB,
    clearPendingAutosave,
    flushPendingAutosave,
    notify,
    handleAddCustomDevice,
    handleDeleteCustomDevice,
    refreshApps,
    refreshSecrets,
    refreshLocalPress,
    loadPreviewForProject,
    openAppBySlug,
    handleUndo,
    handleRedo,
    closeCommandSearch,
    openCommandSearch,
    handleRetrySave,
    toggleTheme,
    handleUpdateProject,
    handleCreateFromStarter,
    handleCreateFromURL,
    handleCompleteOnboarding,
    handleSkipOnboarding,
    handleDeleteApp,
    handleCloneApp,
    handleTogglePin,
    handleSaveTemplate,
    handleDeleteTemplate,
    handleExportTemplate,
    handleImportTemplate,
    handleCaptureScreenshot,
    handleOpenQR,
    createSnapshotGuarded,
    handleSaveSnapshot,
    handleCheckUpdates,
    handleChangeUpdateChannel
  };
}
