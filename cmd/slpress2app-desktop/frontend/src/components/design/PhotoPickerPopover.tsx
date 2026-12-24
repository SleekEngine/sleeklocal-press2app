import React, { useEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { Globe, Image as ImageIcon, Loader2, Trash2, Upload, X } from 'lucide-react';
import { desktopAPI } from '../../api/bridge';
import type { ProjectMediaItem, WPMediaItem } from '../../types';
import { CURATED_PHOTO_GALLERY, resolveCanvasImageUrl, resolveLogoImageUrl, STUDIO_PHOTOS } from '../../utils/studioPhotos';

type GalleryNicheFilter = 'All' | 'Commerce' | 'Food' | 'Fashion' | 'Services' | 'Editorial';

const GALLERY_NICHE_FILTERS: GalleryNicheFilter[] = ['All', 'Commerce', 'Food', 'Fashion', 'Services', 'Editorial'];

function matchesGalleryNiche(niche: string, label: string, filter: GalleryNicheFilter): boolean {
  if (filter === 'All') return true;
  const sig = `${niche} ${label}`.toLowerCase();
  switch (filter) {
    case 'Commerce':
      return /commerce|store|shop|tech|electronics|audio|product|desk|watch|sneaker|keyboard|headphone|auto|motor/.test(sig);
    case 'Food':
      return /food|cafe|coffee|restaurant|grocery|market|kitchen|dining|pour-over/.test(sig);
    case 'Fashion':
      return /fashion|boutique|apparel|lookbook|style|salon|spa|beauty/.test(sig);
    case 'Services':
      return /service|clinic|fitness|gym|real estate|home|travel|hotel|directory|agency|booking|business|event/.test(sig);
    case 'Editorial':
      return /editorial|news|magazine|blog|podcast|course|education|community|nonprofit|charity|story/.test(sig);
    default:
      return true;
  }
}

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
  const [nicheFilter, setNicheFilter] = useState<GalleryNicheFilter>('All');
  const [uploading, setUploading] = useState(false);
  const [uploadError, setUploadError] = useState('');
  const [urlError, setUrlError] = useState('');
  const [confirmDeleteFile, setConfirmDeleteFile] = useState<string | null>(null);
  const [urlDraft, setUrlDraft] = useState(
    imageUrl && /^https?:\/\//i.test(imageUrl) ? imageUrl : ''
  );
  const [wpItems, setWpItems] = useState<WPMediaItem[]>([]);
  const [wpLoading, setWpLoading] = useState(false);
  const [wpLoadedFor, setWpLoadedFor] = useState('');
  const [wpRetryNonce, setWpRetryNonce] = useState(0);
  const [wpError, setWpError] = useState('');
  const dialogRef = useRef<HTMLDivElement | null>(null);
  const triggerBtnRef = useRef<HTMLButtonElement | null>(null);

  useEffect(() => {
    setOpen(false);
    setUploadError('');
    setUrlError('');
    setConfirmDeleteFile(null);
    setWpError('');
    setWpItems([]);
    setWpLoadedFor('');
  }, [projectSlug]);

  useEffect(() => {
    setUrlDraft(imageUrl && /^https?:\/\//i.test(imageUrl) ? imageUrl : '');
  }, [imageUrl]);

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
    const shell = document.querySelector('.studio-mesh > :first-child') as HTMLElement | null;
    const hadInert = shell?.hasAttribute('inert') ?? false;
    if (shell && !hadInert) {
      shell.setAttribute('inert', '');
      shell.setAttribute('aria-hidden', 'true');
    }
    const focusTimer = window.requestAnimationFrame(() => {
      const firstFocusable = dialogRef.current?.querySelector<HTMLElement>(
        'button:not([disabled]), input:not([disabled]), [tabindex]:not([tabindex="-1"])'
      );
      firstFocusable?.focus();
    });
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        e.stopPropagation();
        setOpen(false);
        return;
      }
      if (e.key === 'Tab' && dialogRef.current) {
        const focusables = Array.from(
          dialogRef.current.querySelectorAll<HTMLElement>(
            'button:not([disabled]), input:not([disabled]), textarea:not([disabled]), select:not([disabled]), [href], [tabindex]:not([tabindex="-1"])'
          )
        ).filter((el) => el.offsetParent !== null);
        if (focusables.length === 0) return;
        const first = focusables[0];
        const last = focusables[focusables.length - 1];
        if (e.shiftKey) {
          if (document.activeElement === first || !dialogRef.current.contains(document.activeElement)) {
            e.preventDefault();
            last.focus();
          }
        } else if (document.activeElement === last || !dialogRef.current.contains(document.activeElement)) {
          e.preventDefault();
          first.focus();
        }
      }
    };
    window.addEventListener('keydown', onKey, true);
    return () => {
      window.cancelAnimationFrame(focusTimer);
      window.removeEventListener('keydown', onKey, true);
      if (shell && !hadInert) {
        shell.removeAttribute('inert');
        shell.removeAttribute('aria-hidden');
      }
      triggerBtnRef.current?.focus();
    };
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
      setUrlError('');
      onSelectPhoto({ image_url: '' });
      setOpen(false);
      return;
    }
    if (!/^https?:\/\//i.test(clean)) {
      setUrlError('Enter a valid http:// or https:// image URL.');
      return;
    }
    setUrlError('');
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
                  ? 'Auto-inherited'
                  : 'Built-in gallery'}
          </div>
        </div>
        <button
          ref={triggerBtnRef}
          type="button"
          className="btn btn-sm"
          aria-label={logoMode ? 'Choose Logo' : 'Choose Photo'}
          title={logoMode ? 'Choose Logo' : 'Choose Photo'}
          style={{ padding: '0 8px', flexShrink: 0 }}
          onClick={() => {
            setUploadError('');
            setUrlError('');
            setConfirmDeleteFile(null);
            setNicheFilter('All');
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
            ref={dialogRef}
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
                    ? 'Upload a transparent PNG or JPG logo from your computer or pick one from WordPress Media.'
                    : 'Pick from curated niche photography, upload from your computer, or browse WordPress Media.'}
                </div>
              </div>
              <button
                type="button"
                className="btn btn-ghost btn-icon-sm"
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
                <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
                  <div className="filter-pills-row" role="group" aria-label="Filter photos by category">
                    {GALLERY_NICHE_FILTERS.map((f) => (
                      <button
                        key={f}
                        type="button"
                        className={`filter-pill ${nicheFilter === f ? 'active' : ''}`}
                        style={{ height: 24, padding: '0 9px', fontSize: 11 }}
                        onClick={() => setNicheFilter(f)}
                      >
                        {f}
                      </button>
                    ))}
                  </div>
                  <div className="photo-picker-grid">
                    {CURATED_PHOTO_GALLERY.filter((item) => matchesGalleryNiche(item.niche, item.label, nicheFilter)).map(
                      (item) => {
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
                              <span className="photo-picker-card-name" title={item.label}>
                                {item.label}
                              </span>
                              <span className="photo-picker-card-niche">{item.niche}</span>
                            </div>
                          </button>
                        );
                      }
                    )}
                  </div>
                </div>
              )}

              {tab === 'upload' && (
                <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
                  <div className="photo-upload-dropbar">
                    <div>
                      <div style={{ fontSize: 12.5, fontWeight: 600 }}>Upload from your computer</div>
                      <div style={{ fontSize: 11, color: 'var(--text-muted)' }}>
                        PNG or JPG image (under 4 MB). Bundled automatically into your exported mobile app.
                      </div>
                    </div>
                    <button
                      type="button"
                      className="btn btn-primary btn-sm"
                      disabled={uploading}
                      onClick={() => void handleUploadFromDisk()}
                    >
                      {uploading ? <Loader2 size={12} className="spin" /> : <Upload size={12} />}
                      <span>{uploading ? 'Importing…' : logoMode ? 'Upload Logo…' : 'Upload Photo…'}</span>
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
                            {confirmDeleteFile === m.filename ? (
                              <div
                                style={{
                                  position: 'absolute',
                                  inset: 0,
                                  background: 'rgba(15, 23, 42, 0.88)',
                                  display: 'flex',
                                  flexDirection: 'column',
                                  alignItems: 'center',
                                  justifyContent: 'center',
                                  gap: 7,
                                  padding: 8
                                }}
                                onClick={(e) => e.stopPropagation()}
                              >
                                <span style={{ fontSize: 11, fontWeight: 600, color: '#FFFFFF', textAlign: 'center' }}>
                                  Delete this image?
                                </span>
                                <div style={{ display: 'flex', gap: 5 }}>
                                  <button
                                    type="button"
                                    className="btn btn-sm"
                                    style={{
                                      height: 24,
                                      fontSize: 10.5,
                                      background: '#DC2626',
                                      borderColor: '#DC2626',
                                      color: '#FFFFFF'
                                    }}
                                    onClick={() => {
                                      setConfirmDeleteFile(null);
                                      void handleDeleteUploaded(m.filename, m.asset_ref);
                                    }}
                                  >
                                    Confirm Delete
                                  </button>
                                  <button
                                    type="button"
                                    className="btn btn-sm"
                                    style={{ height: 24, fontSize: 10.5 }}
                                    onClick={() => setConfirmDeleteFile(null)}
                                  >
                                    Cancel
                                  </button>
                                </div>
                              </div>
                            ) : (
                              <button
                                type="button"
                                className="photo-picker-del"
                                title="Remove uploaded image"
                                aria-label={`Remove ${m.filename}`}
                                onClick={(e) => {
                                  e.stopPropagation();
                                  setConfirmDeleteFile(m.filename);
                                }}
                              >
                                <Trash2 size={11} />
                              </button>
                            )}
                          </div>
                        );
                      })}
                    </div>
                  ) : (
                    <div className="photo-picker-empty">
                      No uploaded images yet for this app. Upload a banner, storefront hero, or team photo above.
                    </div>
                  )}

                  <form
                    style={{ borderTop: '1px solid var(--glass-border)', paddingTop: 10 }}
                    onSubmit={(e) => {
                      e.preventDefault();
                      handleApplyUrl();
                    }}
                  >
                    <label className="field-label" htmlFor="photo-picker-url-input">
                      Or paste an image URL (https://)
                    </label>
                    <div style={{ display: 'flex', gap: 6 }}>
                      <input
                        id="photo-picker-url-input"
                        className="input mono"
                        aria-invalid={Boolean(urlError)}
                        placeholder="https://yoursite.com/wp-content/uploads/hero.jpg"
                        value={urlDraft}
                        onChange={(e) => {
                          setUrlDraft(e.target.value);
                          if (urlError) setUrlError('');
                        }}
                      />
                      <button type="submit" className="btn btn-sm">
                        Apply
                      </button>
                    </div>
                    {urlError && (
                      <div className="field-error-hint" role="alert" style={{ marginTop: 5 }}>
                        {urlError}
                      </div>
                    )}
                  </form>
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
