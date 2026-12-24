import React, { Suspense, lazy, useEffect, useMemo, useRef, useState } from 'react';
import {
  AppWindow,
  Camera,
  Cloud,
  FileText,
  LogIn,
  Package,
  Plug,
  Search,
  ShieldCheck,
  Sliders,
  Smartphone,
  Sparkles,
  WifiOff,
  X
} from 'lucide-react';
import { desktopAPI } from './api/bridge';
import type { SystemScreenId } from './types';
import type { PublishTab } from './components/PublishStep';
import { Titlebar } from './components/Titlebar';
import { EMPTY_PREVIEW, useStudioProject } from './hooks/useStudioProject';

const HomeDashboard = lazy(() => import('./components/HomeDashboard').then((m) => ({ default: m.HomeDashboard })));
const ConnectStep = lazy(() => import('./components/ConnectStep').then((m) => ({ default: m.ConnectStep })));
const DesignStudio = lazy(() => import('./components/DesignStudio').then((m) => ({ default: m.DesignStudio })));
const PublishStep = lazy(() => import('./components/PublishStep').then((m) => ({ default: m.PublishStep })));
const QRModal = lazy(() => import('./components/QRModal').then((m) => ({ default: m.QRModal })));
const UpdateModal = lazy(() => import('./components/UpdateModal').then((m) => ({ default: m.UpdateModal })));

