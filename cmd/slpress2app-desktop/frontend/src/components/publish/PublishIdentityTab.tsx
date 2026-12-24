import React, { useEffect, useState } from 'react';
import {
  AlertTriangle,
  Camera,
  FolderOpen,
  ImagePlus,
  Smartphone,
  Trash2
} from 'lucide-react';
import type {
  AppProject,
  CustomIconInfo,
  StoreScreenshotPackResult
} from '../../types';
import { desktopAPI } from '../../api/bridge';
import { applyAppRename, computeMonogram } from '../../utils/projectNaming';
import { contrastRatio, deriveDarkHex, pickContrastInk } from '../../utils/themeColor';

const BUNDLE_ID_RE = /^[a-zA-Z][a-zA-Z0-9_]*(\.[a-zA-Z][a-zA-Z0-9_]*)+$/;
const HEX_COLOR_RE = /^#[0-9a-fA-F]{6}$/;

export interface PublishIdentityTabProps {
  project: AppProject;
  onUpdateProject: (updated: AppProject, label?: string) => void;
  onOpenSplashDesigner?: () => void;
  onAppendLog: (line: string) => void;
  notify: (msg: string) => void;
}

export const PublishIdentityTab: React.FC<PublishIdentityTabProps> = ({
  project,
  onUpdateProject,
  onOpenSplashDesigner,
  onAppendLog,
  notify
}) => {
  const [customIcon, setCustomIcon] = useState<CustomIconInfo | null>(null);
  const [iconBusy, setIconBusy] = useState(false);
  const [confirmResetIcon, setConfirmResetIcon] = useState(false);
  const [shotBusy, setShotBusy] = useState(false);
  const [shotPack, setShotPack] = useState<StoreScreenshotPackResult | null>(null);
  const [bundleIdDraft, setBundleIdDraft] = useState(project.publish.bundle_id || '');
  const [splashBgDraft, setSplashBgDraft] = useState(project.publish.splash_bg || '#090E17');

  useEffect(() => {
    setBundleIdDraft(project.publish.bundle_id || '');
  }, [project.slug, project.publish.bundle_id]);

  useEffect(() => {
    setSplashBgDraft(project.publish.splash_bg || '#090E17');
  }, [project.slug, project.publish.splash_bg]);

  useEffect(() => {
    setCustomIcon(null);
    setShotPack(null);
    if (!desktopAPI.isDesktop()) return;
    let active = true;
    void desktopAPI
      .getCustomIcon(project.slug)
      .then((info) => {
        if (active) setCustomIcon(info);
      })
      .catch(() => {});
    return () => {
      active = false;
    };
  }, [project.slug, project.publish.custom_icon_path]);

  const bundleIdInvalid = bundleIdDraft.trim() === '' || !BUNDLE_ID_RE.test(bundleIdDraft.trim());
  const bundleIdDefaultWarn = !bundleIdInvalid && bundleIdDraft.trim().toLowerCase().startsWith('com.sleeklocal.');
  const splashBgInvalid = !HEX_COLOR_RE.test(splashBgDraft.trim());
  const accent = project.publish.icon_accent_hex || project.theme.primary_hex || '#0284C7';
  const splashBg = HEX_COLOR_RE.test((project.publish.splash_bg || '').trim())
    ? (project.publish.splash_bg || '#0A0B0E').trim()
    : '#0A0B0E';
  const splashIsDark = pickContrastInk(splashBg) === '#FFFFFF';
  const splashMonogramColor =
    splashIsDark && contrastRatio(accent, splashBg) < 4.5
      ? (project.theme.dark_hex && contrastRatio(project.theme.dark_hex, splashBg) >= 4.5
          ? project.theme.dark_hex
          : deriveDarkHex(accent))
      : accent;
  const splashCaptionColor = splashIsDark ? 'rgba(241,242,244,0.72)' : 'rgba(15,23,42,0.68)';
  const splashNameColor = splashIsDark ? '#F1F2F4' : '#0F172A';
  const rawInitials = (project.publish.icon_initials || '').trim();
  const initials =
    rawInitials && !/^\d+$/.test(rawInitials) ? rawInitials.toUpperCase() : computeMonogram(project.name);

  const setLogs = (fn: (prev: string[]) => string[]) => {
    const out = fn([]);
    out.forEach((line) => onAppendLog(line));
  };

  const handleUploadCustomIcon = async () => {
    setIconBusy(true);
    try {
      const info = await desktopAPI.pickAndSetCustomIcon(project.slug);
      if (info.cancelled) return;
      setCustomIcon(info);
      setLogs((prev) => [
...prev,
        `Uploaded custom app icon (${info.width}×${info.height}) — will be resized automatically for iPhone and Android.`
      ]);
      onUpdateProject(
        {...project, publish: {...project.publish, custom_icon_path: 'assets/source-icon.png' } },
        'Uploaded custom app icon'
);
      notify(info.warning ? `Uploaded icon (${info.width}×${info.height}). ${info.warning}`: `Uploaded ${info.width}×${info.height} app icon.`);
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Icon upload failed');
    } finally {
      setIconBusy(false);
    }
  };

  const handleClearCustomIcon = async () => {
    setIconBusy(true);
    try {
      const info = await desktopAPI.clearCustomIcon(project.slug);
      setCustomIcon(info);
      onUpdateProject(
        {...project, publish: {...project.publish, custom_icon_path: '' } },
        'Cleared custom app icon'
);
      notify('Reverted to letter app icon.');
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Could not clear icon');
    } finally {
      setIconBusy(false);
    }
  };

  const handleExportStoreScreenshots = async () => {
    setShotBusy(true);
    try {
      const theme = project.theme.mode === 'dark' ? 'dark': 'light';
      const pack = await desktopAPI.exportStoreScreenshots(project.slug, theme);
      setShotPack(pack);
      setLogs((prev) => [
...prev,
        `Saved ${pack.files.length} App Store & Google Play preview images to ${pack.output_dir}`
      ]);
      notify(`Saved ${pack.files.length} App Store & Google Play preview images.`);
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Screenshot pack export failed');
    } finally {
      setShotBusy(false);
    }
  };

  return (
            <div className="bento-grid-12">
              {/* Top-Left (col-span-5): Store Identity & Custom Icon Uploader */}
              <div className="bento-tile bento-col-5" style={{ justifyContent: 'space-between' }}>
                <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                    <span className="micro-heading">App Name, Address &amp; Icon</span>
                    <span className="badge badge-ok" style={{ fontSize: 10 }}>Auto-Sized for Stores</span>
                  </div>
                  <div>
                    <label className="field-label" htmlFor="publish-app-name-input">App Display Name</label>
                    <input
                      id="publish-app-name-input"
                      className="input"
                      maxLength={80}
                      value={project.name}
                      onChange={(e) => onUpdateProject(applyAppRename(project, e.target.value), 'Updated app name')}
                    />
                  </div>
                  <div>
                    <label className="field-label" htmlFor="publish-bundle-id-input">Store App ID (e.g. com.yourstore.app)</label>
                    <input
                      id="publish-bundle-id-input"
                      className="input mono"
                      maxLength={128}
                      value={bundleIdDraft}
                      aria-invalid={bundleIdInvalid}
                      onChange={(e) => {
                        const nextVal = e.target.value.slice(0, 128);
                        setBundleIdDraft(nextVal);
                        if (BUNDLE_ID_RE.test(nextVal.trim())) {
                          onUpdateProject(
                            {...project, publish: {...project.publish, bundle_id: nextVal.trim() } },
                            'Updated Unique App ID (Bundle ID)'
);
                        }
                      }}
                    />
                    {!bundleIdInvalid && !bundleIdDefaultWarn && (
                      <div style={{ fontSize: 10.5, color: 'var(--text-soft)', marginTop: 3 }}>
                        Like your website name backwards (e.g. <code>com.yourstore.app</code>) — identifies your app in Google Play &amp; App Store.
                      </div>
                    )}
                    {bundleIdInvalid && (
                      <div className="field-error-hint">
                        Use your website name backwards like com.yourstore.app (letters, numbers, underscores, and dots only).
                      </div>
)}
                    {bundleIdDefaultWarn && (
                      <div style={{ fontSize: 11, color: 'var(--warn)', marginTop: 4, display: 'flex', alignItems: 'center', gap: 5 }}>
                        <AlertTriangle size={12} style={{ flexShrink: 0 }} />
                        <span>Before submitting to Google Play or App Store, change <code>com.sleeklocal.*</code> to your own domain (e.g. <code>com.yourbusiness.app</code>).</span>
                      </div>
)}
                  </div>
                  <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10 }}>
                    <div>
                      <label className="field-label" htmlFor="publish-version-input">Version</label>
                      <input
                        id="publish-version-input"
                        className="input mono"
                        maxLength={24}
                        value={project.publish.version}
                        onChange={(e) =>
                          onUpdateProject(
                            {...project, publish: {...project.publish, version: e.target.value.slice(0, 24) } },
                            'Updated version'
)
                        }
                      />
                    </div>
                    <div>
                      <label className="field-label" htmlFor="publish-splash-bg-input">Launch Background Color</label>
                      <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                        <input
                          type="color"
                          aria-label="Pick launch background color"
                          title="Pick color"
                          style={{ width: 32, height: 32, padding: 2, borderRadius: 8, border: '1px solid var(--control-border)', background: 'var(--recessed-bg)', cursor: 'pointer', flexShrink: 0 }}
                          value={HEX_COLOR_RE.test(splashBgDraft.trim()) ? splashBgDraft.trim() : '#090E17'}
                          onChange={(e) => {
                            const hex = e.target.value.toUpperCase();
                            setSplashBgDraft(hex);
                            onUpdateProject(
                              {
                                ...project,
                                publish: { ...project.publish, splash_bg: hex },
                                system_screens: {
                                  ...(project.system_screens || {}),
                                  splash: { ...(project.system_screens?.splash || {}), bg_hex: hex }
                                }
                              },
                              'Updated splash color'
                            );
                          }}
                        />
                        <input
                          id="publish-splash-bg-input"
                          className="input mono"
                          maxLength={16}
                          aria-invalid={splashBgInvalid}
                          placeholder="#090E17"
                          value={splashBgDraft}
                          onChange={(e) => {
                            const nextSplash = e.target.value.slice(0, 16);
                            setSplashBgDraft(nextSplash);
                            if (HEX_COLOR_RE.test(nextSplash.trim())) {
                              const cleanHex = nextSplash.trim().toUpperCase();
                              onUpdateProject(
                                {
                                  ...project,
                                  publish: { ...project.publish, splash_bg: cleanHex },
                                  system_screens: {
                                    ...(project.system_screens || {}),
                                    splash: { ...(project.system_screens?.splash || {}), bg_hex: cleanHex }
                                  }
                                },
                                'Updated splash color'
                              );
                            }
                          }}
                        />
                      </div>
                      {splashBgInvalid && (
                        <div className="field-error-hint" role="alert">
                          Enter a color code like #090E17 or use the color picker.
                        </div>
                      )}
                    </div>
                  </div>
                  <div>
                    <label className="field-label" htmlFor="publish-ios-store-url-input">iPhone App Store URL (optional, for Update Alerts)</label>
                    <input
                      id="publish-ios-store-url-input"
                      className="input mono"
                      maxLength={240}
                      placeholder="https://apps.apple.com/app/id123456789"
                      value={project.publish.ios_app_store_url || ''}
                      onChange={(e) =>
                        onUpdateProject(
                          { ...project, publish: { ...project.publish, ios_app_store_url: e.target.value.slice(0, 240) } },
                          'Updated iOS App Store URL'
                        )
                      }
                    />
                  </div>
                </div>

                <div style={{ display: 'flex', flexDirection: 'column', gap: 9, paddingTop: 12, borderTop: '1px solid var(--glass-border)' }}>
                  <div>
                    <div style={{ fontWeight: 600, fontSize: 12.5 }}>Upload Your App Logo (.png / .jpg)</div>
                    <div style={{ fontSize: 11, color: 'var(--text-soft)', marginTop: 2 }}>
                      Upload any square logo — Press2App automatically creates all iPhone, Android, and launch screen icon sizes.
                    </div>
                  </div>
                  <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', alignItems: 'center' }}>
                    <button className="btn btn-sm" disabled={iconBusy} onClick={() => void handleUploadCustomIcon()}>
                      <ImagePlus size={12} />
                      <span>{iconBusy ? 'Processing...': customIcon?.configured ? 'Replace App Icon': 'Upload App Icon'}</span>
                    </button>
                    {customIcon?.configured && (
                      <>
                        <span className="badge badge-ok mono" style={{ fontSize: 10 }}>
                          {customIcon.width}×{customIcon.height} Ready
                        </span>
                        {confirmResetIcon ? (
                          <>
                            <button
                              type="button"
                              className="btn btn-sm"
                              style={{ background: 'var(--danger)', borderColor: 'var(--danger)', color: '#FFFFFF' }}
                              disabled={iconBusy}
                              onClick={() => {
                                setConfirmResetIcon(false);
                                void handleClearCustomIcon();
                              }}
                            >
                              Confirm Reset
                            </button>
                            <button
                              type="button"
                              className="btn btn-sm"
                              disabled={iconBusy}
                              onClick={() => setConfirmResetIcon(false)}
                            >
                              Cancel
                            </button>
                          </>
                        ) : (
                          <button
                            type="button"
                            className="btn btn-ghost btn-sm"
                            disabled={iconBusy}
                            onClick={() => setConfirmResetIcon(true)}
                            title="Reset to letter icon"
                          >
                            <Trash2 size={11} />
                            <span>Reset</span>
                          </button>
                        )}
                      </>
)}
                  </div>
                  {customIcon?.warning && (
                    <div style={{ fontSize: 11, color: 'var(--warn)', display: 'flex', alignItems: 'center', gap: 5 }}>
                      <AlertTriangle size={12} />
                      <span>{customIcon.warning}</span>
                    </div>
)}
                </div>
              </div>

              {/* Top-Right (col-span-7): Live Device Preview Bento (iOS Home + Launch Splash + Android 66% Safe-Zone Adaptive) */}
              <div className="bento-tile bento-col-7" style={{ justifyContent: 'space-between' }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8 }}>
                  <div>
                    <span className="micro-heading">Live Phone Icon &amp; Launch Screen Preview</span>
                    <div style={{ fontSize: 11.5, color: 'var(--text-soft)', marginTop: 2 }}>
                      See how your icon looks on iPhone, launch screen, and Android home screens
                    </div>
                  </div>
                  <span className="badge badge-accent" style={{ fontSize: 10, whiteSpace: 'nowrap', flexShrink: 0 }}>
                    {customIcon?.configured ? 'Custom Icon Live': 'Letter Icon'}
                  </span>
                </div>

                <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, minmax(0, 1fr))', gap: 12 }}>
                  {/* Preview 1: iOS Home Screen */}
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                    <div
                      style={{
                        height: 210,
                        borderRadius: 18,
                        padding: '10px 10px 8px',
                        background: 'linear-gradient(155deg, #1b1f2a 0%, #101218 65%, #161b24 100%)',
                        border: '1px solid rgba(255,255,255,0.18)',
                        display: 'flex',
                        flexDirection: 'column',
                        justifyContent: 'space-between',
                        color: '#f1f2f4'
                      }}
                    >
                      <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 8.5, opacity: 0.7 }}>
                        <span>9:41</span>
                        <span>5G</span>
                      </div>

                      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: 7, alignItems: 'start' }}>
                        <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 4 }}>
                          {customIcon?.configured && customIcon.data_url ? (
                            <img
                              src={customIcon.data_url}
                              alt={`${project.name} iOS icon`}
                              style={{
                                width: 34,
                                height: 34,
                                borderRadius: 9,
                                objectFit: 'cover',
                                boxShadow: '0 4px 10px rgba(0,0,0,0.45)',
                                background: splashBg
                              }}
                            />
): (
                            <div
                              style={{
                                width: 34,
                                height: 34,
                                borderRadius: 9,
                                background: splashBg,
                                border: `1.5px solid ${splashMonogramColor}`,
                                display: 'grid',
                                placeItems: 'center',
                                color: splashMonogramColor,
                                fontWeight: 800,
                                fontSize: 11.5,
                                boxShadow: '0 4px 10px rgba(0,0,0,0.4)'
                              }}
                            >
                              {initials}
                            </div>
)}
                          <span
                            style={{
                              fontSize: 7.5,
                              maxWidth: 60,
                              overflow: 'hidden',
                              textOverflow: 'ellipsis',
                              whiteSpace: 'nowrap',
                              textAlign: 'center'
                            }}
                          >
                            {project.name}
                          </span>
                        </div>
                        {['#272b36', '#222630', '#252934', '#1f232c', '#262b35'].map((c, idx) => (
                          <div key={idx} style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 4, opacity: 0.65 }}>
                            <div style={{ width: 34, height: 34, borderRadius: 9, background: c }} />
                            <div style={{ width: 20, height: 3, borderRadius: 9, background: 'rgba(255,255,255,0.18)' }} />
                          </div>
))}
                      </div>

                      <div
                        style={{
                          height: 28,
                          borderRadius: 11,
                          background: 'rgba(255,255,255,0.08)',
                          display: 'flex',
                          alignItems: 'center',
                          justifyContent: 'space-around',
                          padding: '0 8px'
                        }}
                      >
                        {[0, 1, 2].map((d) => (
                          <div key={d} style={{ width: 16, height: 16, borderRadius: 5, background: 'rgba(255,255,255,0.16)' }} />
))}
                      </div>
                    </div>
                    <div style={{ textAlign: 'center', fontSize: 11, fontWeight: 600, color: 'var(--text-muted)' }}>iOS Home Screen</div>
                  </div>

                  {/* Preview 2: Launch Splash */}
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                    <div
                      style={{
                        height: 210,
                        borderRadius: 18,
                        background: splashBg,
                        border: '1px solid rgba(255,255,255,0.18)',
                        display: 'flex',
                        flexDirection: 'column',
                        alignItems: 'center',
                        justifyContent: 'center',
                        gap: 10,
                        padding: 12
                      }}
                    >
                      {customIcon?.configured && customIcon.data_url ? (
                        <img
                          src={customIcon.data_url}
                          alt={`${project.name} splash icon`}
                          style={{
                            width: 52,
                            height: 52,
                            borderRadius: 14,
                            objectFit: 'cover',
                            boxShadow: '0 8px 20px rgba(0,0,0,0.45)'
                          }}
                        />
): (
                        <div
                          style={{
                            width: 48,
                            height: 48,
                            borderRadius: 14,
                            border: `2px solid ${splashMonogramColor}`,
                            background: `${splashMonogramColor}1F`,
                            display: 'grid',
                            placeItems: 'center',
                            color: splashMonogramColor,
                            fontWeight: 800,
                            fontSize: 16
                          }}
                        >
                          {initials}
                        </div>
)}
                      <div
                        style={{
                          fontSize: 11.5,
                          fontWeight: 600,
                          color: splashNameColor,
                          textAlign: 'center',
                          maxWidth: '100%',
                          overflow: 'hidden',
                          textOverflow: 'ellipsis',
                          whiteSpace: 'nowrap'
                        }}
                      >
                        {project.name}
                      </div>
                      <span style={{ fontSize: 8.5, color: splashCaptionColor, letterSpacing: '0.07em', textTransform: 'uppercase' }}>
                        Loading Screen
                      </span>
                    </div>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', gap: 6 }}>
                      <span style={{ fontSize: 11, fontWeight: 600, color: 'var(--text-muted)' }}>Loading Screen</span>
                      {onOpenSplashDesigner && (
                        <button
                          type="button"
                          className="btn btn-ghost btn-sm"
                          style={{ height: 19, padding: '0 6px', fontSize: 10, color: 'var(--accent-text)' }}
                          onClick={onOpenSplashDesigner}
                        >
                          Edit →
                        </button>
                      )}
                    </div>
                  </div>

                  {/* Preview 3: Android 66% Safe-Zone Adaptive Icon */}
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                    <div
                      style={{
                        height: 210,
                        borderRadius: 18,
                        background: 'var(--recessed-bg)',
                        border: '1px solid var(--recessed-border)',
                        display: 'flex',
                        flexDirection: 'column',
                        alignItems: 'center',
                        justifyContent: 'center',
                        gap: 10,
                        padding: 12
                      }}
                    >
                      <div
                        style={{
                          width: 112,
                          height: 112,
                          borderRadius: 28,
                          background: splashBg,
                          border: '1px solid rgba(255,255,255,0.18)',
                          position: 'relative',
                          display: 'grid',
                          placeItems: 'center',
                          boxShadow: '0 10px 24px rgba(0,0,0,0.32)'
                        }}
                      >
                        {/* 66% Android Adaptive Safe-Zone Circle Guide */}
                        <div
                          style={{
                            width: 74,
                            height: 74,
                            borderRadius: 999,
                            border: '1.5px dashed rgba(56, 189, 248, 0.72)',
                            display: 'grid',
                            placeItems: 'center',
                            padding: 6
                          }}
                        >
                          {customIcon?.configured && customIcon.data_url ? (
                            <img
                              src={customIcon.data_url}
                              alt={`${project.name} Android adaptive`}
                              style={{
                                width: 58,
                                height: 58,
                                borderRadius: 14,
                                objectFit: 'cover'
                              }}
                            />
): (
                            <div
                              style={{
                                width: 52,
                                height: 52,
                                borderRadius: 14,
                                border: `2px solid ${splashMonogramColor}`,
                                background: `${splashMonogramColor}24`,
                                display: 'grid',
                                placeItems: 'center',
                                color: splashMonogramColor,
                                fontWeight: 800,
                                fontSize: 16
                              }}
                            >
                              {initials}
                            </div>
)}
                        </div>
                      </div>
                      <span className="badge badge-accent" style={{ fontSize: 9.5 }}>Icon Crop Guide</span>
                    </div>
                    <div style={{ textAlign: 'center', fontSize: 11, fontWeight: 600, color: 'var(--text-muted)' }}>Android Icon</div>
                  </div>
                </div>

                <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
                  <span className="badge badge-ok" style={{ fontSize: 10 }}>iPhone Icon Ready</span>
                  <span className="badge" style={{ fontSize: 10 }}>Android Adaptive Icon Ready</span>
                  <span className="badge" style={{ fontSize: 10 }}>Launch Screen &amp; Web Icon Ready</span>
                </div>
              </div>

              {/* Bottom-Full (col-span-12): Store Listing Graphics */}
              <div className="bento-tile bento-col-12">
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 12, flexWrap: 'wrap' }}>
                  <div>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                      <Camera size={15} color="var(--accent)" />
                      <span style={{ fontWeight: 600, fontSize: 14 }}>App Store &amp; Play Store Graphics</span>
                      <span className="badge badge-ok" style={{ fontSize: 10 }}>Store-Ready Images</span>
                    </div>
                    <div style={{ fontSize: 11.5, color: 'var(--text-soft)', marginTop: 2 }}>
                      Automatically generate store-sized phone screenshots and Play Store banners ready to upload when you publish.
                    </div>
                  </div>
                  <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                    <button className="btn btn-soft btn-sm" disabled={shotBusy} onClick={() => void handleExportStoreScreenshots()}>
                      <Camera size={12} />
                      <span>{shotBusy ? 'Generating...': 'Generate Store Graphics'}</span>
                    </button>
                    {shotPack?.output_dir && (
                      <button
                        className="btn btn-sm"
                        onClick={() =>
                          void desktopAPI
.openFolder(shotPack.output_dir)
.catch((err) => notify(err instanceof Error ? err.message: 'Could not open folder'))
                        }
                      >
                        <FolderOpen size={12} />
                        <span>Open Folder</span>
                      </button>
)}
                  </div>
                </div>

                <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, minmax(0, 1fr))', gap: 12 }}>
                  {/* Format 1: Apple 6.9" */}
                  <div className="bento-subtile" style={{ padding: 13, gap: 10 }}>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                      <span style={{ fontWeight: 600, fontSize: 12.5 }}>Apple App Store 6.9&quot;</span>
                      <span className="badge badge-accent mono" style={{ fontSize: 10 }}>1320 × 2868</span>
                    </div>
                    <div
                      style={{
                        height: 82,
                        borderRadius: 10,
                        background: 'var(--glass-bg)',
                        border: '1px solid var(--glass-border)',
                        display: 'flex',
                        alignItems: 'center',
                        justifyContent: 'center',
                        gap: 8
                      }}
                    >
                      {[0, 1, 2].map((i) => (
                        <div
                          key={i}
                          style={{
                            width: 30,
                            height: 62,
                            borderRadius: 6,
                            background: i === 0 ? `linear-gradient(160deg, ${accent}, ${splashBg})`: splashBg,
                            border: '1px solid rgba(255,255,255,0.16)',
                            padding: 3,
                            display: 'flex',
                            flexDirection: 'column',
                            gap: 2
                          }}
                        >
                          <div style={{ width: 10, height: 2, borderRadius: 9, background: 'rgba(255,255,255,0.45)', margin: '0 auto' }} />
                          <div style={{ flex: 1, borderRadius: 3, background: 'rgba(255,255,255,0.14)' }} />
                        </div>
))}
                    </div>
                    <div style={{ fontSize: 11, color: 'var(--text-soft)' }}>
                      iPhone 16 / 17 / 18 Pro Max primary listing screenshots (all main pages)
                    </div>
                  </div>

                  {/* Format 2: Google Play Phone 9:16 */}
                  <div className="bento-subtile" style={{ padding: 13, gap: 10 }}>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                      <span style={{ fontWeight: 600, fontSize: 12.5 }}>Google Play Phone 9:16</span>
                      <span className="badge badge-accent mono" style={{ fontSize: 10 }}>1080 × 1920</span>
                    </div>
                    <div
                      style={{
                        height: 82,
                        borderRadius: 10,
                        background: 'var(--glass-bg)',
                        border: '1px solid var(--glass-border)',
                        display: 'flex',
                        alignItems: 'center',
                        justifyContent: 'center',
                        gap: 8
                      }}
                    >
                      {[0, 1, 2].map((i) => (
                        <div
                          key={i}
                          style={{
                            width: 34,
                            height: 58,
                            borderRadius: 5,
                            background: i === 1 ? `linear-gradient(160deg, ${accent}, ${splashBg})`: splashBg,
                            border: '1px solid rgba(255,255,255,0.16)',
                            padding: 3,
                            display: 'flex',
                            flexDirection: 'column',
                            gap: 2
                          }}
                        >
                          <div style={{ width: 4, height: 4, borderRadius: 99, background: 'rgba(255,255,255,0.45)', margin: '0 auto' }} />
                          <div style={{ flex: 1, borderRadius: 3, background: 'rgba(255,255,255,0.14)' }} />
                        </div>
))}
                    </div>
                    <div style={{ fontSize: 11, color: 'var(--text-soft)' }}>
                      Crisp 9:16 Android phone store listing images across every main page
                    </div>
                  </div>

                  {/* Format 3: Google Play Feature Graphic */}
                  <div className="bento-subtile" style={{ padding: 13, gap: 10 }}>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                      <span style={{ fontWeight: 600, fontSize: 12.5 }}>Google Play Banner</span>
                      <span className="badge badge-ok mono" style={{ fontSize: 10 }}>1024 × 500</span>
                    </div>
                    <div
                      style={{
                        height: 82,
                        borderRadius: 10,
                        background: `linear-gradient(135deg, ${splashBg} 0%, ${accent}55 100%)`,
                        border: '1px solid rgba(255,255,255,0.14)',
                        padding: '10px 12px',
                        display: 'flex',
                        alignItems: 'center',
                        gap: 10,
                        color: '#ffffff'
                      }}
                    >
                      {customIcon?.configured && customIcon.data_url ? (
                        <img
                          src={customIcon.data_url}
                          alt="Feature icon"
                          style={{ width: 38, height: 38, borderRadius: 9, objectFit: 'cover', flexShrink: 0 }}
                        />
): (
                        <div
                          style={{
                            width: 38,
                            height: 38,
                            borderRadius: 9,
                            background: splashBg,
                            border: `1.5px solid ${accent}`,
                            display: 'grid',
                            placeItems: 'center',
                            color: accent,
                            fontWeight: 800,
                            fontSize: 12,
                            flexShrink: 0
                          }}
                        >
                          {initials}
                        </div>
)}
                      <div style={{ minWidth: 0 }}>
                        <div style={{ fontWeight: 700, fontSize: 12, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                          {project.name}
                        </div>
                        <div style={{ fontSize: 9.5, opacity: 0.8 }}>Native WordPress App · Android</div>
                      </div>
                    </div>
                    <div style={{ fontSize: 11, color: 'var(--text-soft)' }}>
                      Auto-composed Google Play Store hero banner with icon, title &amp; tagline
                    </div>
                  </div>
                </div>

                {shotPack && (
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                    <div className="mono" style={{ fontSize: 11, color: 'var(--ok)' }}>
                      Saved {shotPack.files.length} store-ready images to {shotPack.output_dir}
                    </div>
                    {shotPack.used_sample_data && (
                      <div style={{ fontSize: 11, color: 'var(--text-soft)' }}>
                        Rendered with built-in sample catalog — connect a live site in 1. Connect and refresh preview to capture live store items.
                      </div>
                    )}
                  </div>
                )}
              </div>
            </div>
  );
};
