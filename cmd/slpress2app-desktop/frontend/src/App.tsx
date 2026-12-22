import React, { Suspense, lazy, useEffect, useRef } from 'react';
import { Camera, X } from 'lucide-react';
import { desktopAPI } from './api/bridge';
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
              <input
                className="input"
                aria-label="Jump to an app or page"
                placeholder="Jump to an app or page..."
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                autoFocus
              />
              <button
                type="button"
                className="btn btn-ghost btn-icon"
                onClick={closeCommandSearch}
                title="Close search (Esc)"
                aria-label="Close search"
              >
                <X size={15} />
              </button>
            </div>
            <div style={{ padding: 10, maxHeight: 280, overflowY: 'auto', display: 'flex', flexDirection: 'column', gap: 3 }}>
              {apps
                .filter((a) => !searchQuery || a.name.toLowerCase().includes(searchQuery.toLowerCase()))
                .map((a) => {
                  const kitLabel =
                    starters.find((k) => k.id === a.starter_kit)?.name ||
                    (a.starter_kit.startsWith('custom:')
                      ? customTemplates.find((t) => `custom:${t.slug}` === a.starter_kit)?.name || 'Saved Kit'
                      : 'Starter Kit');
                  return (
                    <button
                      key={a.slug}
                      className="outline-item"
                      onClick={() => {
                        closeCommandSearch();
                        void openAppBySlug(a.slug, 'design');
                      }}
                    >
                      <strong>{a.name}</strong>
                      <span style={{ marginLeft: 'auto', fontSize: 11, color: 'var(--text-soft)' }}>{kitLabel}</span>
                    </button>
                  );
                })}
              {activeProject &&
                activeProject.screens
                  .filter((s) => !searchQuery || s.title.toLowerCase().includes(searchQuery.toLowerCase()))
                  .map((s) => (
                    <button
                      key={s.id}
                      className="outline-item"
                      onClick={() => {
                        setStep('design');
                        setActiveSystemScreen(null);
                        setActiveScreenId(s.id);
                        closeCommandSearch();
                      }}
                    >
                      <span>Page: {s.title}</span>
                    </button>
                  ))}
              {!activeProject && (!searchQuery.trim() || apps.length === 0) && (
                <>
                  <div className="micro-heading" style={{ padding: '4px 6px 2px', fontSize: 9.5 }}>
                    Quick Actions
                  </div>
                  <button
                    type="button"
                    className="outline-item"
                    onClick={() => {
                      closeCommandSearch();
                      setOnboardingOpen(true);
                    }}
                  >
                    <strong>Start Quick Setup Wizard</strong>
                    <span style={{ marginLeft: 'auto', fontSize: 11, color: 'var(--text-soft)' }}>3-step guided setup</span>
                  </button>
                  <button
                    type="button"
                    className="outline-item"
                    onClick={() => {
                      closeCommandSearch();
                      setHomeTab('starters');
                    }}
                  >
                    <strong>Browse Starter Kits ({starters.length || 20})</strong>
                    <span style={{ marginLeft: 'auto', fontSize: 11, color: 'var(--text-soft)' }}>Templates</span>
                  </button>
                  <button
                    type="button"
                    className="outline-item"
                    onClick={() => {
                      closeCommandSearch();
                      setHomeTab('storage');
                    }}
                  >
                    <strong>Open Settings &amp; Updates</strong>
                    <span style={{ marginLeft: 'auto', fontSize: 11, color: 'var(--text-soft)' }}>Settings</span>
                  </button>
                </>
              )}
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
