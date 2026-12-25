import type { DeviceModel } from '../data/devices';
import type {
  AIChatResponse,
  AIFixErrorResponse,
  AITestConnectionResponse,
  AndroidBuildState,
  AndroidToolchainStatus,
  AppInfo,
  AppProject,
  AppSummary,
  AppTag,
  BlockCatalogItem,
  BridgeGenerateResult,
  BridgeInstallLocalResult,
  CloudAccountStatus,
  CloudBuildState,
  CloudLoginStartResult,
  CloudSigningSetupResult,
  ComplianceReport,
  CustomIconInfo,
  CustomTemplateMeta,
  DaemonStatusInfo,
  DiagnosisResult,
  DiscoverAIModelsResponse,
  ExportResult,
  LocalPressDiscoveryResult,
  MCPEditorConnectResult,
  MCPEditorStatus,
  OllamaModelsResponse,
  PressDualStatusResult,
  PreviewData,
  PreviewQRState,
  ProjectMediaItem,
  ScreenshotResult,
  SecretStatusResult,
  SectionPresetMeta,
  SnapshotMeta,
  StagedUpdateResult,
  StarterKitMeta,
  StoreScreenshotPackResult,
  TemplateExportResult,
  UIResult,
  UpdateCheckResult,
  WPLegalDiscoveryResult,
  WPMediaItem
} from '../types';

declare global {
  interface Window {
    go?: {
      main?: {
        App?: Record<string, (...args: unknown[]) => Promise<unknown>>;
      };
    };
  }
}

function wailsApp(): Record<string, (...args: unknown[]) => Promise<unknown>> | undefined {
  return window.go?.main?.App;
}

async function invoke<T>(method: string, ...args: unknown[]): Promise<T> {
  const api = wailsApp();
  if (!api || typeof api[method] !== 'function') {
    throw new Error('Press2App is still starting up. Please try again in a moment.');
  }
  const res = (await api[method](...args)) as UIResult<T>;
  if (!res || !res.ok) {
    const msg = res?.error?.message || 'Something went wrong completing that action. Please try again.';
    const hint = res?.error?.hint ? ` ${res.error.hint}` : '';
    throw new Error(msg + hint);
  }
  return res.data as T;
}

