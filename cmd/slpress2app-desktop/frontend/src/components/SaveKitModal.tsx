import React, { useEffect, useState } from 'react';
import { BookmarkPlus, ShieldCheck, X } from 'lucide-react';
import type { CustomTemplateMeta } from '../types';
import { StudioSelect } from './StudioControls';

export interface SaveKitModalProps {
  open: boolean;
  appSlug: string;
  appName: string;
  defaultCategory?: string;
  existingTemplates?: CustomTemplateMeta[];
  onSave: (params: {
    app_slug: string;
    name: string;
    description: string;
    category: string;
    overwrite_slug?: string;
  }) => Promise<void>;
  onClose: () => void;
}

const KIT_CATEGORIES = [
  { value: 'Commerce', label: 'Commerce' },
  { value: 'Services & Booking', label: 'Services & Booking' },
  { value: 'Publishing & Media', label: 'Publishing & Media' },
  { value: 'Community & Lifestyle', label: 'Community & Lifestyle' },
  { value: 'Custom', label: 'Custom' }
];

export const SaveKitModal: React.FC<SaveKitModalProps> = ({
  open,
  appSlug,
  appName,
  defaultCategory = 'Custom',
  existingTemplates = [],
  onSave,
  onClose
}) => {
  const [saveMode, setSaveMode] = useState<'new' | 'update'>('new');
  const [overwriteSlug, setOverwriteSlug] = useState('');
  const [name, setName] = useState(`${appName} Kit`);
  const [description, setDescription] = useState('');
  const [category, setCategory] = useState(defaultCategory);
  const [saving, setSaving] = useState(false);
  const [errorMsg, setErrorMsg] = useState('');

  useEffect(() => {
    if (!open) return;
    setSaveMode('new');
    setOverwriteSlug(existingTemplates[0]?.slug || '');
    setName(`${appName} Kit`);
    setDescription('');
    setCategory(defaultCategory || 'Custom');
    setErrorMsg('');
    // Only reset draft fields when modal opens or source app changes, not when existingTemplates refreshes
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, appName, appSlug, defaultCategory]);

  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && !saving) {
        e.preventDefault();
        onClose();
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [open, saving, onClose]);

  if (!open) return null;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const cleanName = name.trim();
    if (!cleanName) {
      setErrorMsg('Enter a name for your custom starter kit.');
      return;
    }
    setSaving(true);
    setErrorMsg('');
    try {
      await onSave({
        app_slug: appSlug,
        name: cleanName,
        description: description.trim(),
        category,
        ...(saveMode === 'update' && overwriteSlug ? { overwrite_slug: overwriteSlug } : {})
      });
      onClose();
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : 'Could not save starter kit.');
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="modal-backdrop" onClick={() => !saving && onClose()}>
      <div
        className="modal-card"
        role="dialog"
        aria-modal="true"
        aria-labelledby="save-kit-modal-title"
        style={{ width: 440, padding: 18, display: 'flex', flexDirection: 'column', gap: 13 }}
        onClick={(e) => e.stopPropagation()}
      >
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 10 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            <BookmarkPlus size={16} color="var(--accent)" />
            <span id="save-kit-modal-title" style={{ fontWeight: 600, fontSize: 14.5 }}>
              Save as Starter Kit
            </span>
          </div>
          <button
            type="button"
            className="btn btn-ghost btn-icon-sm"
            disabled={saving}
            onClick={onClose}
            aria-label="Close save starter kit dialog"
          >
            <X size={13} />
          </button>
        </div>

        <form onSubmit={(e) => void handleSubmit(e)} style={{ display: 'flex', flexDirection: 'column', gap: 11 }}>
          {existingTemplates.length > 0 && (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
              <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
                <button
                  type="button"
                  className={saveMode === 'new' ? 'active' : ''}
                  onClick={() => {
                    setSaveMode('new');
                    setName(`${appName} Kit`);
                    setDescription('');
                    setCategory(defaultCategory || 'Custom');
                  }}
                >
                  Create New Kit
                </button>
                <button
                  type="button"
                  className={saveMode === 'update' ? 'active' : ''}
                  onClick={() => {
                    setSaveMode('update');
                    const picked = existingTemplates.find((t) => t.slug === overwriteSlug) || existingTemplates[0];
                    if (picked) {
                      setOverwriteSlug(picked.slug);
                      setName(picked.name);
                      setDescription(picked.description || '');
                      setCategory(picked.category || 'Custom');
                    }
                  }}
                >
                  Update Existing
                </button>
              </div>
              {saveMode === 'update' && (
                <div>
                  <label className="field-label" htmlFor="save-kit-existing-select">
                    Kit to Update
                  </label>
                  <StudioSelect
                    id="save-kit-existing-select"
                    ariaLabel="Existing starter kit to update"
                    value={overwriteSlug}
                    onChange={(nextSlug) => {
                      setOverwriteSlug(nextSlug);
                      const picked = existingTemplates.find((t) => t.slug === nextSlug);
                      if (picked) {
                        setName(picked.name);
                        setDescription(picked.description || '');
                        setCategory(picked.category || 'Custom');
                      }
                    }}
                    options={existingTemplates.map((t) => ({ value: t.slug, label: `${t.name} (${t.screens} screens)` }))}
                  />
                </div>
              )}
            </div>
          )}

          <div>
            <label className="field-label" htmlFor="save-kit-name-input">
              Kit Name
            </label>
            <input
              id="save-kit-name-input"
              className="input"
              maxLength={80}
              placeholder="e.g. Boutique Commerce Kit"
              value={name}
              onChange={(e) => setName(e.target.value)}
              autoFocus
            />
          </div>

          <div>
            <label className="field-label" htmlFor="save-kit-desc-input">
              Short Description (optional)
            </label>
            <input
              id="save-kit-desc-input"
              className="input"
              maxLength={220}
              placeholder="Theme, screens, and section layout ready to reuse..."
              value={description}
              onChange={(e) => setDescription(e.target.value)}
            />
          </div>

          <div>
            <label className="field-label" htmlFor="save-kit-cat-select">
              Category
            </label>
            <StudioSelect
              id="save-kit-cat-select"
              ariaLabel="Starter kit category"
              value={category}
              onChange={setCategory}
              options={KIT_CATEGORIES}
            />
          </div>

          <div
            style={{
              padding: '9px 11px',
              borderRadius: 10,
              background: 'var(--recessed-bg)',
              border: '1px solid var(--recessed-border)',
              display: 'flex',
              alignItems: 'flex-start',
              gap: 8,
              fontSize: 11.5,
              color: 'var(--text-muted)',
              lineHeight: 1.45
            }}
          >
            <ShieldCheck size={14} color="var(--ok)" style={{ flexShrink: 0, marginTop: 1 }} />
            <span>
              Your website URL, app ID, and private settings are automatically removed so this starter kit is safe to reuse or share.
            </span>
          </div>

          {errorMsg && (
            <div style={{ fontSize: 12, color: 'var(--danger)' }} role="alert">
              {errorMsg}
            </div>
          )}

          <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8, marginTop: 2 }}>
            <button type="button" className="btn btn-sm" disabled={saving} onClick={onClose}>
              Cancel
            </button>
            <button type="submit" className="btn btn-primary btn-sm" disabled={saving}>
              <BookmarkPlus size={12} />
              <span>
                {saving
                  ? saveMode === 'update'
                    ? 'Updating Kit…'
                    : 'Saving Kit…'
                  : saveMode === 'update'
                    ? 'Update Existing Kit'
                    : 'Save to My Kits'}
              </span>
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};
