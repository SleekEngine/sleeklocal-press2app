import React, { useEffect, useMemo, useState } from 'react';
import {
  Camera,
  Check,
  ChevronUp,
  Moon,
  MousePointerClick,
  Play,
  Plus,
  QrCode,
  Search,
  Smartphone,
  Sun,
  Tablet,
  Trash2,
  Wifi,
  WifiOff,
  X
} from 'lucide-react';
import {
  createCustomDevice,
  FRAME_STYLE_LABELS,
  type DeviceFrameStyle,
  type DeviceGroup,
  type DeviceModel
} from '../../data/devices';

export interface DesignBottomDockProps {
  playMode: boolean;
  demoMode: boolean;
  phoneDark: boolean;
  device: DeviceModel;
  devices: DeviceModel[];
  pickerOpen: boolean;
  setPickerOpen: React.Dispatch<React.SetStateAction<boolean>>;
  deviceTriggerRef: React.RefObject<HTMLButtonElement | null>;
  onTogglePlayMode: (play: boolean) => void;
  onToggleDemoMode: (demo: boolean) => void;
  onTogglePhoneDark: () => void;
  onSelectDevice: (deviceId: string) => void;
  onAddCustomDevice: (device: DeviceModel) => void;
  onDeleteCustomDevice: (deviceId: string) => void;
  onOpenQRModal: () => void;
  onCaptureScreenshot: () => void;
  notify: (msg: string) => void;
}