export const desktopAPI = {
  isDesktop: () => Boolean(wailsApp()),

  windowMinimize: () => {
    void wailsApp()?.WindowMinimize?.();
  },
  windowToggleMaximize: async (): Promise<boolean> => {
    const fn = wailsApp()?.WindowToggleMaximize;
    return fn ? Boolean(await fn()) : false;
  },
  windowClose: () => {
    void wailsApp()?.WindowClose?.();
  },

  getAppInfo: () => invoke<AppInfo>('GetAppInfo'),
  getDaemonStatus: () => invoke<DaemonStatusInfo>('GetDaemonStatus'),
  setTheme: (theme: 'light' | 'dark' | 'system') => invoke<{ theme: string }>('SetTheme', theme),
  listCustomDevices: () => invoke<DeviceModel[]>('ListCustomDevices'),
  saveCustomDevices: (devices: DeviceModel[]) => invoke<DeviceModel[]>('SaveCustomDevices', devices),
  syncNativeTitlebar: (pref: string, resolved: string) =>
    invoke<{ synced: boolean }>('SyncNativeTitlebar', pref, resolved),
  openFolder: (path: string) => invoke<{ opened: string }>('OpenFolder', path),
  openURL: (url: string) => invoke<{ opened: string }>('OpenURL', url),

  getCatalog: () =>
    invoke<{ starters: StarterKitMeta[]; blocks: BlockCatalogItem[]; section_presets?: SectionPresetMeta[] }>(
      'GetStarterCatalog'
    ),
  listLocalPressSites: () => invoke<LocalPressDiscoveryResult>('DiscoverLocalPressSites'),
  diagnoseWordPress: (url: string) => invoke<DiagnosisResult>('DiagnoseWordPress', url),
  fetchPreviewData: (url: string) => invoke<PreviewData>('FetchPreviewData', url),

  listApps: () => invoke<AppSummary[]>('ListApps'),
  getApp: (slug: string) => invoke<AppProject>('GetApp', slug),
  createApp: (params: {
    slug?: string;
    name: string;
    starter_kit: string;
    source_mode: string;
    wp_url?: string;
    press_slug?: string;
  }) => invoke<AppProject>('CreateApp', params),
  saveApp: (project: AppProject) => invoke<AppProject>('SaveApp', project),
  deleteApp: (slug: string) => invoke<{ deleted: string }>('DeleteApp', slug),
  cloneApp: (sourceSlug: string, targetName: string) =>
    invoke<AppProject>('CloneApp', sourceSlug, targetName),
  updateAppMeta: (params: {
    slug: string;
    name?: string;
    pinned?: boolean;
    group?: string;
    tags?: AppTag[];
  }) => invoke<AppProject>('UpdateAppMeta', params),
  setAppLock: (slug: string, locked: boolean) => invoke<AppProject>('SetAppLock', slug, locked),
  setScreenLock: (slug: string, screenId: string, locked: boolean) =>
    invoke<AppProject>('SetScreenLock', slug, screenId, locked),

  listSnapshots: (slug: string) => invoke<SnapshotMeta[]>('ListSnapshots', slug),
  createSnapshot: (slug: string, label: string) => invoke<SnapshotMeta>('CreateSnapshot', slug, label),
  restoreSnapshot: (slug: string, snapshotId: string) =>
    invoke<AppProject>('RestoreSnapshot', slug, snapshotId),
  deleteSnapshot: (slug: string, snapshotId: string) =>
    invoke<{ deleted: string }>('DeleteSnapshot', slug, snapshotId),

  exportExpoProject: (params: {
    slug: string;
    output_dir?: string;
    include_ci: boolean;
    include_eas: boolean;
  }) => invoke<ExportResult>('ExportExpoProject', params),

  generateBridgeZip: (outputPath = '') => invoke<BridgeGenerateResult>('GenerateBridgeZip', outputPath),
  installBridgeToLocalPress: (pressSlug: string) =>
    invoke<BridgeInstallLocalResult>('InstallBridgeToLocalPress', pressSlug),
  checkAppCompliance: (slug: string, exportDir = '') =>
    invoke<ComplianceReport>('CheckAppCompliance', slug, exportDir),

  getSecretStatus: () => invoke<SecretStatusResult>('GetSecretStatus'),
  setSecret: (provider: string, value: string) => invoke<SecretStatusResult>('SetSecret', provider, value),
  deleteSecret: (provider: string) => invoke<SecretStatusResult>('DeleteSecret', provider),

  getPreviewQRStatus: () => invoke<PreviewQRState>('GetPreviewQRStatus'),
  startPreviewQR: (slug: string) => invoke<PreviewQRState>('StartPreviewQR', slug),
  stopPreviewQR: () => invoke<PreviewQRState>('StopPreviewQR'),
  restartPreviewQRClean: (slug: string) => invoke<PreviewQRState>('RestartPreviewQRClean', slug),

  runAIChat: (payload: {
    request_id?: string;
    slug: string;
    screen_id?: string;
    provider: string;
    model?: string;
    reasoning_effort?: 'low' | 'medium' | 'high';
    mode: 'plan' | 'build';
    prompt: string;
  }) => invoke<AIChatResponse>('RunAIChat', payload),
  applyAIPlan: (payload: { slug: string; label?: string; ops: Array<Record<string, unknown>> }) =>
    invoke<AIChatResponse>('ApplyAIPlan', payload),
  cancelAIRequest: (requestId: string) => invoke<{ cancelled: boolean }>('CancelAIRequest', requestId),
  fixErrorWithAI: (payload: {
    slug: string;
    provider?: string;
    model?: string;
    source: string;
    logs: string;
    attempt: number;
  }) => invoke<AIFixErrorResponse>('FixErrorWithAI', payload),
  testAIConnection: (provider: string, model = '') =>
    invoke<AITestConnectionResponse>('TestAIConnection', provider, model),
  discoverOllamaModels: () => invoke<OllamaModelsResponse>('DiscoverOllamaModels'),
  discoverAIModels: (provider: string) => invoke<DiscoverAIModelsResponse>('DiscoverAIModels', provider),

  listMCPEditors: () => invoke<MCPEditorStatus[]>('ListMCPEditors'),
  connectMCPEditor: (editorId: string) => invoke<MCPEditorConnectResult>('ConnectMCPEditor', editorId),
  getPressDualStatus: () => invoke<PressDualStatusResult>('GetPressDualStatus'),

  pickAndSetCustomIcon: (slug: string) => invoke<CustomIconInfo>('PickAndSetCustomIcon', slug),
  getCustomIcon: (slug: string) => invoke<CustomIconInfo>('GetCustomIcon', slug),
  clearCustomIcon: (slug: string) => invoke<CustomIconInfo>('ClearCustomIcon', slug),
  pickKeystoreFile: () => invoke<{ cancelled: boolean; path: string }>('PickKeystoreFile'),
  pickAndImportProjectMedia: (slug: string) => invoke<ProjectMediaItem>('PickAndImportProjectMedia', slug),
  listProjectMedia: (slug: string) => invoke<ProjectMediaItem[]>('ListProjectMedia', slug),
  deleteProjectMedia: (slug: string, filename: string) =>
    invoke<{ deleted: string }>('DeleteProjectMedia', slug, filename),
  fetchWordPressMedia: (wpURL: string) => invoke<WPMediaItem[]>('FetchWordPressMedia', wpURL),
  discoverWordPressLegalPages: (wpURL: string) =>
    invoke<WPLegalDiscoveryResult>('DiscoverWordPressLegalPages', wpURL),
  fetchWordPressLegalPagePreview: (wpURL: string, wpSlug: string, pageId = 0) =>
    invoke<{ page_id: number; slug: string; title: string; url: string; body_text: string }>(
      'FetchWordPressLegalPagePreview',
      wpURL,
      wpSlug,
      pageId
    ),
  captureAppScreenshot: (slug: string, screenId: string, theme: 'light' | 'dark') =>
    invoke<ScreenshotResult>('CaptureAppScreenshot', slug, screenId, theme),
  exportStoreScreenshots: (slug: string, theme: 'light' | 'dark') =>
    invoke<StoreScreenshotPackResult>('ExportStoreScreenshots', slug, theme),
  openInVSCode: (folderPath: string) => invoke<{ opened: string; editor: string }>('OpenInVSCode', folderPath),

  checkForUpdates: (force = false) => invoke<UpdateCheckResult>('CheckForUpdates', force),
  getUpdateChannel: () => invoke<{ channel: 'stable' | 'beta' }>('GetUpdateChannel'),
  setUpdateChannel: (channel: 'stable' | 'beta') => invoke<{ channel: 'stable' | 'beta' }>('SetUpdateChannel', channel),
  stageUpdate: (releaseBaseURL: string, assetName = '') =>
    invoke<StagedUpdateResult>('StageUpdate', releaseBaseURL, assetName),
  launchStagedInstaller: (stagedPath: string) =>
    invoke<{ launched: string }>('LaunchStagedInstaller', stagedPath),
  checkAndroidToolchain: () => invoke<AndroidToolchainStatus>('CheckAndroidToolchain'),
  startAndroidBuild: (slug: string, format: 'apk' | 'aab', debug: boolean) =>
    invoke<AndroidBuildState>('StartAndroidBuild', slug, format, debug),
  getAndroidBuildStatus: () => invoke<AndroidBuildState>('GetAndroidBuildStatus'),
  cancelAndroidBuild: () => invoke<AndroidBuildState>('CancelAndroidBuild'),

  getCloudAccountStatus: (force = false) => invoke<CloudAccountStatus>('GetCloudAccountStatus', force),
  startCloudBrowserLogin: () => invoke<CloudLoginStartResult>('StartCloudBrowserLogin'),
  logoutCloudAccount: () => invoke<CloudAccountStatus>('LogoutCloudAccount'),
  startCloudBuild: (slug: string, platform: 'android' | 'ios', profile: 'preview' | 'production') =>
    invoke<CloudBuildState>('StartCloudBuild', slug, platform, profile),
  getCloudBuildStatus: () => invoke<CloudBuildState>('GetCloudBuildStatus'),
  refreshCloudBuildStatus: () => invoke<CloudBuildState>('RefreshCloudBuildStatus'),
  cancelCloudBuild: () => invoke<CloudBuildState>('CancelCloudBuild'),
  openCloudSigningSetup: (slug: string, platform: 'android' | 'ios', profile: 'preview' | 'production') =>
    invoke<CloudSigningSetupResult>('OpenCloudSigningSetup', slug, platform, profile),

  saveTemplate: (params: {
    app_slug: string;
    name: string;
    description?: string;
    category?: string;
    overwrite_slug?: string;
  }) => invoke<CustomTemplateMeta>('SaveTemplate', params),
  listTemplates: () => invoke<CustomTemplateMeta[]>('ListTemplates'),
  deleteTemplate: (slug: string) => invoke<{ deleted: string }>('DeleteTemplate', slug),
  exportTemplateFile: (slug: string) => invoke<TemplateExportResult>('ExportTemplateFile', slug),
  importTemplateFile: () => invoke<CustomTemplateMeta & { cancelled?: boolean }>('ImportTemplateFile'),

  signalBenchViewReady: (view: string) => invoke<{ signaled: boolean }>('SignalBenchViewReady', view)
};
