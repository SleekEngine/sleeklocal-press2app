import React, { useState } from 'react';
import {
  Bell,
  ChevronRight,
  Compass,
  FileText,
  Globe,
  Heart,
  Lock,
  Mail,
  Package,
  RefreshCw,
  Search,
  ShieldCheck,
  ShoppingBag,
  ShoppingCart,
  Sliders,
  Sparkles,
  Trash2,
  Truck,
  User,
  WifiOff,
  Zap
} from 'lucide-react';
import type { AppProject, LegalPolicyKey, SystemScreenId } from '../../types';
import { normalizeSystemScreens } from '../../utils/systemScreens';
import { computeMonogram } from '../../utils/projectNaming';
import { resolveCanvasImageUrl } from '../../utils/studioPhotos';
import type { SystemScreenSubState } from './phoneTypes';

export interface PhoneSystemScreenPreviewProps {
  project: AppProject;
  systemScreen: SystemScreenId;
  subState?: SystemScreenSubState;
  onChangeSubState?: (patch: Partial<SystemScreenSubState>) => void;
  phoneDark: boolean;
  customIconDataUrl?: string;
  projectMediaMap?: Record<string, string>;
  primary: string;
  accentBg: string;
  accentInk: string;
  radiusPx: number;
  cardBg: string;
  subtleBg: string;
  borderCol: string;
  textCol: string;
  mutedText: string;
  headingFont: string;
  onExitToApp?: () => void;
  onNotify?: (msg: string) => void;
}

const SlideGlyph: React.FC<{ icon?: string; color: string; size?: number }> = ({ icon, color, size = 34 }) => {
  switch ((icon || '').toLowerCase()) {
    case 'shopping-bag':
      return <ShoppingBag size={size} color={color} />;
    case 'bell':
      return <Bell size={size} color={color} />;
    case 'heart':
      return <Heart size={size} color={color} />;
    case 'truck':
      return <Truck size={size} color={color} />;
    case 'shield':
      return <ShieldCheck size={size} color={color} />;
    case 'compass':
      return <Compass size={size} color={color} />;
    case 'zap':
      return <Zap size={size} color={color} />;
    default:
      return <Sparkles size={size} color={color} />;
  }
};

