import React, { useEffect, useState } from 'react';
import {
  ArrowDown,
  ArrowLeft,
  ArrowUp,
  ChevronDown,
  ChevronRight,
  Copy,
  Eye,
  EyeOff,
  Lock,
  Settings2,
  Trash2,
  Unlock
} from 'lucide-react';
import type { AppProject, Block, Screen } from '../../types';
import { BlockContentEditors } from '../BlockContentEditors';
import { applyAppRename } from '../../utils/projectNaming';
import { StudioSelect, ToggleSwitch } from '../StudioControls';

const BRAND_SWATCHES = ['#0284C7', '#0EA5E9', '#0D9488', '#4F46E5', '#E11D48', '#D97706', '#111318'];
const SUPPORT_PHONE_RE = /^[+\d\s().-]{7,20}$/;
const SUPPORT_EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

function isValidSupportPhone(val: string): boolean {
  const s = val.trim();
  if (!s) return true;
  if (!SUPPORT_PHONE_RE.test(s)) return false;
  const digits = s.replace(/\D/g, '').length;
  return digits >= 7;
}

function isValidSupportEmail(val: string): boolean {
  const s = val.trim();
  if (!s) return true;
  return SUPPORT_EMAIL_RE.test(s) && !/[<>'"`]/.test(s);
}

export interface DesignRightInspectorProps {
  project: AppProject;
  screen: Screen;
  selectedBlock: Block | null;
  selectedIdx: number;
  primaryHex: string;
  onSelectBlock: (id: string | null) => void;
  onUpdateProject: (updated: AppProject, label?: string) => void;
  onUpdateSelectedBlock: (patch: Partial<Block>) => void;
  onMoveBlock: (blockId: string, delta: -1 | 1) => void;
  onDuplicateBlock: (blockId: string) => void;
  onDeleteBlock: (blockId: string) => void;
}

export const DesignRightInspector: React.FC<DesignRightInspectorProps> = ({
  project,
  screen,
  selectedBlock,
  selectedIdx,
  primaryHex,
  onSelectBlock,
  onUpdateProject,
  onUpdateSelectedBlock,
  onMoveBlock,
  onDuplicateBlock,
  onDeleteBlock
}) => {
  const [advancedOpen, setAdvancedOpen] = useState(false);

  // Validated drafts for Floating Support inputs so invalid/XSS strings never activate preview FAB or export broken links.
  const [waDraft, setWaDraft] = useState(project.publish.support_whatsapp || '');
  const [phoneDraft, setPhoneDraft] = useState(project.publish.support_phone || '');
  const [emailDraft, setEmailDraft] = useState(project.publish.support_email || '');

  useEffect(() => {
    setWaDraft(project.publish.support_whatsapp || '');
    setPhoneDraft(project.publish.support_phone || '');
    setEmailDraft(project.publish.support_email || '');
  }, [project.slug, project.publish.support_whatsapp, project.publish.support_phone, project.publish.support_email]);

  const waInvalid = !isValidSupportPhone(waDraft);
  const phoneInvalid = !isValidSupportPhone(phoneDraft);
  const emailInvalid = !isValidSupportEmail(emailDraft);

  const updateSelectedBlock = onUpdateSelectedBlock;
  const moveBlock = onMoveBlock;
  const duplicateBlock = onDuplicateBlock;
  const deleteBlock = onDeleteBlock;

  return selectedBlock ? (
              <>
                {/* Clear Beginner Context Header + Quick Block Action Bar */}
                <div className="inspector-section">
                  <button
                    className="btn btn-ghost btn-sm"
                    style={{ width: 'fit-content', padding: '0 4px', height: 22, fontSize: 11, color: 'var(--accent-text)' }}
                    onClick={() => onSelectBlock(null)}
                  >
                    <ArrowLeft size={11} />
                    <span>App Theme</span>
                  </button>

                  <div>
                    <div style={{ fontWeight: 600, fontSize: 13 }}>Editing: {selectedBlock.title}</div>
                    <div className="mono" style={{ fontSize: 10.5, color: 'var(--text-soft)' }}>
                      {selectedBlock.type}
                    </div>
                  </div>

                  <div className="block-action-strip">
                    <button
                      className="btn btn-ghost btn-icon-sm"
                      onClick={() => moveBlock(selectedBlock.id, -1)}
                      disabled={selectedIdx <= 0}
                      title="Move up"
                      aria-label="Move block up"
                    >
                      <ArrowUp size={12} />
                    </button>
                    <button
                      className="btn btn-ghost btn-icon-sm"
                      onClick={() => moveBlock(selectedBlock.id, 1)}
                      disabled={selectedIdx >= screen.blocks.length - 1}
                      title="Move down"
                      aria-label="Move block down"
                    >
                      <ArrowDown size={12} />
                    </button>
                    <button
                      className="btn btn-ghost btn-icon-sm"
                      onClick={() => duplicateBlock(selectedBlock.id)}
                      title="Duplicate block"
                      aria-label="Duplicate block"
                    >
                      <Copy size={12} />
                    </button>
                    <button
                      className="btn btn-ghost btn-icon-sm"
                      onClick={() => updateSelectedBlock({ locked: !selectedBlock.locked })}
                      title={selectedBlock.locked ? 'Unlock for AI' : 'AI-Lock block'}
                      aria-label={selectedBlock.locked ? 'Unlock block for AI' : 'AI-Lock block'}
                    >
                      {selectedBlock.locked ? <Lock size={12} color="var(--warn)" /> : <Unlock size={12} />}
                    </button>
                    <button
                      className="btn btn-ghost btn-icon-sm"
                      style={{ marginLeft: 'auto', color: 'var(--danger)' }}
                      onClick={() => deleteBlock(selectedBlock.id)}
                      title="Delete block"
                      aria-label="Delete block"
                    >
                      <Trash2 size={12} />
                    </button>
                  </div>
                </div>

                {/* CONTENT */}
                <div className="inspector-section">
                  <div className="micro-heading">Content</div>
                  <div>
                    <label className="field-label" htmlFor="block-heading-input">Heading</label>
                    <input
                      id="block-heading-input"
                      className="input"
                      maxLength={120}
                      value={selectedBlock.title}
                      onChange={(e) => updateSelectedBlock({ title: e.target.value.slice(0, 120) })}
                    />
                  </div>
                  <div>
                    <label className="field-label" htmlFor="block-source-select">Data Source</label>
                    <StudioSelect
                      id="block-source-select"
                      ariaLabel="Block data source"
                      value={selectedBlock.data_binding}
                      onChange={(v) => updateSelectedBlock({ data_binding: v })}
                      options={[
                        { value: 'custom', label: 'Custom Static Content' },
                        { value: 'woo:featured', label: 'WooCommerce: Featured' },
                        { value: 'woo:newest', label: 'WooCommerce: Newest' },
                        { value: 'woo:on_sale', label: 'WooCommerce: On Sale' },
                        { value: 'woo:recent_viewed', label: 'WooCommerce: Recently Viewed' },
                        { value: 'woo:all', label: 'WooCommerce: All Products' },
                        { value: 'woo:categories', label: 'WooCommerce: Categories' },
                        { value: 'woo:cart', label: 'WooCommerce: Live Cart' },
                        { value: 'wp:latest_posts', label: 'WordPress: Latest Posts' },
                        { value: 'wp:account', label: 'WordPress: Account' }
                      ]}
                    />
                  </div>
                  {selectedBlock.type === 'cart_summary' && (
                    <div>
                      <label className="field-label" htmlFor="free-shipping-threshold-input">Free Shipping Goal ($)</label>
                      <input
                        id="free-shipping-threshold-input"
                        className="input mono"
                        type="number"
                        min={0}
                        max={10000}
                        value={Number(selectedBlock.props?.free_shipping_threshold ?? project.publish.free_shipping_threshold ?? 75)}
                        onChange={(e) => {
                          const val = Math.max(0, Number(e.target.value) || 0);
                          updateSelectedBlock({
                            props: { ...(selectedBlock.props || {}), free_shipping_threshold: val }
                          });
                        }}
                      />
                    </div>
                  )}
                  {selectedBlock.type === 'spacer_divider' && (
                    <>
                      <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr' }}>
                        {(['sm', 'md', 'lg'] as const).map((sz) => (
                          <button
                            key={sz}
                            type="button"
                            className={(selectedBlock.props?.size || 'md') === sz ? 'active' : ''}
                            onClick={() => updateSelectedBlock({ props: { ...(selectedBlock.props || {}), size: sz } })}
                          >
                            {sz.toUpperCase()}
                          </button>
                        ))}
                      </div>
                      <div className="switch-row">
                        <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Hairline Divider</span>
                        <ToggleSwitch
                          checked={selectedBlock.props?.show_divider !== false}
                          tone="accent"
                          label="Show hairline divider"
                          onChange={(next) => updateSelectedBlock({ props: { ...(selectedBlock.props || {}), show_divider: next } })}
                        />
                      </div>
                    </>
                  )}
                  {selectedBlock.type === 'promo_banner_grid' && (
                    <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
                      {(['1-up', '2-up'] as const).map((lay) => (
                        <button
                          key={lay}
                          type="button"
                          className={(selectedBlock.props?.layout || '2-up') === lay ? 'active' : ''}
                          onClick={() => updateSelectedBlock({ props: { ...(selectedBlock.props || {}), layout: lay } })}
                        >
                          {lay}
                        </button>
                      ))}
                    </div>
                  )}
                  {selectedBlock.type === 'post_detail' && (
                    <div className="switch-row">
                      <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Listen to Article (TTS)</span>
                      <ToggleSwitch
                        checked={Boolean(selectedBlock.props?.enable_tts ?? project.publish.enable_tts)}
                        tone="accent"
                        label="Listen to Article TTS"
                        onChange={(next) => {
                          const updated: AppProject = {
                            ...project,
                            publish: { ...project.publish, enable_tts: next },
                            screens: project.screens.map((s) =>
                              s.id === screen.id
                                ? {
                                    ...s,
                                    blocks: s.blocks.map((b) =>
                                      b.id === selectedBlock.id ? { ...b, props: { ...(b.props || {}), enable_tts: next } } : b
                                    )
                                  }
                                : s
                            )
                          };
                          onUpdateProject(updated, next ? 'Enabled Article TTS' : 'Disabled Article TTS');
                        }}
                      />
                    </div>
                  )}
                  {selectedBlock.type === 'search_bar' && (
                    <div className="switch-row">
                      <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Barcode / SKU Scanner</span>
                      <ToggleSwitch
                        checked={Boolean(selectedBlock.props?.enable_barcode ?? project.publish.enable_barcode)}
                        tone="accent"
                        label="Barcode SKU Scanner"
                        onChange={(next) => {
                          const updated: AppProject = {
                            ...project,
                            publish: { ...project.publish, enable_barcode: next },
                            screens: project.screens.map((s) =>
                              s.id === screen.id
                                ? {
                                    ...s,
                                    blocks: s.blocks.map((b) =>
                                      b.id === selectedBlock.id ? { ...b, props: { ...(b.props || {}), enable_barcode: next } } : b
                                    )
                                  }
                                : s
                            )
                          };
                          onUpdateProject(updated, next ? 'Enabled Barcode Scan' : 'Disabled Barcode Scan');
                        }}
                      />
                    </div>
                  )}
                  {selectedBlock.type === 'profile_card' && (
                    <div className="switch-row">
                      <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Biometric Unlock</span>
                      <ToggleSwitch
                        checked={Boolean(selectedBlock.props?.enable_biometric ?? project.publish.enable_biometric)}
                        tone="accent"
                        label="Biometric Unlock"
                        onChange={(next) => {
                          const updated: AppProject = {
                            ...project,
                            publish: { ...project.publish, enable_biometric: next },
                            screens: project.screens.map((s) =>
                              s.id === screen.id
                                ? {
                                    ...s,
                                    blocks: s.blocks.map((b) =>
                                      b.id === selectedBlock.id ? { ...b, props: { ...(b.props || {}), enable_biometric: next } } : b
                                    )
                                  }
                                : s
                            )
                          };
                          onUpdateProject(updated, next ? 'Enabled Biometric Lock' : 'Disabled Biometric Lock');
                        }}
                      />
                    </div>
                  )}
                  <BlockContentEditors
                    block={selectedBlock}
                    screens={project.screens}
                    onPatchProps={(patch) =>
                      updateSelectedBlock({
                        props: { ...(selectedBlock.props || {}), ...patch }
                      })
                    }
                    onPatchBlock={(patch) => updateSelectedBlock(patch)}
                  />
                </div>
                <div className="inspector-section">
                  <div className="micro-heading">Style</div>
                  <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
                    {['minimal', 'editorial', 'compact', 'elevated'].map((preset) => (
                      <button
                        key={preset}
                        className={selectedBlock.style_preset === preset ? 'active' : ''}
                        style={{ textTransform: 'capitalize' }}
                        onClick={() => updateSelectedBlock({ style_preset: preset })}
                      >
                        {preset}
                      </button>
                    ))}
                  </div>
                  <div>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 6 }}>
                      <span className="field-label" style={{ marginBottom: 0 }}>Accent</span>
                      <span className="hex-readout mono">{selectedBlock.accent || 'Inherit'}</span>
                    </div>
                    <div className="swatch-row">
                      <button
                        className="btn btn-sm"
                        style={{ height: 22, padding: '0 7px', fontSize: 10.5 }}
                        onClick={() => updateSelectedBlock({ accent: '' })}
                      >
                        Auto
                      </button>
                      {BRAND_SWATCHES.slice(0, 5).map((hex) => (
                        <button
                          key={hex}
                          className={`swatch ${selectedBlock.accent === hex ? 'active' : ''}`}
                          style={{ background: hex }}
                          onClick={() => updateSelectedBlock({ accent: hex })}
                          title={hex}
                          aria-label={`Select block accent ${hex}`}
                        />
                      ))}
                    </div>
                  </div>
                </div>

                {/* TAP ACTION */}
                <div className="inspector-section">
                  <div className="micro-heading">Tap Action</div>
                  <StudioSelect
                    ariaLabel="Tap action type"
                    value={selectedBlock.action?.type || 'none'}
                    onChange={(t) =>
                      updateSelectedBlock({
                        action: { type: t, target: selectedBlock.action?.target || '' }
                      })
                    }
                    options={[
                      { value: 'none', label: 'Do Nothing' },
                      { value: 'open_screen', label: 'Open Screen' },
                      { value: 'open_product', label: 'Open Product Detail' },
                      { value: 'open_post', label: 'Open Article Detail' },
                      { value: 'add_to_cart', label: 'Add to Cart' },
                      { value: 'open_url', label: 'Open Checkout / URL' },
                      { value: 'submit_form', label: 'Submit Form' }
                    ]}
                  />
                  {selectedBlock.action?.type === 'open_screen' && (
                    <StudioSelect
                      ariaLabel="Target screen"
                      value={selectedBlock.action.target}
                      onChange={(tgt) =>
                        updateSelectedBlock({ action: { ...selectedBlock.action, target: tgt } })
                      }
                      options={project.screens.map((s) => ({ value: s.id, label: `→ ${s.title}` }))}
                    />
                  )}
                  {(selectedBlock.action?.type === 'open_product' ||
                    selectedBlock.action?.type === 'open_post' ||
                    selectedBlock.action?.type === 'add_to_cart') && (
                    <div>
                      <label className="field-label" htmlFor="block-action-target-id" style={{ fontSize: 10.5 }}>
                        {selectedBlock.action.type === 'open_post' ? 'WordPress Post ID (optional)' : 'WooCommerce Product ID (optional)'}
                      </label>
                      <input
                        id="block-action-target-id"
                        className="input mono"
                        placeholder={
                          selectedBlock.action.type === 'open_post'
                            ? 'Numeric post ID (blank opens News tab)'
                            : 'Numeric product ID (blank opens Shop tab)'
                        }
                        value={selectedBlock.action.target}
                        onChange={(e) =>
                          updateSelectedBlock({
                            action: { ...selectedBlock.action, target: e.target.value.replace(/[^0-9]/g, '').slice(0, 12) }
                          })
                        }
                      />
                    </div>
                  )}
                  {selectedBlock.action?.type === 'open_url' && (
                    <input
                      className="input"
                      aria-label="Target URL"
                      placeholder="/checkout or https://..."
                      value={selectedBlock.action.target}
                      onChange={(e) =>
                        updateSelectedBlock({
                          action: { ...selectedBlock.action, target: e.target.value }
                        })
                      }
                    />
                  )}
                </div>

                {/* Collapsed Advanced Drawer */}
                <div>
                  <button
                    className="btn btn-ghost btn-sm"
                    style={{ width: '100%', justifyContent: 'space-between', padding: '0 4px' }}
                    onClick={() => setAdvancedOpen((v) => !v)}
                  >
                    <span className="micro-heading">Advanced / Code</span>
                    {advancedOpen ? <ChevronDown size={13} /> : <ChevronRight size={13} />}
                  </button>
                  {advancedOpen && (
                    <div style={{ display: 'flex', flexDirection: 'column', gap: 10, marginTop: 10 }}>
                      <div className="switch-row">
                        <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Lock Block</span>
                        <ToggleSwitch
                          checked={selectedBlock.locked}
                          tone="accent"
                          label="Lock Block"
                          onChange={(next) => updateSelectedBlock({ locked: next })}
                        />
                      </div>
                      {selectedBlock.type !== 'rich_text' &&
                        selectedBlock.type !== 'hero_slider' &&
                        selectedBlock.type !== 'cta_banner' &&
                        selectedBlock.type !== 'video_spotlight' &&
                        selectedBlock.type !== 'contact_form' &&
                        selectedBlock.type !== 'flash_sale_countdown' &&
                        selectedBlock.type !== 'header' && (
                          <div>
                            <label className="field-label" htmlFor="block-subtitle-textarea">Subtitle</label>
                            <textarea
                              id="block-subtitle-textarea"
                              className="textarea"
                              rows={2}
                              value={(selectedBlock.props?.subtitle as string) || ''}
                              onChange={(e) =>
                                updateSelectedBlock({
                                  props: {
                                    ...(selectedBlock.props || {}),
                                    subtitle: e.target.value
                                  }
                                })
                              }
                            />
                          </div>
                        )}
                    </div>
                  )}
                </div>
              </>
            ) : (
              /* App Theme & Brand Inspector */
              <>
                <div className="inspector-section">
                  <div className="micro-heading">Identity</div>
                  <div>
                    <label className="field-label" htmlFor="design-app-name-input">App Name</label>
                    <input
                      id="design-app-name-input"
                      className="input"
                      maxLength={80}
                      value={project.name}
                      onChange={(e) => onUpdateProject(applyAppRename(project, e.target.value), 'Updated app name')}
                    />
                  </div>
                </div>

                <div className="inspector-section">
                  <div className="micro-heading">Style</div>
                  <div>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 7 }}>
                      <span className="field-label" style={{ marginBottom: 0 }}>Primary Brand Color</span>
                      <span className="hex-readout mono">{project.theme.primary_hex.toUpperCase()}</span>
                    </div>
                    <div className="swatch-row">
                      {BRAND_SWATCHES.map((hex) => (
                        <button
                          key={hex}
                          className={`swatch ${project.theme.primary_hex.toLowerCase() === hex.toLowerCase() ? 'active' : ''}`}
                          style={{ background: hex }}
                          title={hex}
                          aria-label={`Select primary brand color ${hex}`}
                          onClick={() =>
                            onUpdateProject(
                              {
                                ...project,
                                theme: { ...project.theme, primary_hex: hex },
                                publish: { ...project.publish, icon_accent_hex: hex }
                              },
                              'Changed brand color'
                            )
                          }
                        />
                      ))}
                    </div>
                  </div>

                  <div>
                    <label className="field-label" htmlFor="design-typography-select">Typography</label>
                    <StudioSelect
                      id="design-typography-select"
                      ariaLabel="Typography"
                      value={project.theme.font_preset}
                      onChange={(v) =>
                        onUpdateProject({ ...project, theme: { ...project.theme, font_preset: v } }, 'Changed typography')
                      }
                      options={[
                        { value: 'Inter Clean', label: 'Inter Clean (Swiss Modern)' },
                        { value: 'Editorial Serif', label: 'Editorial Serif (Boutique)' },
                        { value: 'Geometric Sans', label: 'Geometric Sans (Retail)' }
                      ]}
                    />
                  </div>

                  <div>
                    <span className="field-label" id="design-radius-label">Card Radius</span>
                    <div className="seg-control" role="group" aria-labelledby="design-radius-label" style={{ gridTemplateColumns: '1fr 1fr 1fr' }}>
                      {[
                        { id: 'sharp', label: 'Sharp' },
                        { id: 'soft', label: 'Soft' },
                        { id: 'pill', label: 'Pill' }
                      ].map((r) => (
                        <button
                          key={r.id}
                          className={project.theme.radius === r.id ? 'active' : ''}
                          onClick={() =>
                            onUpdateProject({ ...project, theme: { ...project.theme, radius: r.id } }, 'Updated corners')
                          }
                        >
                          {r.label}
                        </button>
                      ))}
                    </div>
                  </div>
                </div>

                <div className="inspector-section">
                  <div className="micro-heading">Floating Support Button</div>
                  <div>
                    <label className="field-label" htmlFor="design-support-wa-input">WhatsApp Number</label>
                    <input
                      id="design-support-wa-input"
                      className="input mono"
                      maxLength={24}
                      aria-invalid={waInvalid}
                      placeholder="e.g. +1 555 123 4567"
                      value={waDraft}
                      onChange={(e) => {
                        const next = e.target.value.slice(0, 24);
                        setWaDraft(next);
                        if (isValidSupportPhone(next)) {
                          onUpdateProject(
                            { ...project, publish: { ...project.publish, support_whatsapp: next.trim() } },
                            'Updated Support WhatsApp'
                          );
                        } else if (project.publish.support_whatsapp) {
                          onUpdateProject(
                            { ...project, publish: { ...project.publish, support_whatsapp: '' } },
                            'Cleared invalid Support WhatsApp'
                          );
                        }
                      }}
                    />
                    {waInvalid && (
                      <div className="field-error-hint">
                        Enter a valid phone number (7–20 digits, +, spaces, hyphens, or parentheses only).
                      </div>
                    )}
                  </div>
                  <div>
                    <label className="field-label" htmlFor="design-support-phone-input">Support Phone (tel:)</label>
                    <input
                      id="design-support-phone-input"
                      className="input mono"
                      maxLength={24}
                      aria-invalid={phoneInvalid}
                      placeholder="e.g. +1 555 987 6543"
                      value={phoneDraft}
                      onChange={(e) => {
                        const next = e.target.value.slice(0, 24);
                        setPhoneDraft(next);
                        if (isValidSupportPhone(next)) {
                          onUpdateProject(
                            { ...project, publish: { ...project.publish, support_phone: next.trim() } },
                            'Updated Support Phone'
                          );
                        } else if (project.publish.support_phone) {
                          onUpdateProject(
                            { ...project, publish: { ...project.publish, support_phone: '' } },
                            'Cleared invalid Support Phone'
                          );
                        }
                      }}
                    />
                    {phoneInvalid && (
                      <div className="field-error-hint">
                        Enter a valid phone number (7–20 digits, +, spaces, hyphens, or parentheses only).
                      </div>
                    )}
                  </div>
                  <div>
                    <label className="field-label" htmlFor="design-support-email-input">Support Email (mailto:)</label>
                    <input
                      id="design-support-email-input"
                      className="input"
                      type="email"
                      maxLength={120}
                      aria-invalid={emailInvalid}
                      placeholder="support@yourstore.com"
                      value={emailDraft}
                      onChange={(e) => {
                        const next = e.target.value.slice(0, 120);
                        setEmailDraft(next);
                        if (isValidSupportEmail(next)) {
                          onUpdateProject(
                            { ...project, publish: { ...project.publish, support_email: next.trim() } },
                            'Updated Support Email'
                          );
                        } else if (project.publish.support_email) {
                          onUpdateProject(
                            { ...project, publish: { ...project.publish, support_email: '' } },
                            'Cleared invalid Support Email'
                          );
                        }
                      }}
                    />
                    {emailInvalid && (
                      <div className="field-error-hint">
                        Enter a valid email address (e.g. support@yourstore.com).
                      </div>
                    )}
                  </div>
                </div>

                <div className="inspector-section">
                  <div className="micro-heading">Safety</div>
                  <div className="switch-row">
                    <div>
                      <div style={{ fontSize: 12.5, fontWeight: 500, display: 'flex', alignItems: 'center', gap: 6 }}>
                        <Lock size={12} color={project.locked ? 'var(--accent)' : 'var(--text-soft)'} />
                        <span>{project.locked ? 'AI Lock: On' : 'AI Lock: Off'}</span>
                      </div>
                      <div style={{ fontSize: 11, color: 'var(--text-soft)', marginTop: 2 }}>
                        {project.locked ? 'Protected from AI edits' : 'AI agents can edit'}
                      </div>
                    </div>
                    <ToggleSwitch
                      checked={project.locked}
                      tone="accent"
                      label="App AI Lock"
                      onChange={(next) =>
                        onUpdateProject({ ...project, locked: next }, next ? 'AI-Locked app' : 'Unlocked app')
                      }
                    />
                  </div>
                </div>
              </>
            );
};