export const App: React.FC = () => {
  const {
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
  } = useStudioProject();

  const mainShellRef = useRef<HTMLDivElement | null>(null);
  const anyGlobalModalOpen = Boolean(qrOpen || updateModalOpen || searchOpen);
  const [searchActiveIdx, setSearchActiveIdx] = useState(0);
  const searchListRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    setSearchActiveIdx(0);
  }, [searchOpen, searchQuery]);

  interface QuickSearchEntry {
    id: string;
    label: string;
    meta?: string;
    group: 'Apps' | 'Pages' | 'Built-in Screens' | 'Publish' | 'Quick Actions';
    icon: React.ReactNode;
    onSelect: () => void;
  }

  const quickSearchItems = useMemo<QuickSearchEntry[]>(() => {
    const q = searchQuery.trim().toLowerCase();
    const out: QuickSearchEntry[] = [];

    for (const a of apps) {
      const kitLabel =
        starters.find((k) => k.id === a.starter_kit)?.name ||
        (a.starter_kit.startsWith('custom:')
          ? customTemplates.find((t) => `custom:${t.slug}` === a.starter_kit)?.name || 'Saved Kit'
          : 'Starter Kit');
      if (!q || a.name.toLowerCase().includes(q) || a.slug.toLowerCase().includes(q) || kitLabel.toLowerCase().includes(q)) {
        out.push({
          id: `app:${a.slug}`,
          label: a.name,
          meta: kitLabel,
          group: 'Apps',
          icon: <AppWindow size={13} color="var(--accent)" />,
          onSelect: () => {
            closeCommandSearch();
            void openAppBySlug(a.slug, 'design');
          }
        });
      }
    }

    if (activeProject) {
      for (const s of activeProject.screens) {
        if (!q || s.title.toLowerCase().includes(q) || s.id.toLowerCase().includes(q) || 'page'.includes(q)) {
          out.push({
            id: `page:${s.id}`,
            label: `Page: ${s.title}`,
            meta: activeProject.bottom_tabs.some((bt) => bt.screen_id === s.id) ? 'Tab' : 'Page',
            group: 'Pages',
            icon: <FileText size={13} color="var(--text-muted)" />,
            onSelect: () => {
              setStep('design');
              setActiveSystemScreen(null);
              setActiveScreenId(s.id);
              setSelectedBlockId(null);
              closeCommandSearch();
            }
          });
        }
      }

      const sysItems: Array<{ id: SystemScreenId; label: string; keywords: string; icon: React.ReactNode }> = [
        { id: 'splash', label: 'App Loading (Splash)', keywords: 'splash launch loading screen', icon: <Sparkles size={13} color="var(--accent)" /> },
        { id: 'welcome', label: 'Welcome Slides', keywords: 'welcome onboarding intro slides', icon: <Sliders size={13} color="var(--accent)" /> },
        { id: 'auth', label: 'Login & Sign-Up', keywords: 'login auth sign in sign up register reset password', icon: <LogIn size={13} color="var(--accent)" /> },
        { id: 'empty', label: 'Empty States', keywords: 'empty cart search orders wishlist saved', icon: <Package size={13} color="var(--accent)" /> },
        { id: 'offline', label: 'Offline & 404', keywords: 'offline 404 not found error', icon: <WifiOff size={13} color="var(--accent)" /> },
        { id: 'legal', label: 'Legal & Policies', keywords: 'legal privacy policy terms refunds gdpr cookies 18+ age gate', icon: <ShieldCheck size={13} color="var(--ok)" /> }
      ];
      for (const item of sysItems) {
        if (!q || item.label.toLowerCase().includes(q) || item.keywords.includes(q)) {
          out.push({
            id: `sys:${item.id}`,
            label: item.label,
            meta: 'Built-in Screen',
            group: 'Built-in Screens',
            icon: item.icon,
            onSelect: () => {
              setStep('design');
              setSelectedBlockId(null);
              setActiveSystemScreen(item.id);
              closeCommandSearch();
            }
          });
        }
      }

      const publishItems: Array<{ tab: PublishTab; label: string; keywords: string; icon: React.ReactNode }> = [
        { tab: 'identity', label: '1. App Name & Icon', keywords: 'publish identity name icon bundle id splash', icon: <Smartphone size={13} color="var(--text-muted)" /> },
        { tab: 'android', label: '2. Build & Download', keywords: 'publish build download apk aab ipa cloud expo keystore', icon: <Cloud size={13} color="var(--text-muted)" /> },
        { tab: 'launch', label: '3. Store Checklist & Privacy', keywords: 'publish compliance checklist privacy store apple play gdpr', icon: <ShieldCheck size={13} color="var(--text-muted)" /> },
        { tab: 'ios', label: '4. WordPress Plugin & Updates', keywords: 'publish wordpress plugin bridge updates layout json', icon: <Plug size={13} color="var(--text-muted)" /> }
      ];
      for (const p of publishItems) {
        if (!q || p.label.toLowerCase().includes(q) || p.keywords.includes(q)) {
          out.push({
            id: `pub:${p.tab}`,
            label: p.label,
            meta: '3. Publish',
            group: 'Publish',
            icon: p.icon,
            onSelect: () => {
              setInitialPublishTab(p.tab);
              setStep('publish');
              closeCommandSearch();
            }
          });
        }
      }
    } else if (!q || apps.length === 0) {
      out.push(
        {
          id: 'qa:onboarding',
          label: 'Start Quick Setup Wizard',
          meta: '3-step guided setup',
          group: 'Quick Actions',
          icon: <Sparkles size={13} color="var(--accent)" />,
          onSelect: () => {
            closeCommandSearch();
            setOnboardingOpen(true);
          }
        },
        {
          id: 'qa:starters',
          label: `Browse Starter Kits (${starters.length || 20})`,
          meta: 'Templates',
          group: 'Quick Actions',
          icon: <Package size={13} color="var(--text-muted)" />,
          onSelect: () => {
            closeCommandSearch();
            setHomeTab('starters');
          }
        },
        {
          id: 'qa:settings',
          label: 'Open Settings & Updates',
          meta: 'Settings',
          group: 'Quick Actions',
          icon: <Sliders size={13} color="var(--text-muted)" />,
          onSelect: () => {
            closeCommandSearch();
            setHomeTab('storage');
          }
        }
      );
    }

    return out;
  }, [
    activeProject,
    apps,
    closeCommandSearch,
    customTemplates,
    openAppBySlug,
    searchQuery,
    setActiveScreenId,
    setActiveSystemScreen,
    setHomeTab,
    setInitialPublishTab,
    setOnboardingOpen,
    setSelectedBlockId,
    setStep,
    starters
  ]);

  useEffect(() => {
    if (!searchOpen || !searchListRef.current) return;
    const activeEl = searchListRef.current.querySelector('[data-search-active="true"]') as HTMLElement | null;
    activeEl?.scrollIntoView({ block: 'nearest' });
  }, [searchOpen, searchActiveIdx]);

  useEffect(() => {
    const el = mainShellRef.current as (HTMLDivElement & { inert?: boolean }) | null;
    if (!el) return;
    if (anyGlobalModalOpen) {
      el.setAttribute('inert', '');
    } else {
      el.removeAttribute('inert');
    }
  }, [anyGlobalModalOpen]);

  return (
    <div className="studio-mesh">
      <div
        ref={mainShellRef}
        aria-hidden={anyGlobalModalOpen || undefined}
        style={{ flex: 1, display: 'flex', flexDirection: 'column', minHeight: 0 }}
      >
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
        saveStatus={saveStatus}
        onRetrySave={handleRetrySave}
        savingSnapshot={savingSnapshot}
        onBackHome={() => {
          void (async () => {
            await flushPendingAutosave();
            setActiveProject(null);
            setActiveSystemScreen(null);
            setPreviewData(EMPTY_PREVIEW);
            setSnapshots([]);
            clearProjectMedia();
            void refreshApps();
          })();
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
          customTemplates={customTemplates}
          initialStarterCategory={initialStarterCategory}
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
          onboardingOpen={onboardingOpen}
          onOpenOnboarding={() => setOnboardingOpen(true)}
          onCompleteOnboarding={handleCompleteOnboarding}
          onSkipOnboarding={handleSkipOnboarding}
          onDeleteApp={handleDeleteApp}
          onCloneApp={handleCloneApp}
          onTogglePin={handleTogglePin}
          onSaveAsTemplate={handleSaveTemplate}
          onDeleteTemplate={handleDeleteTemplate}
          onExportTemplate={handleExportTemplate}
          onImportTemplate={handleImportTemplate}
          onRefreshSecrets={refreshSecrets}
          notify={notify}
        />
): (
        <div style={{ flex: 1, display: 'flex', flexDirection: 'column', minHeight: 0 }}>
          {step === 'connect' && (
            <ConnectStep
              key={activeProject.slug}
              project={activeProject}
              localPress={localPress}
              previewData={previewData}
              onUpdateProject={handleUpdateProject}
              onRefreshPreviewData={async (url, kit) => {
                const useDemo = !url;
                setDemoMode(useDemo);
                await loadPreviewForProject(url, kit, useDemo);
              }}
              onRefreshLocalPress={refreshLocalPress}
              onGoDesign={() => setStep('design')}
              onGoPublish={(tab) => {
                setInitialPublishTab(tab || 'identity');
                setStep('publish');
              }}
              notify={notify}
            />
)}

          {step === 'design' && (
            <DesignStudio
              key={activeProject.slug}
              project={activeProject}
              activeScreenId={activeScreenId}
              activeSystemScreen={activeSystemScreen}
              onSelectSystemScreen={setActiveSystemScreen}
              initialDrawerOpen={initialDrawerOpen}
              selectedBlockId={selectedBlockId}
              previewData={previewData}
              previewLoading={previewLoading}
              blockCatalog={blockCatalog}
              sectionPresets={sectionPresets}
              starters={starters}
              snapshots={snapshots}
              projectMedia={projectMedia}
              projectMediaMap={projectMediaMap}
              onRefreshProjectMedia={() => refreshProjectMedia(activeProject.slug)}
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
              onOpenAIAssistants={() => {
                void (async () => {
                  await flushPendingAutosave();
                  setActiveProject(null);
                  setActiveSystemScreen(null);
                  setPreviewData(EMPTY_PREVIEW);
                  setSnapshots([]);
                  clearProjectMedia();
                  setHomeTab('mcp');
                  void refreshApps();
                })();
              }}
              onOpenSettings={() => {
                void (async () => {
                  await flushPendingAutosave();
                  setActiveProject(null);
                  setActiveSystemScreen(null);
                  setPreviewData(EMPTY_PREVIEW);
                  setSnapshots([]);
                  clearProjectMedia();
                  setHomeTab('storage');
                  void refreshApps();
                })();
              }}
              onRefreshLiveData={async () => {
                const useDemo = activeProject.source.mode === 'sample' || !activeProject.source.wp_url;
                setDemoMode(useDemo);
                await loadPreviewForProject(activeProject.source.wp_url, activeProject.starter_kit, useDemo);
              }}
              onCreateSnapshot={async (label) => {
                await createSnapshotGuarded(label, `Saved backup "${label}".`);
              }}
              onRestoreSnapshot={async (id) => {
                clearPendingAutosave();
                try {
                  const restored = await desktopAPI.restoreSnapshot(activeProject.slug, id);
                  setActiveProject(restored);
                  const snaps = await desktopAPI.listSnapshots(activeProject.slug).catch(() => snapshots);
                  setSnapshots(snaps);
                  void refreshApps();
                  notify('Restored backup.');
                } catch (err) {
                  notify(err instanceof Error ? err.message: 'Could not restore backup');
                  throw err;
                }
              }}
              onDeleteSnapshot={async (id) => {
                try {
                  await desktopAPI.deleteSnapshot(activeProject.slug, id);
                  setSnapshots((prev) => prev.filter((s) => s.id !== id));
                  notify('Deleted backup.');
                } catch (err) {
                  notify(err instanceof Error ? err.message: 'Could not delete backup');
                  throw err;
                }
              }}
              onSaveAsTemplate={handleSaveTemplate}
              customTemplates={customTemplates}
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
              key={activeProject.slug}
              project={activeProject}
              localPress={localPress}
              initialTab={initialPublishTab}
              onUpdateProject={handleUpdateProject}
              onFlushSave={flushPendingAutosave}
              onRefreshLocalPress={refreshLocalPress}
              onGoConnect={() => setStep('connect')}
              onOpenSplashDesigner={() => {
                setSelectedBlockId(null);
                setActiveSystemScreen('splash');
                setStep('design');
              }}
              onOpenLegalDesigner={() => {
                setSelectedBlockId(null);
                setActiveSystemScreen('legal');
                setStep('design');
              }}
              onOpenDesignBlock={(screenId, blockId) => {
                setActiveSystemScreen(null);
                if (screenId) setActiveScreenId(screenId);
                setSelectedBlockId(blockId || null);
                setStep('design');
              }}
              notify={notify}
            />
)}
        </div>
)}
      </Suspense>
      </div>

      {/* On-Demand LAN QR Preview Modal */}
      <Suspense fallback={null}>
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
              Quick Search
            </span>
            <div style={{ padding: 12, borderBottom: '1px solid var(--glass-border)', display: 'flex', alignItems: 'center', gap: 8 }}>
              <Search size={14} color="var(--text-soft)" style={{ flexShrink: 0 }} />
              <input
                className="input"
                aria-label="Jump to an app, page, or built-in screen"
                placeholder="Jump to an app, page, or built-in screen..."
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === 'ArrowDown') {
                    e.preventDefault();
                    if (quickSearchItems.length > 0) {
                      setSearchActiveIdx((idx) => (idx + 1) % quickSearchItems.length);
                    }
                  } else if (e.key === 'ArrowUp') {
                    e.preventDefault();
                    if (quickSearchItems.length > 0) {
                      setSearchActiveIdx((idx) => (idx - 1 + quickSearchItems.length) % quickSearchItems.length);
                    }
                  } else if (e.key === 'Enter') {
                    const target = quickSearchItems[searchActiveIdx];
                    if (target) {
                      e.preventDefault();
                      target.onSelect();
                    }
                  } else if (e.key === 'Escape') {
                    e.preventDefault();
                    closeCommandSearch();
                  }
                }}
                autoFocus
              />
              <button
                type="button"
                className="btn btn-ghost btn-icon-sm"
                onClick={closeCommandSearch}
                title="Close search (Esc)"
                aria-label="Close search"
              >
                <X size={15} />
              </button>
            </div>
            <div
              ref={searchListRef}
              role="listbox"
              aria-label="Quick search results"
              style={{ padding: 10, maxHeight: 320, overflowY: 'auto', display: 'flex', flexDirection: 'column', gap: 3 }}
            >
              {quickSearchItems.length === 0 ? (
                <div style={{ padding: '24px 12px', textAlign: 'center', fontSize: 12, color: 'var(--text-soft)' }}>
                  No matching apps, pages, or built-in screens
                </div>
              ) : (
                quickSearchItems.map((item, idx) => {
                  const prevGroup = idx > 0 ? quickSearchItems[idx - 1].group : null;
                  const showHeader = prevGroup !== item.group;
                  const isActive = idx === searchActiveIdx;
                  return (
                    <React.Fragment key={item.id}>
                      {showHeader && (
                        <div
                          className="micro-heading"
                          style={{ padding: `${idx === 0 ? 2 : 7}px 6px 2px`, fontSize: 9.5 }}
                        >
                          {item.group}
                        </div>
                      )}
                      <button
                        type="button"
                        role="option"
                        aria-selected={isActive}
                        data-search-active={isActive ? 'true' : undefined}
                        className={`outline-item ${isActive ? 'active' : ''}`}
                        onMouseEnter={() => setSearchActiveIdx(idx)}
                        onClick={item.onSelect}
                      >
                        <span style={{ display: 'inline-flex', flexShrink: 0 }}>{item.icon}</span>
                        <span style={{ fontWeight: item.group === 'Apps' ? 600 : 500, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                          {item.label}
                        </span>
                        {item.meta && (
                          <span style={{ marginLeft: 'auto', fontSize: 10.5, color: 'var(--text-soft)', flexShrink: 0 }}>
                            {item.meta}
                          </span>
                        )}
                      </button>
                    </React.Fragment>
                  );
                })
              )}
            </div>
            <div
              style={{
                padding: '7px 12px',
                borderTop: '1px solid var(--glass-border)',
                background: 'var(--recessed-bg)',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'space-between',
                fontSize: 10.5,
                color: 'var(--text-soft)'
              }}
            >
              <span>↑↓ Navigate · Enter Open · Esc Close</span>
              <span>{quickSearchItems.length} {quickSearchItems.length === 1 ? 'result' : 'results'}</span>
            </div>
          </div>
        </div>
)}

      {toastMsg && (
        <div className="toast" role="status" aria-live="polite">
          <Camera
            size={12}
            style={{
              marginRight: 6,
              verticalAlign: -1,
              display: toastMsg.includes('store preview images') || toastMsg.includes('Captured') ? 'inline' : 'none'
            }}
          />
          {toastMsg}
        </div>
)}
    </div>
);
};

export default App;
