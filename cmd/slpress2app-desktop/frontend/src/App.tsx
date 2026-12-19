import React, { Suspense, lazy } from 'react';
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
    blockCatalog,
    sectionPresets,
    localPress,
    secrets,
    updateInfo,
    updateChannel,
    updateModalOpen,
    setUpdateModalOpen,
    checkingUpdate,
    activeProject,
    setActiveProject,
    homeTab,
    setHomeTab,
    step,
    setStep,
    activeScreenId,
    setActiveScreenId,
    selectedBlockId,
    setSelectedBlockId,
    snapshots,
    setSnapshots,
    previewData,
    setPreviewData,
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
    handleDeleteApp,
    handleCloneApp,
    handleTogglePin,
    handleCaptureScreenshot,
    handleOpenQR,
    createSnapshotGuarded,
    handleSaveSnapshot,
    handleCheckUpdates,
    handleChangeUpdateChannel
  } = useStudioProject();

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