export const DesignBottomDock: React.FC<DesignBottomDockProps> = ({
  playMode,
  demoMode,
  phoneDark,
  device,
  devices,
  pickerOpen,
  setPickerOpen,
  deviceTriggerRef,
  onTogglePlayMode,
  onToggleDemoMode,
  onTogglePhoneDark,
  onSelectDevice,
  onAddCustomDevice,
  onDeleteCustomDevice,
  onOpenQRModal,
  onCaptureScreenshot,
  notify
}) => {
  const [deviceFilter, setDeviceFilter] = useState('');
  const [deviceGroupTab, setDeviceGroupTab] = useState<'all' | DeviceGroup>('all');
  const [customFormOpen, setCustomFormOpen] = useState(false);
  const [customName, setCustomName] = useState('');
  const [customWidth, setCustomWidth] = useState('412');
  const [customHeight, setCustomHeight] = useState('920');
  const [customStyle, setCustomStyle] = useState<DeviceFrameStyle>('android-punch');
  const [customErr, setCustomErr] = useState('');

  useEffect(() => {
    if (!pickerOpen) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        e.stopPropagation();
        setPickerOpen(false);
        setCustomFormOpen(false);
        deviceTriggerRef.current?.focus();
      }
    };
    window.addEventListener('keydown', onKeyDown, true);
    return () => window.removeEventListener('keydown', onKeyDown, true);
  }, [pickerOpen, setPickerOpen, deviceTriggerRef]);

  const filteredDevices = useMemo(() => {
    const q = deviceFilter.trim().toLowerCase();
    return devices.filter((d) => {
      if (deviceGroupTab !== 'all' && d.group !== deviceGroupTab) return false;
      if (!q) return true;
      return (
        d.label.toLowerCase().includes(q) ||
        d.shortLabel.toLowerCase().includes(q) ||
        `${d.width}x${d.height}`.includes(q) ||
        `${d.width}×${d.height}`.includes(q) ||
        (d.tagline || '').toLowerCase().includes(q)
      );
    });
  }, [devices, deviceFilter, deviceGroupTab]);

  const customCount = useMemo(() => devices.filter((d) => d.custom).length, [devices]);

  const handleSaveCustomDevice = (e: React.FormEvent) => {
    e.preventDefault();
    const res = createCustomDevice(customName, Number(customWidth), Number(customHeight), customStyle);
    if (res.error || !res.device) {
      setCustomErr(res.error || 'Invalid custom device dimensions.');
      return;
    }
    setCustomErr('');
    onAddCustomDevice(res.device);
    onSelectDevice(res.device.id);
    setCustomName('');
    setCustomFormOpen(false);
    setPickerOpen(false);
    notify(`Added custom device "${res.device.label}" (${res.device.width}×${res.device.height} ${res.device.unit}).`);
  };

  return (
    <>
      {/* Searchable 14-Model + Custom Device Popover Picker */}
      {pickerOpen && (
        <div
          className="device-popover glass-panel"
          role="dialog"
          aria-label="Device viewport picker"
          onClick={(e) => e.stopPropagation()}
        >
          <div className="device-popover-header">
            <div className="device-search-wrap">
              <Search size={12} color="var(--text-soft)" />
              <input
                className="device-search-input"
                aria-label="Filter device models"
                placeholder={`Filter ${devices.length} real models...`}
                value={deviceFilter}
                onChange={(e) => setDeviceFilter(e.target.value)}
                autoFocus
              />
              {deviceFilter && (
                <button
                  className="btn btn-ghost btn-icon-sm"
                  style={{ width: 18, height: 18 }}
                  onClick={() => setDeviceFilter('')}
                  aria-label="Clear device filter"
                >
                  <X size={11} />
                </button>
)}
            </div>
            <div className="device-group-tabs">
              {(
                [
                  { id: 'all', label: `All (${devices.length})` },
                  { id: 'android', label: 'Android' },
                  { id: 'apple', label: 'Apple' },
                  { id: 'tablet', label: 'Tablet' },
                  { id: 'custom', label: customCount > 0 ? `Custom (${customCount})`: 'Custom' }
                ] as const
).map((tab) => (
                <button
                  key={tab.id}
                  className={`device-tab-btn ${deviceGroupTab === tab.id ? 'active': ''}`}
                  onClick={() => setDeviceGroupTab(tab.id)}
                >
                  {tab.label}
                </button>
))}
            </div>
          </div>

          <div className="device-list" role="listbox" aria-label="Device viewports">
            {filteredDevices.length === 0 ? (
              <div style={{ padding: '18px 12px', textAlign: 'center', fontSize: 11.5, color: 'var(--text-soft)' }}>
                {deviceGroupTab === 'custom'
                  ? 'No custom devices yet — click "+ Add Custom Device" below.'
: 'No device models match that filter.'}
              </div>
): (
              filteredDevices.map((d) => {
                const isActive = d.id === device.id;
                return (
                  <div
                    key={d.id}
                    className={`device-row ${isActive ? 'active': ''}`}
                    role="option"
                    aria-selected={isActive}
                    tabIndex={0}
                    onClick={() => {
                      onSelectDevice(d.id);
                      setPickerOpen(false);
                      deviceTriggerRef.current?.focus();
                    }}
                    onKeyDown={(e) => {
                      if (e.target !== e.currentTarget) return;
                      if (e.key === 'Enter' || e.key === ' ') {
                        e.preventDefault();
                        onSelectDevice(d.id);
                        setPickerOpen(false);
                        deviceTriggerRef.current?.focus();
                      }
                    }}
                  >
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8, minWidth: 0, flex: 1 }}>
                      <span className="device-row-icon">
                        {d.frameStyle === 'tablet-fold' ? <Tablet size={13} />: <Smartphone size={13} />}
                      </span>
                      <div style={{ minWidth: 0, flex: 1 }}>
                        <div style={{ display: 'flex', alignItems: 'center', gap: 5 }}>
                          <span className="device-row-label">{d.label}</span>
                          {d.tagline && (
                            <span className="device-row-tag">{d.tagline}</span>
)}
                        </div>
                        <div className="mono" style={{ fontSize: 10, color: 'var(--text-soft)' }}>
                          {d.width} × {d.height} {d.unit} · {d.dpr}
                        </div>
                      </div>
                    </div>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 4, flexShrink: 0 }}>
                      {isActive && <Check size={13} color="var(--accent)" />}
                      {d.custom && (
                        <button
                          className="device-delete-btn"
                          title={`Remove ${d.label}`}
                          aria-label={`Remove ${d.label}`}
                          onClick={(e) => {
                            e.stopPropagation();
                            onDeleteCustomDevice(d.id);
                          }}
                        >
                          <X size={11} />
                        </button>
)}
                    </div>
                  </div>
);
              })
)}
          </div>

          {/* Inline "+ Add Custom Device" 4-Field Builder */}
          <div className="device-popover-footer">
            {!customFormOpen ? (
              <button
                className="btn btn-sm"
                style={{ width: '100%' }}
                onClick={() => {
                  setCustomFormOpen(true);
                  setCustomErr('');
                }}
              >
                <Plus size={12} />
                <span>Add Custom Device</span>
              </button>
): (
              <form className="custom-device-form" onSubmit={handleSaveCustomDevice}>
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                  <span className="micro-heading">New Custom Device</span>
                  <button
                    type="button"
                    className="btn btn-ghost btn-icon-sm"
                    style={{ width: 20, height: 20 }}
                    onClick={() => setCustomFormOpen(false)}
                    aria-label="Close custom device form"
                  >
                    <X size={11} />
                  </button>
                </div>
                <input
                  className="input"
                  aria-label="Custom device name"
                  maxLength={48}
                  style={{ height: 28, fontSize: 11.5 }}
                  placeholder="Model name (e.g. Motorola Edge 60)"
                  value={customName}
                  onChange={(e) => setCustomName(e.target.value)}
                  autoFocus
                />
                <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 6 }}>
                  <input
                    className="input mono"
                    aria-label="Device viewport width"
                    style={{ height: 28, fontSize: 11.5 }}
                    type="number"
                    min={280}
                    max={1200}
                    placeholder="Width (280–1200)"
                    value={customWidth}
                    onChange={(e) => setCustomWidth(e.target.value)}
                  />
                  <input
                    className="input mono"
                    aria-label="Device viewport height"
                    style={{ height: 28, fontSize: 11.5 }}
                    type="number"
                    min={480}
                    max={1600}
                    placeholder="Height (480–1600)"
                    value={customHeight}
                    onChange={(e) => setCustomHeight(e.target.value)}
                  />
                </div>
                <div className="custom-style-pills">
                  {(['android-punch', 'ios-island', 'classic', 'tablet-fold'] as DeviceFrameStyle[]).map((st) => (
                    <button
                      key={st}
                      type="button"
                      className={`device-tab-btn ${customStyle === st ? 'active': ''}`}
                      onClick={() => setCustomStyle(st)}
                    >
                      {FRAME_STYLE_LABELS[st]}
                    </button>
))}
                </div>
                {customErr && <div style={{ fontSize: 10.5, color: 'var(--danger)' }}>{customErr}</div>}
                <button className="btn btn-soft btn-sm" type="submit" style={{ width: '100%' }}>
                  Save Device
                </button>
              </form>
)}
          </div>
        </div>
)}

      {/* Floating Frosted Bottom Canvas Capsule Dock */}
      <div className="canvas-dock" onClick={(e) => e.stopPropagation()}>
        <div className="dock-seg">
          <button className={`dock-btn ${!playMode ? 'active': ''}`} onClick={() => onTogglePlayMode(false)}>
            <MousePointerClick size={12} />
            <span>Edit</span>
          </button>
          <button className={`dock-btn ${playMode ? 'active': ''}`} onClick={() => onTogglePlayMode(true)}>
            <Play size={12} />
            <span>Play</span>
          </button>
        </div>

        <div className="dock-divider" />

        <div className="dock-seg">
          <button
            className={`dock-btn ${!demoMode ? 'active': ''}`}
            onClick={() => onToggleDemoMode(false)}
            title="Live WordPress data"
          >
            <span>Live</span>
          </button>
          <button
            className={`dock-btn ${demoMode ? 'active': ''}`}
            onClick={() => onToggleDemoMode(true)}
            title="Offline demo data"
          >
            <span>Demo</span>
          </button>
        </div>

        <div className="dock-divider" />

        <button
          className="dock-btn"
          onClick={onTogglePhoneDark}
          title="Toggle phone preview Light / Dark"
          aria-label={phoneDark ? 'Switch phone preview to Light mode': 'Switch phone preview to Dark mode'}
        >
          {phoneDark ? <Sun size={13} />: <Moon size={13} />}
        </button>

        <button
          ref={deviceTriggerRef}
          className={`dock-btn ${pickerOpen ? 'active': ''}`}
          onClick={() => setPickerOpen((v) => !v)}
          aria-haspopup="dialog"
          aria-expanded={pickerOpen}
          title="Switch 2026 Android, Apple, Tablet or Custom device viewport"
        >
          {device.frameStyle === 'tablet-fold' ? <Tablet size={12} />: <Smartphone size={12} />}
          <span>{device.shortLabel}</span>
          <ChevronUp size={11} style={{ opacity: 0.7, transform: pickerOpen ? 'rotate(180deg)': 'none', transition: 'transform 0.14s' }} />
        </button>

        <div className="dock-divider" />

        <button className="dock-btn" onClick={onOpenQRModal} title="Preview on real iPhone / Android via Expo Go QR">
          <QrCode size={12} />
          <span>QR</span>
        </button>

        <button
          className="dock-btn"
          onClick={onCaptureScreenshot}
          title="Export 2026 Store Asset Pack (1320×2868, 1080×1920, 1024×500)"
          aria-label="Export store screenshot pack"
        >
          <Camera size={13} />
        </button>
      </div>
    </>
  );
};
