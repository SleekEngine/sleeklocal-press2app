import React, { useEffect, useState } from 'react';
import { createPortal } from 'react-dom';
import { Globe, Image as ImageIcon, Loader2, Trash2, Upload, X } from 'lucide-react';
import { desktopAPI } from '../../api/bridge';
import type { ProjectMediaItem, WPMediaItem } from '../../types';
import { CURATED_PHOTO_GALLERY, resolveCanvasImageUrl, resolveLogoImageUrl, STUDIO_PHOTOS } from '../../utils/studioPhotos';

export interface PhotoPickerFieldProps {
  label?: string;
  projectSlug: string;
  wpUrl?: string;
  photoKey?: string;
  imageUrl?: string;
  fallbackPhoto?: string;
  logoMode?: boolean;
  emptyLabel?: string;
  helperText?: string;
  projectMedia: ProjectMediaItem[];
  onRefreshProjectMedia: () => Promise<void>;
  onSelectPhoto: (patch: { photo?: string; image_url?: string }) => void;
  onGoConnect?: () => void;
}

type PickerTab = 'curated' | 'upload' | 'wordpress';

export const PhotoPickerField: React.FC<PhotoPickerFieldProps> = ({
  label = 'Photo',
  projectSlug,
  wpUrl = '',
  photoKey = '',
  imageUrl = '',
  fallbackPhoto,
  logoMode = false,
  emptyLabel,
  helperText,
  projectMedia,
  onRefreshProjectMedia,
  onSelectPhoto,
  onGoConnect
}) => {
  const [open, setOpen] = useState(false);
  const [tab, setTab] = useState<PickerTab>(logoMode ? 'upload' : 'curated');
  const [uploading, setUploading] = useState(false);
  const [uploadError, setUploadError] = useState('');
  const [urlDraft, setUrlDraft] = useState(
    imageUrl && /^https?:\/\//i.test(imageUrl) ? imageUrl : ''
  );
  const [wpItems, setWpItems] = useState<WPMediaItem[]>([]);
  const [wpLoading, setWpLoading] = useState(false);
  const [wpLoadedFor, setWpLoadedFor] = useState('');
  const [wpRetryNonce, setWpRetryNonce] = useState(0);
  const [wpError, setWpError] = useState('');

  const mediaMap = React.useMemo(() => {
    const m: Record<string, string> = {};
    for (const it of projectMedia) {
      m[it.asset_ref] = it.data_url;
    }
    return m;
  }, [projectMedia]);

  const cleanWpUrl = (wpUrl || '').trim();
  const hasConnectedWp = /^https?:\/\//i.test(cleanWpUrl);

  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.stopPropagation();
        setOpen(false);
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [open]);

  useEffect(() => {
    if (!open || tab !== 'wordpress' || !hasConnectedWp || !desktopAPI.isDesktop()) return;
    if (wpLoadedFor === cleanWpUrl && wpRetryNonce === 0 && wpItems.length > 0) return;
    let active = true;
    setWpLoading(true);
    setWpError('');
    void desktopAPI
      .fetchWordPressMedia(cleanWpUrl)
      .then((items) => {
        if (!active) return;
        setWpItems(Array.isArray(items) ? items : []);
        setWpLoadedFor(cleanWpUrl);
      })
      .catch((err) => {
        if (!active) return;
        setWpError(err instanceof Error ? err.message : 'Could not load WordPress Media Library.');
      })
      .finally(() => {
        if (active) setWpLoading(false);
      });
    return () => {
      active = false;
    };
  }, [open, tab, hasConnectedWp, cleanWpUrl, wpLoadedFor, wpRetryNonce, wpItems.length]);

  const previewSrc = logoMode
    ? resolveLogoImageUrl(imageUrl, mediaMap) || fallbackPhoto || ''
    : resolveCanvasImageUrl(imageUrl, photoKey, mediaMap, fallbackPhoto);
  const currentSourceLabel = (() => {
    const clean = (imageUrl || '').trim();
    if (clean.startsWith('local-asset:')) {
      return clean.slice('local-asset:'.length);
    }
    if (/^https?:\/\//i.test(clean)) {
      return 'WordPress / Web Image';
    }
    if (logoMode) {
      return emptyLabel || 'App Icon';
    }
    const found = CURATED_PHOTO_GALLERY.find((g) => g.key === photoKey);
    return found ? found.label : 'Starter Photo';
  })();

  const handleUploadFromDisk = async () => {
    if (!desktopAPI.isDesktop()) {
      setUploadError('Local upload requires the Press2App Desktop Studio.');
      return;
    }
    setUploading(true);
    setUploadError('');
    try {
      const imported = await desktopAPI.pickAndImportProjectMedia(projectSlug);
      if (imported && !imported.cancelled && imported.asset_ref) {
        await onRefreshProjectMedia();
        onSelectPhoto({ image_url: imported.asset_ref });
        setOpen(false);
      }
    } catch (err) {
      setUploadError(err instanceof Error ? err.message : 'Could not import image.');
    } finally {
      setUploading(false);
    }
  };

  const handleDeleteUploaded = async (filename: string, assetRef: string) => {
    try {
      await desktopAPI.deleteProjectMedia(projectSlug, filename);
      await onRefreshProjectMedia();
      if (imageUrl === assetRef) {
        onSelectPhoto({ image_url: '' });
      }
    } catch {
      // Ignore transient delete errors
    }
  };

  const handleApplyUrl = () => {
    const clean = urlDraft.trim();
    if (!clean) {
      onSelectPhoto({ image_url: '' });
      setOpen(false);
      return;
    }
    if (!/^https?:\/\//i.test(clean)) {
      setUploadError('Enter a valid http:// or https:// image URL.');
      return;
    }
    setUploadError('');
    onSelectPhoto({ image_url: clean });
    setOpen(false);
  };

  return (
    <div>
      <label className="field-label">{label}</label>
      <div className="photo-picker-trigger">
        {previewSrc ? (
          <img
            key={previewSrc}
            src={previewSrc}
            alt={currentSourceLabel}
            className="photo-picker-thumb"
            style={logoMode ? { objectFit: 'contain', padding: 2, background: 'var(--recessed-bg)' } : undefined}
            referrerPolicy="no-referrer"
            onError={(e) => {
              if (logoMode) {
                e.currentTarget.style.display = 'none';
                return;
              }
              const fb = STUDIO_PHOTOS[photoKey as keyof typeof STUDIO_PHOTOS] || STUDIO_PHOTOS.heroDesk;
              if (e.currentTarget.src !== fb) {
                e.currentTarget.src = fb;
              }
            }}
          />
        ) : (
          <div
            className="photo-picker-thumb"
            style={{
              display: 'grid',
              placeItems: 'center',
              background: 'var(--recessed-bg)',
              color: 'var(--text-muted)'
            }}
          >
            <ImageIcon size={14} />
          </div>
        )}
        <div className="photo-picker-meta">
          <div className="photo-picker-title" title={currentSourceLabel}>
            {currentSourceLabel}
          </div>
          <div className="photo-picker-sub">
            {imageUrl?.startsWith('local-asset:')
              ? logoMode
                ? 'Uploaded logo'
                : 'Uploaded photo'
              : imageUrl
                ? 'Connected web image'
                : logoMode
                  ? emptyLabel || 'Auto-inherited'
                  : 'Built-in gallery'}
          </div>
        </div>
        <button
          type="button"
          className="btn btn-sm"
          aria-label={logoMode ? 'Choose Logo' : 'Choose Photo'}
          title={logoMode ? 'Choose Logo' : 'Choose Photo'}
          style={{ padding: '0 8px', flexShrink: 0 }}
          onClick={() => {
            setUploadError('');
            setTab(logoMode ? 'upload' : 'curated');
            setUrlDraft(imageUrl && /^https?:\/\//i.test(imageUrl) ? imageUrl : '');
            setOpen(true);
          }}
        >
          <ImageIcon size={12} />
          <span>Choose</span>
        </button>
      </div>
      {helperText && (
        <div className="hint-text" style={{ marginTop: 4, fontSize: 10.5 }}>
          {helperText}
        </div>
      )}

      {open &&
        createPortal(
        <div
          className="modal-backdrop"
          role="presentation"
          onClick={() => setOpen(false)}
          style={{ zIndex: 260 }}
        >
          <div
            className="modal-card photo-picker-modal"
            role="dialog"
            aria-modal="true"
            aria-label={logoMode ? 'Choose Brand Logo' : 'Choose Photo'}
            onClick={(e) => e.stopPropagation()}
          >
            <div className="photo-picker-header">
              <div>
                <div style={{ fontWeight: 700, fontSize: 14 }}>{logoMode ? 'Choose Brand Logo' : 'Choose Photo'}</div>
                <div style={{ fontSize: 11.5, color: 'var(--text-muted)' }}>
                  {logoMode
                    ? 'Upload a transparent PNG, JPG, or WebP logo from your computer or pick one from WordPress Media.'
                    : 'Pick from curated niche photography, upload from your computer, or browse WordPress Media.'}
                </div>
              </div>
              <button
                type="button"
                className="btn-icon"
                aria-label="Close photo picker"
                onClick={() => setOpen(false)}
              >
                <X size={15} />
              </button>
            </div>

            <div className="photo-picker-tabs" role="tablist">
              {!logoMode && (
                <button
                  type="button"
                  role="tab"
                  aria-selected={tab === 'curated'}
                  className={`photo-picker-tab ${tab === 'curated' ? 'active' : ''}`}
                  onClick={() => setTab('curated')}
                >
                  <ImageIcon size={12} />
                  <span>Curated Gallery</span>
                </button>
              )}
              <button
                type="button"
                role="tab"
                aria-selected={tab === 'upload'}
                className={`photo-picker-tab ${tab === 'upload' ? 'active' : ''}`}
                onClick={() => setTab('upload')}
              >
                <Upload size={12} />
                <span>Upload Image ({projectMedia.length})</span>
              </button>
              <button
                type="button"
                role="tab"
                aria-selected={tab === 'wordpress'}
                className={`photo-picker-tab ${tab === 'wordpress' ? 'active' : ''}`}
                onClick={() => setTab('wordpress')}
              >
                <Globe size={12} />
                <span>WordPress Media</span>
              </button>
            </div>

            <div className="photo-picker-body">
              {!logoMode && tab === 'curated' && (
                <div className="photo-picker-grid">
                  {CURATED_PHOTO_GALLERY.map((item) => {
                    const active = !imageUrl && photoKey === item.key;
                    return (
                      <button
                        key={item.key}
                        type="button"
                        className={`photo-picker-card ${active ? 'active' : ''}`}
                        onClick={() => {
                          onSelectPhoto({ photo: item.key, image_url: '' });
                          setOpen(false);
                        }}
                      >
                        <img src={STUDIO_PHOTOS[item.key]} alt={item.label} loading="lazy" decoding="async" />
                        <div className="photo-picker-card-cap">
                          <span className="photo-picker-card-name">{item.label}</span>
                          <span className="photo-picker-card-niche">{item.niche}</span>
                        </div>
                      </button>
                    );
                  })}
                </div>
              )}

              {tab === 'upload' && (
                <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
                  <div className="photo-upload-dropbar">
                    <div>
                      <div style={{ fontSize: 12.5, fontWeight: 600 }}>Upload from your computer</div>
                      <div style={{ fontSize: 11, color: 'var(--text-muted)' }}>
                        PNG, JPG, or WebP (under 4 MB). Bundled automatically into your exported mobile app.
                      </div>
                    </div>
                    <button
                      type="button"
                      className="btn btn-primary btn-sm"
                      disabled={uploading}
                      onClick={() => void handleUploadFromDisk()}
                    >
                      {uploading ? <Loader2 size={12} className="spin" /> : <Upload size={12} />}
                      <span>{uploading ? 'Importing…' : 'Upload Photo…'}</span>
                    </button>
                  </div>

                  {uploadError && (
                    <div style={{ fontSize: 11.5, color: 'var(--danger)' }}>{uploadError}</div>
                  )}

                  {projectMedia.length > 0 ? (
                    <div className="photo-picker-grid">
                      {projectMedia.map((m) => {
                        const active = imageUrl === m.asset_ref;
                        return (
                          <div key={m.asset_ref} className={`photo-picker-card ${active ? 'active' : ''}`}>
                            <button
                              type="button"
                              className="photo-picker-card-hit"
                              onClick={() => {
                                onSelectPhoto({ image_url: m.asset_ref });
                                setOpen(false);
                              }}
                            >
                              <img
                                src={m.data_url}
                                alt={m.filename}
                                loading="lazy"
                                decoding="async"
                                style={logoMode ? { objectFit: 'contain', padding: 6, background: 'var(--recessed-bg)' } : undefined}
                              />
                              <div className="photo-picker-card-cap">
                                <span className="photo-picker-card-name">{m.filename}</span>
                                <span className="photo-picker-card-niche">
                                  {Math.max(1, Math.round(m.size_bytes / 1024))} KB
                                </span>
                              </div>
                            </button>
                            <button
                              type="button"
                              className="photo-picker-del"
                              title="Remove uploaded image"
                              aria-label={`Remove ${m.filename}`}
                              onClick={(e) => {
                                e.stopPropagation();
                                void handleDeleteUploaded(m.filename, m.asset_ref);
                              }}
                            >
                              <Trash2 size={11} />
                            </button>
                          </div>
                        );
                      })}
                    </div>
                  ) : (
                    <div className="photo-picker-empty">
                      No uploaded images yet for this app. Upload a banner, storefront hero, or team photo above.
                    </div>
                  )}

                  <div style={{ borderTop: '1px solid var(--glass-border)', paddingTop: 10 }}>
                    <label className="field-label" htmlFor="photo-picker-url-input">
                      Or paste an image URL (https://)
                    </label>
                    <div style={{ display: 'flex', gap: 6 }}>
                      <input
                        id="photo-picker-url-input"
                        className="input mono"
                        placeholder="https://yoursite.com/wp-content/uploads/hero.jpg"
                        value={urlDraft}
                        onChange={(e) => setUrlDraft(e.target.value)}
                      />
                      <button type="button" className="btn btn-sm" onClick={handleApplyUrl}>
                        Apply
                      </button>
                    </div>
                  </div>
                </div>
              )}

              {tab === 'wordpress' && (
                <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
                  {!hasConnectedWp ? (
                    <div className="photo-picker-empty">
                      <div style={{ fontWeight: 600, marginBottom: 4 }}>No WordPress site connected yet</div>
                      <div style={{ fontSize: 11.5, color: 'var(--text-muted)', marginBottom: 10 }}>
                        Connect a local SleekLocal Press site or live WordPress URL in 1. Connect to browse your Media Library directly.
                      </div>
                      {onGoConnect && (
                        <button
                          type="button"
                          className="btn btn-primary btn-sm"
                          onClick={() => {
                            setOpen(false);
                            onGoConnect();
                          }}
                        >
                          Go to 1. Connect
                        </button>
                      )}
                    </div>
                  ) : wpLoading ? (
                    <div className="photo-picker-empty">
                      <Loader2 size={16} className="spin" />
                      <span>Loading images from {cleanWpUrl}…</span>
                    </div>
                  ) : wpError ? (
                    <div className="photo-picker-empty">
                      <div style={{ color: 'var(--danger)', marginBottom: 6 }}>{wpError}</div>
                      <button
                        type="button"
                        className="btn btn-sm"
                        onClick={() => {
                          setWpLoadedFor('');
                          setWpItems([]);
                          setWpRetryNonce((n) => n + 1);
                        }}
                      >
                        Retry
                      </button>
                    </div>
                  ) : wpItems.length === 0 ? (
                    <div className="photo-picker-empty">
                      No public images were found in your WordPress Media Library yet. Upload images in WordPress Admin or use the Upload Image tab.
                    </div>
                  ) : (
                    <div className="photo-picker-grid">
                      {wpItems.map((item) => {
                        const chosenUrl = logoMode ? (item.url || item.thumb_url) : (item.thumb_url || item.url);
                        const active = imageUrl === item.url || imageUrl === chosenUrl;
                        return (
                          <button
                            key={item.id}
                            type="button"
                            className={`photo-picker-card ${active ? 'active' : ''}`}
                            onClick={() => {
                              onSelectPhoto({ image_url: chosenUrl });
                              setOpen(false);
                            }}
                          >
                            <img
                              src={item.thumb_url || item.url}
                              alt={item.title || 'WordPress media image'}
                              loading="lazy"
                              decoding="async"
                              referrerPolicy="no-referrer"
                              style={{ background: 'var(--recessed-bg)', ...(logoMode ? { objectFit: 'contain', padding: 4 } : {}) }}
                              onError={(e) => {
                                if (item.url && e.currentTarget.src !== item.url) {
                                  e.currentTarget.src = item.url;
                                }
                              }}
                            />
                            <div className="photo-picker-card-cap">
                              <span className="photo-picker-card-name">{item.title || 'Image'}</span>
                              {item.width && item.height ? (
                                <span className="photo-picker-card-niche">
                                  {item.width}×{item.height}
                                </span>
                              ) : null}
                            </div>
                          </button>
                        );
                      })}
                    </div>
                  )}
                </div>
              )}
            </div>
          </div>
        </div>,
        document.body
      )}
    </div>
  );
};