export const PhoneSystemScreenPreview: React.FC<PhoneSystemScreenPreviewProps> = ({
  project,
  systemScreen,
  subState,
  onChangeSubState,
  phoneDark,
  customIconDataUrl,
  projectMediaMap = {},
  primary,
  accentBg,
  accentInk,
  radiusPx,
  cardBg,
  subtleBg,
  borderCol,
  textCol,
  mutedText,
  headingFont,
  onExitToApp,
  onNotify
}) => {
  const sys = normalizeSystemScreens(project);
  const [localSlideIdx, setLocalSlideIdx] = useState(0);
  const [localAuthTab, setLocalAuthTab] = useState<'login' | 'register' | 'forgot'>('login');
  const [localEmptyTab, setLocalEmptyTab] = useState<'cart' | 'search' | 'orders' | 'wishlist'>('cart');
  const [localOfflineTab, setLocalOfflineTab] = useState<'offline' | 'not_found'>('offline');
  const [localLegalTab, setLocalLegalTab] = useState<'hub' | LegalPolicyKey | 'gdpr' | 'age'>('hub');
  const [gdprPrefsOpen, setGdprPrefsOpen] = useState(false);
  const [gdprAnalytics, setGdprAnalytics] = useState(false);
  const [gdprMarketing, setGdprMarketing] = useState(false);
  const [gdprChoiceFeedback, setGdprChoiceFeedback] = useState('');

  const slideIdx = subState?.welcomeSlideIdx ?? localSlideIdx;
  const setSlideIdx = (next: number | ((prev: number) => number)) => {
    const resolved = typeof next === 'function' ? next(slideIdx) : next;
    setLocalSlideIdx(resolved);
    onChangeSubState?.({ welcomeSlideIdx: resolved });
  };
  const authTab = subState?.authTab ?? localAuthTab;
  const setAuthTab = (next: 'login' | 'register' | 'forgot') => {
    setLocalAuthTab(next);
    onChangeSubState?.({ authTab: next });
  };
  const emptyTab = subState?.emptyTab ?? localEmptyTab;
  const offlineTab = subState?.offlineTab ?? localOfflineTab;
  const legalTab = subState?.legalTab ?? localLegalTab;
  const setLegalTab = (next: 'hub' | LegalPolicyKey | 'gdpr' | 'age') => {
    setLocalLegalTab(next);
    onChangeSubState?.({ legalTab: next });
  };
  void setLocalEmptyTab;
  void setLocalOfflineTab;

  const rawInitials = (project.publish.icon_initials || '').trim();
  const initials =
    rawInitials && !/^\d+$/.test(rawInitials) ? rawInitials.toUpperCase() : computeMonogram(project.name);

  if (systemScreen === 'splash') {
    const sp = sys.splash;
    const isLightSplash = sp.variant === 'light';
    const fg = isLightSplash ? '#0F172A' : '#F8FAFC';
    const subFg = isLightSplash ? '#475569' : 'rgba(248,250,252,0.74)';
    const showCustomImg =
      Boolean(customIconDataUrl) && (sp.logo_mode === 'auto' || sp.logo_mode === 'icon');

    return (
      <div
        className="phone-sys-splash"
        style={{
          flex: 1,
          background: 'transparent',
          color: fg,
          display: 'flex',
          flexDirection: 'column',
          alignItems: 'center',
          justifyContent: 'center',
          padding: 28,
          gap: 14,
          textAlign: 'center',
          position: 'relative'
        }}
      >
        {showCustomImg ? (
          <img
            src={customIconDataUrl}
            alt={`${project.name} icon`}
            decoding="async"
            style={{
              width: 76,
              height: 76,
              borderRadius: 20,
              objectFit: 'cover',
              boxShadow: '0 12px 28px rgba(0,0,0,0.34)'
            }}
          />
        ) : (
          <div
            style={{
              width: 74,
              height: 74,
              borderRadius: 20,
              background: isLightSplash ? accentBg : 'rgba(255,255,255,0.12)',
              border: `1.5px solid ${isLightSplash ? 'transparent' : 'rgba(255,255,255,0.22)'}`,
              display: 'grid',
              placeItems: 'center',
              color: isLightSplash ? accentInk : '#FFFFFF',
              fontSize: 26,
              fontWeight: 800,
              boxShadow: '0 12px 28px rgba(0,0,0,0.24)'
            }}
          >
            {initials}
          </div>
        )}

        <div style={{ fontSize: 21, fontWeight: 800, fontFamily: headingFont, letterSpacing: '-0.02em' }}>
          {project.name}
        </div>
        {sp.tagline.trim() !== '' && (
          <div style={{ fontSize: 12.5, color: subFg, maxWidth: 230, lineHeight: 1.45 }}>
            {sp.tagline}
          </div>
        )}

        {sp.loader === 'spinner' && (
          <div
            className="phone-splash-spinner"
            style={{
              marginTop: 10,
              borderColor: isLightSplash ? 'rgba(15,23,42,0.16)' : 'rgba(255,255,255,0.24)',
              borderTopColor: isLightSplash ? primary : '#FFFFFF'
            }}
          />
        )}
        {sp.loader === 'dots' && (
          <div className="phone-splash-dots" style={{ marginTop: 10 }}>
            {[0, 1, 2].map((i) => (
              <span
                key={i}
                style={{
                  background: isLightSplash ? primary : '#FFFFFF',
                  animationDelay: `${i * 0.18}s`
                }}
              />
            ))}
          </div>
        )}
      </div>
    );
  }

  if (systemScreen === 'welcome') {
    const wc = sys.welcome;
    const safeIdx = Math.min(slideIdx, Math.max(0, wc.slides.length - 1));
    const current = wc.slides[safeIdx] || wc.slides[0];
    const isLast = safeIdx >= wc.slides.length - 1;
    const hasImg = Boolean((current?.image_url || '').trim() || (current?.photo || '').trim());
    const imgSrc = hasImg
      ? resolveCanvasImageUrl(current.image_url || '', current.photo || '', projectMediaMap, '')
      : '';

    return (
      <div
        style={{
          flex: 1,
          display: 'flex',
          flexDirection: 'column',
          justifyContent: 'space-between',
          padding: '10px 20px 18px',
          position: 'relative'
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'flex-end' }}>
          <button
            type="button"
            onClick={() => onExitToApp?.()}
            style={{
              border: 'none',
              background: 'transparent',
              color: mutedText,
              fontSize: 12,
              fontWeight: 600,
              cursor: 'pointer'
            }}
          >
            {wc.skip_label}
          </button>
        </div>

        <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 16, textAlign: 'center', padding: '12px 4px' }}>
          {imgSrc ? (
            <div
              style={{
                width: '100%',
                height: 224,
                borderRadius: radiusPx + 8,
                overflow: 'hidden',
                border: `1px solid ${borderCol}`,
                background: subtleBg
              }}
            >
              <img
                src={imgSrc}
                alt={current.title}
                loading="lazy"
                decoding="async"
                style={{ width: '100%', height: '100%', objectFit: 'cover' }}
              />
            </div>
          ) : (
            <div
              style={{
                width: 96,
                height: 96,
                borderRadius: 28,
                background: cardBg,
                border: `1px solid ${borderCol}`,
                display: 'grid',
                placeItems: 'center',
                boxShadow: phoneDark ? '0 8px 24px rgba(0,0,0,0.4)' : '0 8px 24px rgba(15,23,42,0.08)'
              }}
            >
              <SlideGlyph icon={current?.icon} color={primary} size={36} />
            </div>
          )}

          <div style={{ display: 'flex', flexDirection: 'column', gap: 7, maxWidth: 270 }}>
            <div style={{ fontSize: 19, fontWeight: 800, fontFamily: headingFont, color: textCol, lineHeight: 1.2 }}>
              {current?.title}
            </div>
            <div style={{ fontSize: 12.5, color: mutedText, lineHeight: 1.5 }}>
              {current?.subtitle}
            </div>
          </div>
        </div>

        <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
          <div style={{ display: 'flex', justifyContent: 'center', gap: 6 }}>
            {wc.slides.map((s, idx) => (
              <button
                key={s.id || idx}
                type="button"
                aria-label={`Preview slide ${idx + 1}`}
                onClick={() => setSlideIdx(idx)}
                style={{
                  width: idx === safeIdx ? 20 : 7,
                  height: 7,
                  borderRadius: 999,
                  border: 'none',
                  padding: 0,
                  cursor: 'pointer',
                  background: idx === safeIdx ? primary : borderCol,
                  transition: 'width 0.16s ease'
                }}
              />
            ))}
          </div>
          <button
            type="button"
            onClick={() => {
              if (isLast) {
                setSlideIdx(0);
              } else {
                setSlideIdx(safeIdx + 1);
              }
            }}
            style={{
              width: '100%',
              padding: '12px 16px',
              borderRadius: radiusPx,
              border: 'none',
              background: accentBg,
              color: accentInk,
              fontWeight: 700,
              fontSize: 13.5,
              cursor: 'pointer'
            }}
          >
            {isLast ? wc.cta_label : 'Next'}
          </button>
        </div>
      </div>
    );
  }

  if (systemScreen === 'auth') {
    const auth = sys.auth;
    const isCentered = auth.header_style === 'centered';
    const isBranded = auth.header_style === 'branded';
    return (
      <div
        className="phone-scroll"
        style={{
          padding: '20px 18px 24px',
          display: 'flex',
          flexDirection: 'column',
          justifyContent: 'center',
          gap: 14
        }}
      >
        <div
          style={{
            display: 'flex',
            flexDirection: 'column',
            alignItems: isCentered ? 'center' : 'flex-start',
            textAlign: isCentered ? 'center' : 'left',
            gap: 7,
            padding: isBranded ? 16 : 4,
            borderRadius: isBranded ? radiusPx + 2 : 0,
            background: isBranded ? cardBg : 'transparent',
            border: isBranded ? `1px solid ${borderCol}` : 'none'
          }}
        >
          {auth.show_logo && (
            customIconDataUrl ? (
              <img
                src={customIconDataUrl}
                alt={project.name}
                decoding="async"
                style={{ width: 44, height: 44, borderRadius: 12, objectFit: 'cover' }}
              />
            ) : (
              <div
                style={{
                  width: 44,
                  height: 44,
                  borderRadius: 12,
                  background: accentBg,
                  color: accentInk,
                  display: 'grid',
                  placeItems: 'center',
                  fontWeight: 800,
                  fontSize: 14.5
                }}
              >
                {initials}
              </div>
            )
          )}
          <div style={{ fontSize: 19, fontWeight: 800, fontFamily: headingFont, color: textCol }}>
            {authTab === 'register'
              ? auth.register_headline
              : authTab === 'forgot'
                ? auth.reset_headline
                : auth.headline}
          </div>
          <div style={{ fontSize: 12, color: mutedText, lineHeight: 1.45 }}>
            {authTab === 'register'
              ? auth.register_subtitle
              : authTab === 'forgot'
                ? auth.reset_subtitle
                : auth.subtitle}
          </div>
        </div>

        <div style={{ display: 'flex', flexDirection: 'column', gap: 9 }}>
          {authTab === 'register' && (
            <div style={{ display: 'flex', alignItems: 'center', gap: 8, padding: '10px 12px', borderRadius: radiusPx, background: cardBg, border: `1px solid ${borderCol}`, fontSize: 12, color: mutedText }}>
              <User size={13} color={mutedText} />
              <span>Full name</span>
            </div>
          )}
          <div style={{ display: 'flex', alignItems: 'center', gap: 8, padding: '10px 12px', borderRadius: radiusPx, background: cardBg, border: `1px solid ${borderCol}`, fontSize: 12, color: mutedText }}>
            <Mail size={13} color={mutedText} />
            <span>Email address</span>
          </div>
          {authTab !== 'forgot' && (
            <div style={{ display: 'flex', alignItems: 'center', gap: 8, padding: '10px 12px', borderRadius: radiusPx, background: cardBg, border: `1px solid ${borderCol}`, fontSize: 12, color: mutedText }}>
              <Lock size={13} color={mutedText} />
              <span>Password</span>
            </div>
          )}
          <div
            style={{
              padding: '11px 14px',
              borderRadius: radiusPx,
              background: accentBg,
              color: accentInk,
              textAlign: 'center',
              fontSize: 13,
              fontWeight: 700,
              marginTop: 2
            }}
          >
            {authTab === 'register' ? 'Create Account' : authTab === 'forgot' ? auth.reset_button : 'Sign In'}
          </div>
          {authTab === 'login' && (
            <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 11.5, fontWeight: 600, padding: '2px 2px' }}>
              <button
                type="button"
                onClick={() => setAuthTab('forgot')}
                style={{ border: 'none', background: 'transparent', color: primary, fontWeight: 600, fontSize: 11.5, cursor: 'pointer', padding: 0 }}
              >
                Forgot Password?
              </button>
              <button
                type="button"
                onClick={() => setAuthTab('register')}
                style={{ border: 'none', background: 'transparent', color: primary, fontWeight: 600, fontSize: 11.5, cursor: 'pointer', padding: 0 }}
              >
                Create Account
              </button>
            </div>
          )}
          {authTab === 'register' && (
            <div style={{ textAlign: 'center', fontSize: 11.5, color: mutedText, paddingTop: 2 }}>
              Already have an account?{' '}
              <button
                type="button"
                onClick={() => setAuthTab('login')}
                style={{ border: 'none', background: 'transparent', color: primary, fontWeight: 700, fontSize: 11.5, cursor: 'pointer', padding: 0 }}
              >
                Sign In
              </button>
            </div>
          )}
          {authTab === 'forgot' && (
            <div style={{ textAlign: 'center', paddingTop: 2 }}>
              <button
                type="button"
                onClick={() => setAuthTab('login')}
                style={{ border: 'none', background: 'transparent', color: primary, fontWeight: 700, fontSize: 11.5, cursor: 'pointer', padding: 0 }}
              >
                ← Back to Sign In
              </button>
            </div>
          )}
          {auth.allow_guest_browse && authTab !== 'forgot' && (
            <button
              type="button"
              onClick={() => onExitToApp?.()}
              style={{
                padding: '10px 14px',
                borderRadius: radiusPx,
                border: `1px solid ${borderCol}`,
                background: 'transparent',
                textAlign: 'center',
                fontSize: 12,
                fontWeight: 600,
                color: mutedText,
                marginTop: 2,
                cursor: 'pointer'
              }}
            >
              Continue as Guest
            </button>
          )}
        </div>
      </div>
    );
  }

  if (systemScreen === 'empty') {
    const es = sys.empty_states;
    const activeCopy = es[emptyTab];
    const iconNode =
      emptyTab === 'cart' ? (
        <ShoppingCart size={24} color={primary} />
      ) : emptyTab === 'search' ? (
        <Search size={24} color={primary} />
      ) : emptyTab === 'orders' ? (
        <Package size={24} color={primary} />
      ) : (
        <Heart size={24} color={primary} />
      );

    return (
      <div
        className="phone-scroll"
        style={{
          padding: '20px 18px 24px',
          display: 'flex',
          flexDirection: 'column',
          justifyContent: 'center'
        }}
      >
        <div
          style={{
            background: cardBg,
            borderRadius: radiusPx + 4,
            border: `1px solid ${borderCol}`,
            padding: '32px 22px',
            display: 'flex',
            flexDirection: 'column',
            alignItems: 'center',
            textAlign: 'center',
            gap: 11
          }}
        >
          {es.illustration_style !== 'minimal' && (
            <div
              style={{
                width: 58,
                height: 58,
                borderRadius: 999,
                display: 'grid',
                placeItems: 'center',
                background: es.illustration_style === 'outlined' ? 'transparent' : `${primary}14`,
                border: es.illustration_style === 'outlined' ? `1.5px solid ${primary}` : 'none'
              }}
            >
              {iconNode}
            </div>
          )}
          <div style={{ fontSize: 16.5, fontWeight: 800, fontFamily: headingFont, color: textCol }}>
            {activeCopy.headline}
          </div>
          <div style={{ fontSize: 12, color: mutedText, lineHeight: 1.5, maxWidth: 236 }}>
            {activeCopy.message}
          </div>
          {activeCopy.cta_label.trim() !== '' && (
            <button
              type="button"
              onClick={() => {
                onNotify?.(`"${activeCopy.cta_label}" preview clicked.`);
                onExitToApp?.();
              }}
              style={{
                marginTop: 6,
                border: 'none',
                background: accentBg,
                color: accentInk,
                padding: '9px 18px',
                borderRadius: radiusPx,
                fontSize: 12.5,
                fontWeight: 700,
                cursor: 'pointer'
              }}
            >
              {activeCopy.cta_label}
            </button>
          )}
        </div>
      </div>
    );
  }

  if (systemScreen === 'legal') {
    const legal = sys.legal;
    const enabledPolicies: Array<{ key: LegalPolicyKey; title: string; mode: 'wp_sync' | 'native_draft'; url: string }> = (
      ['privacy', 'terms', 'refunds', 'shipping', 'accessibility', 'imprint'] as LegalPolicyKey[]
    )
      .filter((k) => legal[k].enabled)
      .map((k) => ({
        key: k,
        title: legal[k].title,
        mode: legal[k].mode,
        url: legal[k].public_url
      }));
    const gdprOn = Boolean(project.publish.enable_gdpr_consent);
    const ccpaOn = Boolean(project.publish.enable_ccpa_opt_out);

    const renderPolicyDoc = (key: LegalPolicyKey) => {
      const doc = legal[key];
      const paras = doc.body
        .split(/\n{2,}/)
        .map((p) => p.trim())
        .filter(Boolean);
      return (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
            <button
              type="button"
              onClick={() => setLegalTab('hub')}
              style={{ border: 'none', background: 'transparent', color: primary, fontSize: 11, fontWeight: 700, cursor: 'pointer', padding: 0 }}
            >
              ← Legal Center
            </button>
            <span
              style={{
                fontSize: 9.5,
                fontWeight: 700,
                padding: '2px 7px',
                borderRadius: 999,
                background: doc.mode === 'wp_sync' ? `${primary}1A` : subtleBg,
                color: doc.mode === 'wp_sync' ? primary : mutedText
              }}
            >
              {doc.mode === 'wp_sync' ? 'WordPress Page' : 'Built-in Draft'}
            </span>
          </div>
          <div style={{ fontSize: 17, fontWeight: 800, fontFamily: headingFont, color: textCol }}>{doc.title}</div>
          <div style={{ fontSize: 10.5, color: mutedText }}>
            {legal.company_name}
            {legal.contact_email ? ` · ${legal.contact_email}` : ''}
          </div>
          {doc.public_url && (
            <div style={{ display: 'flex', alignItems: 'center', gap: 5, fontSize: 10, color: primary, wordBreak: 'break-all' }}>
              <Globe size={11} />
              <span>{doc.public_url}</span>
            </div>
          )}
          <div
            style={{
              background: cardBg,
              borderRadius: radiusPx + 2,
              border: `1px solid ${borderCol}`,
              padding: 12,
              display: 'flex',
              flexDirection: 'column',
              gap: 9
            }}
          >
            {paras.map((para, idx) => {
              const isStarterNotice = idx === 0 && /starter draft|not legal advice/i.test(para);
              if (isStarterNotice) {
                return (
                  <div
                    key={idx}
                    style={{
                      fontSize: 10.5,
                      lineHeight: 1.45,
                      padding: '8px 10px',
                      borderRadius: Math.max(6, radiusPx - 4),
                      background: phoneDark ? 'rgba(245, 158, 11, 0.14)' : 'rgba(245, 158, 11, 0.11)',
                      border: `1px solid ${phoneDark ? 'rgba(251, 191, 36, 0.34)' : 'rgba(217, 119, 6, 0.28)'}`,
                      color: phoneDark ? '#FDE68A' : '#92400E',
                      whiteSpace: 'pre-line'
                    }}
                  >
                    {para}
                  </div>
                );
              }
              return (
                <div key={idx} style={{ fontSize: 11.2, color: mutedText, lineHeight: 1.55, whiteSpace: 'pre-line' }}>
                  {para}
                </div>
              );
            })}
          </div>
          {key === 'privacy' && (legal.grievance_officer_name || legal.grievance_officer_email) && (
            <div style={{ background: cardBg, borderRadius: radiusPx, border: `1px solid ${borderCol}`, padding: 10, fontSize: 10.5 }}>
              <div style={{ fontWeight: 700, color: mutedText, fontSize: 9.5, textTransform: 'uppercase' }}>
                Privacy &amp; Grievance Contact (DPDP)
              </div>
              <div style={{ fontWeight: 700, color: textCol, marginTop: 2 }}>{legal.grievance_officer_name || 'Privacy Officer'}</div>
              {legal.grievance_officer_email && <div style={{ color: primary }}>{legal.grievance_officer_email}</div>}
            </div>
          )}
        </div>
      );
    };

    if (legalTab === 'gdpr') {
      return (
        <div
          className="phone-scroll"
          style={{
            padding: '20px 16px 24px',
            display: 'flex',
            flexDirection: 'column',
            justifyContent: 'center'
          }}
        >
          <div
            style={{
              background: cardBg,
              borderRadius: radiusPx + 6,
              border: `1px solid ${borderCol}`,
              padding: 18,
              display: 'flex',
              flexDirection: 'column',
              gap: 11
            }}
          >
            <span style={{ fontSize: 9.5, fontWeight: 800, color: primary, textTransform: 'uppercase', letterSpacing: '0.06em' }}>
              Privacy &amp; Cookie Consent
            </span>
            <div style={{ fontSize: 17, fontWeight: 800, fontFamily: headingFont, color: textCol, lineHeight: 1.25 }}>
              Your Privacy Choices in {project.name}
            </div>
            <div style={{ fontSize: 11.5, color: mutedText, lineHeight: 1.5 }}>
              Essential storage keeps your cart and login working. Analytics, marketing cookies, and push stay blocked until you opt in.
            </div>

            {gdprPrefsOpen && (
              <div
                style={{
                  padding: 10,
                  borderRadius: radiusPx,
                  background: subtleBg,
                  border: `1px solid ${borderCol}`,
                  display: 'flex',
                  flexDirection: 'column',
                  gap: 8
                }}
              >
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', fontSize: 11 }}>
                  <span style={{ fontWeight: 600, color: textCol }}>Essential Cookies</span>
                  <span style={{ fontSize: 10, fontWeight: 700, color: '#059669' }}>Always On</span>
                </div>
                <label style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', fontSize: 11, color: textCol, cursor: 'pointer' }}>
                  <span>Analytics &amp; Performance</span>
                  <input
                    type="checkbox"
                    checked={gdprAnalytics}
                    onChange={(e) => setGdprAnalytics(e.target.checked)}
                  />
                </label>
                <label style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', fontSize: 11, color: textCol, cursor: 'pointer' }}>
                  <span>Marketing &amp; Offers</span>
                  <input
                    type="checkbox"
                    checked={gdprMarketing}
                    onChange={(e) => setGdprMarketing(e.target.checked)}
                  />
                </label>
              </div>
            )}

            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 8, marginTop: 2 }}>
              <button
                type="button"
                onClick={() => {
                  setGdprAnalytics(false);
                  setGdprMarketing(false);
                  setGdprChoiceFeedback('Saved: Essential Only');
                }}
                style={{
                  padding: '10px 8px',
                  borderRadius: radiusPx,
                  border: `1.5px solid ${primary}`,
                  background: 'transparent',
                  textAlign: 'center',
                  fontSize: 11.5,
                  fontWeight: 700,
                  color: textCol,
                  cursor: 'pointer'
                }}
              >
                Essential Only
              </button>
              <button
                type="button"
                onClick={() => {
                  setGdprAnalytics(true);
                  setGdprMarketing(true);
                  setGdprChoiceFeedback('Saved: All Preferences Accepted');
                }}
                style={{
                  padding: '10px 8px',
                  borderRadius: radiusPx,
                  border: 'none',
                  background: accentBg,
                  color: accentInk,
                  textAlign: 'center',
                  fontSize: 11.5,
                  fontWeight: 700,
                  cursor: 'pointer'
                }}
              >
                Accept All
              </button>
            </div>
            <button
              type="button"
              onClick={() => setGdprPrefsOpen((v) => !v)}
              style={{
                padding: '9px 8px',
                borderRadius: radiusPx,
                border: `1px solid ${borderCol}`,
                background: 'transparent',
                textAlign: 'center',
                fontSize: 11.5,
                fontWeight: 600,
                color: textCol,
                cursor: 'pointer'
              }}
            >
              {gdprPrefsOpen ? 'Hide Preferences' : 'Manage Preferences'}
            </button>
            {gdprChoiceFeedback && (
              <div style={{ fontSize: 10.5, fontWeight: 600, color: '#059669', textAlign: 'center' }}>
                ✓ {gdprChoiceFeedback}
              </div>
            )}
          </div>
        </div>
      );
    }

    if (legalTab === 'age') {
      return (
        <div
          className="phone-scroll"
          style={{
            padding: '20px 16px 24px',
            display: 'flex',
            flexDirection: 'column',
            justifyContent: 'center'
          }}
        >
          <div
            style={{
              background: cardBg,
              borderRadius: radiusPx + 6,
              border: `1px solid ${borderCol}`,
              padding: 20,
              display: 'flex',
              flexDirection: 'column',
              gap: 11,
              textAlign: 'center'
            }}
          >
            <span style={{ fontSize: 9.5, fontWeight: 800, color: primary, textTransform: 'uppercase', letterSpacing: '0.07em' }}>
              Age Verification (18+)
            </span>
            <div style={{ fontSize: 17.5, fontWeight: 800, fontFamily: headingFont, color: textCol }}>
              Confirm You Are 18 or Older
            </div>
            <div style={{ fontSize: 11.5, color: mutedText, lineHeight: 1.5 }}>
              {project.name} contains age-restricted products or content intended solely for adults aged 18 and above.
            </div>
            <button
              type="button"
              onClick={() => onNotify?.('Confirmed 18+ in preview.')}
              style={{
                padding: '10px 12px',
                borderRadius: radiusPx,
                border: 'none',
                background: accentBg,
                color: accentInk,
                fontSize: 12,
                fontWeight: 700,
                cursor: 'pointer'
              }}
            >
              I am 18 or older — Enter
            </button>
            <button
              type="button"
              onClick={() => onNotify?.('Under-18 restriction screen triggered in preview.')}
              style={{
                padding: '10px 12px',
                borderRadius: radiusPx,
                border: `1px solid ${borderCol}`,
                background: 'transparent',
                color: textCol,
                fontSize: 12,
                fontWeight: 600,
                cursor: 'pointer'
              }}
            >
              I am under 18
            </button>
          </div>
        </div>
      );
    }

    return (
      <div className="phone-scroll" style={{ padding: '12px 14px 18px', gap: 12 }}>
        {legalTab === 'hub' ? (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 11 }}>
            <div>
              <div style={{ fontSize: 17, fontWeight: 800, fontFamily: headingFont, color: textCol }}>
                Legal &amp; Privacy Center
              </div>
              <div style={{ fontSize: 11, color: mutedText, marginTop: 2 }}>
                Linked from Profile &amp; Menu · {enabledPolicies.length} active policy {enabledPolicies.length === 1 ? 'page' : 'pages'}
              </div>
            </div>

            <div
              style={{
                background: cardBg,
                borderRadius: radiusPx + 2,
                border: `1px solid ${borderCol}`,
                overflow: 'hidden'
              }}
            >
              {enabledPolicies.map((pol, idx) => (
                <button
                  key={pol.key}
                  type="button"
                  onClick={() => setLegalTab(pol.key)}
                  style={{
                    width: '100%',
                    padding: '10px 12px',
                    border: 'none',
                    borderTop: idx > 0 ? `1px solid ${borderCol}` : 'none',
                    background: 'transparent',
                    color: textCol,
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'space-between',
                    gap: 8,
                    cursor: 'pointer',
                    textAlign: 'left'
                  }}
                >
                  <span style={{ display: 'inline-flex', alignItems: 'center', gap: 7, fontSize: 12, fontWeight: 600 }}>
                    <FileText size={13} color={primary} />
                    <span>{pol.title}</span>
                  </span>
                  <span style={{ display: 'inline-flex', alignItems: 'center', gap: 5 }}>
                    <span style={{ fontSize: 9.5, color: mutedText }}>{pol.mode === 'wp_sync' ? 'WordPress' : 'Draft'}</span>
                    <ChevronRight size={13} color={mutedText} />
                  </span>
                </button>
              ))}
            </div>

            <div
              style={{
                background: cardBg,
                borderRadius: radiusPx + 2,
                border: `1px solid ${borderCol}`,
                padding: 11,
                display: 'flex',
                flexDirection: 'column',
                gap: 8
              }}
            >
              <div style={{ fontSize: 10.5, fontWeight: 700, color: mutedText, textTransform: 'uppercase' }}>
                App Privacy Controls
              </div>
              <button
                type="button"
                onClick={() => setLegalTab('gdpr')}
                style={{
                  border: `1px solid ${borderCol}`,
                  borderRadius: radiusPx - 2,
                  background: subtleBg,
                  padding: '8px 10px',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  color: textCol,
                  fontSize: 11.5,
                  fontWeight: 600,
                  cursor: 'pointer'
                }}
              >
                <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                  <Sliders size={12} color={primary} />
                  Privacy &amp; Cookie Settings
                </span>
                <span style={{ fontSize: 9.5, color: gdprOn ? primary : mutedText }}>{gdprOn ? 'GDPR On' : 'Ready'}</span>
              </button>
              <div
                style={{
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  fontSize: 11,
                  color: textCol,
                  padding: '4px 2px'
                }}
              >
                <span>Do Not Sell or Share (CCPA)</span>
                <span style={{ fontSize: 9.5, fontWeight: 700, color: ccpaOn ? primary : mutedText }}>
                  {ccpaOn ? 'Enabled' : 'Off'}
                </span>
              </div>
              <div
                style={{
                  borderRadius: radiusPx - 2,
                  border: '1px solid rgba(220,38,38,0.35)',
                  background: 'rgba(220,38,38,0.08)',
                  padding: '8px 10px',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  color: '#DC2626',
                  fontSize: 11.5,
                  fontWeight: 700
                }}
              >
                <span>Delete Account / Data Erasure</span>
                <Trash2 size={12} />
              </div>
            </div>
          </div>
        ) : (
          renderPolicyDoc(legalTab)
        )}
      </div>
    );
  }

  // Offline & 404 Not Found
  const onf = sys.offline_not_found;
  return (
    <div
      className="phone-scroll"
      style={{
        padding: '18px 16px 24px',
        display: 'flex',
        flexDirection: 'column',
        justifyContent: 'center',
        gap: 14
      }}
    >
      {offlineTab === 'offline' ? (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
          <div
            style={{
              borderRadius: radiusPx,
              background: '#111318',
              color: '#F1F2F6',
              padding: '10px 12px',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              gap: 10
            }}
          >
            <div style={{ minWidth: 0 }}>
              <div style={{ fontSize: 11.5, fontWeight: 700 }}>{onf.offline_headline}</div>
              <div style={{ fontSize: 10, color: 'rgba(241,242,246,0.75)', marginTop: 2 }}>
                {onf.offline_message}
              </div>
            </div>
            <span
              style={{
                padding: '4px 10px',
                borderRadius: 999,
                background: 'rgba(255,255,255,0.14)',
                fontSize: 10.5,
                fontWeight: 700,
                flexShrink: 0
              }}
            >
              {onf.offline_retry_label}
            </span>
          </div>

          <div
            style={{
              background: cardBg,
              borderRadius: radiusPx + 4,
              border: `1px solid ${borderCol}`,
              padding: '28px 20px',
              display: 'flex',
              flexDirection: 'column',
              alignItems: 'center',
              textAlign: 'center',
              gap: 10
            }}
          >
            <div
              style={{
                width: 54,
                height: 54,
                borderRadius: 999,
                background: `${primary}14`,
                display: 'grid',
                placeItems: 'center'
              }}
            >
              <WifiOff size={22} color={primary} />
            </div>
            <div style={{ fontSize: 16, fontWeight: 800, fontFamily: headingFont, color: textCol }}>
              {onf.offline_headline}
            </div>
            <div style={{ fontSize: 12, color: mutedText, lineHeight: 1.5 }}>{onf.offline_message}</div>
            <button
              type="button"
              onClick={() => onNotify?.('Retrying connection in preview...')}
              style={{
                display: 'inline-flex',
                alignItems: 'center',
                gap: 6,
                marginTop: 4,
                border: 'none',
                background: accentBg,
                color: accentInk,
                padding: '8px 16px',
                borderRadius: radiusPx,
                fontSize: 12,
                fontWeight: 700,
                cursor: 'pointer'
              }}
            >
              <RefreshCw size={12} />
              <span>{onf.offline_retry_label}</span>
            </button>
          </div>
        </div>
      ) : (
        <div
          style={{
            background: cardBg,
            borderRadius: radiusPx + 4,
            border: `1px solid ${borderCol}`,
            padding: '32px 22px',
            display: 'flex',
            flexDirection: 'column',
            alignItems: 'center',
            textAlign: 'center',
            gap: 10
          }}
        >
          <div
            style={{
              width: 56,
              height: 56,
              borderRadius: 999,
              background: `${primary}14`,
              display: 'grid',
              placeItems: 'center'
            }}
          >
            <Compass size={24} color={primary} />
          </div>
          <span style={{ fontSize: 10.5, fontWeight: 800, letterSpacing: '0.1em', color: primary }}>404</span>
          <div style={{ fontSize: 18, fontWeight: 800, fontFamily: headingFont, color: textCol }}>
            {onf.not_found_headline}
          </div>
          <div style={{ fontSize: 12, color: mutedText, lineHeight: 1.5, maxWidth: 230 }}>
            {onf.not_found_message}
          </div>
          <button
            type="button"
            onClick={() => {
              onNotify?.('Returning to Home page...');
              onExitToApp?.();
            }}
            style={{
              marginTop: 6,
              border: 'none',
              background: accentBg,
              color: accentInk,
              padding: '9px 18px',
              borderRadius: radiusPx,
              fontSize: 12.5,
              fontWeight: 700,
              cursor: 'pointer'
            }}
          >
            {onf.not_found_cta_label}
          </button>
        </div>
      )}
    </div>
  );
};
