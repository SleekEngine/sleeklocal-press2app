import React, { useEffect, useMemo, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import {
  Award,
  Bell,
  Bookmark,
  BookOpen,
  Briefcase,
  Calendar,
  Car,
  Compass,
  Dumbbell,
  FileText,
  Gift,
  Globe,
  GraduationCap,
  Grid,
  Headphones,
  Heart,
  Home,
  Info,
  Layers,
  Mail,
  MapPin,
  Menu,
  MessageCircle,
  Music,
  Newspaper,
  Package,
  Phone,
  PlayCircle,
  RotateCcw,
  Search,
  Settings,
  ShieldCheck,
  ShoppingBag,
  ShoppingCart,
  Sparkles,
  Star,
  Tag,
  Truck,
  User,
  Users,
  Utensils
} from 'lucide-react';

export interface NavIconOption {
  id: string;
  label: string;
}

export const NAV_ICON_OPTIONS: NavIconOption[] = [
  { id: 'home', label: 'Home' },
  { id: 'menu', label: 'Menu' },
  { id: 'shopping-bag', label: 'Shop' },
  { id: 'shopping-cart', label: 'Cart' },
  { id: 'search', label: 'Search' },
  { id: 'user', label: 'Account' },
  { id: 'grid', label: 'Categories' },
  { id: 'heart', label: 'Wishlist' },
  { id: 'star', label: 'Featured' },
  { id: 'tag', label: 'Deals' },
  { id: 'sparkles', label: 'Highlights' },
  { id: 'compass', label: 'Explore' },
  { id: 'newspaper', label: 'News' },
  { id: 'book-open', label: 'Guides' },
  { id: 'bookmark', label: 'Saved' },
  { id: 'calendar', label: 'Booking' },
  { id: 'map-pin', label: 'Location' },
  { id: 'phone', label: 'Call' },
  { id: 'mail', label: 'Contact' },
  { id: 'message-circle', label: 'Chat' },
  { id: 'bell', label: 'Alerts' },
  { id: 'gift', label: 'Rewards' },
  { id: 'truck', label: 'Delivery' },
  { id: 'award', label: 'VIP' },
  { id: 'headphones', label: 'Audio' },
  { id: 'play-circle', label: 'Video' },
  { id: 'globe', label: 'Website' },
  { id: 'layers', label: 'Pages' },
  { id: 'users', label: 'Team / Pros' },
  { id: 'settings', label: 'Settings' },
  { id: 'utensils', label: 'Food & Dining' },
  { id: 'dumbbell', label: 'Fitness & Gym' },
  { id: 'music', label: 'Music & Shows' },
  { id: 'car', label: 'Auto & Motors' },
  { id: 'graduation-cap', label: 'Courses & LMS' },
  { id: 'briefcase', label: 'Services & Work' }
];

export const NavGlyph: React.FC<{ name: string; size?: number; color?: string }> = ({
  name,
  size = 15,
  color
}) => {
  const key = (name || 'home').toLowerCase();
  const props = { size, ...(color ? { color } : {}) };
  switch (key) {
    case 'menu':
      return <Menu {...props} />;
    case 'shopping-bag':
      return <ShoppingBag {...props} />;
    case 'shopping-cart':
      return <ShoppingCart {...props} />;
    case 'search':
      return <Search {...props} />;
    case 'user':
      return <User {...props} />;
    case 'users':
      return <Users {...props} />;
    case 'grid':
      return <Grid {...props} />;
    case 'heart':
      return <Heart {...props} />;
    case 'star':
      return <Star {...props} />;
    case 'tag':
      return <Tag {...props} />;
    case 'sparkles':
    case 'zap':
      return <Sparkles {...props} />;
    case 'compass':
      return <Compass {...props} />;
    case 'newspaper':
      return <Newspaper {...props} />;
    case 'book-open':
      return <BookOpen {...props} />;
    case 'bookmark':
      return <Bookmark {...props} />;
    case 'calendar':
      return <Calendar {...props} />;
    case 'map-pin':
      return <MapPin {...props} />;
    case 'phone':
      return <Phone {...props} />;
    case 'mail':
    case 'contact':
    case 'email':
      return <Mail {...props} />;
    case 'message-circle':
    case 'message':
      return <MessageCircle {...props} />;
    case 'bell':
      return <Bell {...props} />;
    case 'gift':
      return <Gift {...props} />;
    case 'truck':
      return <Truck {...props} />;
    case 'award':
      return <Award {...props} />;
    case 'headphones':
      return <Headphones {...props} />;
    case 'play-circle':
      return <PlayCircle {...props} />;
    case 'globe':
      return <Globe {...props} />;
    case 'layers':
      return <Layers {...props} />;
    case 'package':
      return <Package {...props} />;
    case 'file-text':
      return <FileText {...props} />;
    case 'shield':
      return <ShieldCheck {...props} />;
    case 'rotate-ccw':
      return <RotateCcw {...props} />;
    case 'info':
      return <Info {...props} />;
    case 'settings':
      return <Settings {...props} />;
    case 'utensils':
      return <Utensils {...props} />;
    case 'dumbbell':
      return <Dumbbell {...props} />;
    case 'music':
      return <Music {...props} />;
    case 'car':
      return <Car {...props} />;
    case 'graduation-cap':
      return <GraduationCap {...props} />;
    case 'briefcase':
      return <Briefcase {...props} />;
    default:
      return <Home {...props} />;
  }
};

export interface NavIconPickerProps {
  value: string;
  onChange: (nextIcon: string) => void;
  ariaLabel?: string;
  compact?: boolean;
}

const COLS = 6;

export const NavIconPicker: React.FC<NavIconPickerProps> = ({
  value,
  onChange,
  ariaLabel = 'Choose icon',
  compact = false
}) => {
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState('');
  const [focusedIdx, setFocusedIdx] = useState(0);
  const [hoveredOpt, setHoveredOpt] = useState<NavIconOption | null>(null);
  const [popoverPos, setPopoverPos] = useState<{ top: number; left: number } | null>(null);
  const wrapRef = useRef<HTMLDivElement | null>(null);
  const menuRef = useRef<HTMLDivElement | null>(null);
  const searchRef = useRef<HTMLInputElement | null>(null);

  const filteredIcons = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return NAV_ICON_OPTIONS;
    return NAV_ICON_OPTIONS.filter(
      (opt) => opt.label.toLowerCase().includes(q) || opt.id.toLowerCase().includes(q)
    );
  }, [query]);

  useEffect(() => {
    if (!open) return;
    const activeIdx = Math.max(
      0,
      filteredIcons.findIndex((o) => o.id === (value || 'home'))
    );
    setFocusedIdx(activeIdx);
  }, [open, filteredIcons, value]);

  useEffect(() => {
    if (!open) return;
    const updatePosition = () => {
      const rect = wrapRef.current?.getBoundingClientRect();
      if (!rect) return;
      const menuW = 222;
      const menuH = 264;
      const left = Math.max(8, Math.min(rect.left, window.innerWidth - menuW - 8));
      const preferBelow = rect.bottom + 4 + menuH <= window.innerHeight - 8;
      const top = preferBelow ? rect.bottom + 4 : Math.max(8, rect.top - menuH - 4);
      setPopoverPos({ top, left });
    };
    updatePosition();
    const raf = window.requestAnimationFrame(() => searchRef.current?.focus());
    const onPointerDown = (e: MouseEvent) => {
      const target = e.target as Node;
      if (wrapRef.current?.contains(target) || menuRef.current?.contains(target)) {
        return;
      }
      setOpen(false);
    };
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        e.stopPropagation();
        setOpen(false);
      }
    };
    document.addEventListener('mousedown', onPointerDown);
    document.addEventListener('keydown', onKeyDown, true);
    window.addEventListener('resize', updatePosition);
    window.addEventListener('scroll', updatePosition, true);
    return () => {
      window.cancelAnimationFrame(raf);
      document.removeEventListener('mousedown', onPointerDown);
      document.removeEventListener('keydown', onKeyDown, true);
      window.removeEventListener('resize', updatePosition);
      window.removeEventListener('scroll', updatePosition, true);
    };
  }, [open]);

  const EXTRA_ICON_LABELS: Record<string, string> = {
    'file-text': 'Document',
    shield: 'Privacy & Security',
    'rotate-ccw': 'Returns & Refunds',
    package: 'Orders',
    info: 'Info',
    zap: 'Highlights',
    contact: 'Contact',
    email: 'Email',
    message: 'Chat'
  };
  const currentOpt = NAV_ICON_OPTIONS.find((o) => o.id === value) || {
    id: value || 'home',
    label: EXTRA_ICON_LABELS[(value || '').toLowerCase()] || 'Icon'
  };

  const activeFooterOpt = hoveredOpt || filteredIcons[focusedIdx] || currentOpt;

  const handleGridKeyDown = (e: React.KeyboardEvent) => {
    if (filteredIcons.length === 0) return;
    if (e.key === 'ArrowRight') {
      e.preventDefault();
      setFocusedIdx((prev) => (prev + 1) % filteredIcons.length);
      setHoveredOpt(null);
    } else if (e.key === 'ArrowLeft') {
      e.preventDefault();
      setFocusedIdx((prev) => (prev - 1 + filteredIcons.length) % filteredIcons.length);
      setHoveredOpt(null);
    } else if (e.key === 'ArrowDown') {
      e.preventDefault();
      setFocusedIdx((prev) => Math.min(filteredIcons.length - 1, prev + COLS));
      setHoveredOpt(null);
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      setFocusedIdx((prev) => Math.max(0, prev - COLS));
      setHoveredOpt(null);
    } else if (e.key === 'Enter') {
      const picked = filteredIcons[focusedIdx];
      if (picked) {
        e.preventDefault();
        onChange(picked.id);
        setOpen(false);
      }
    }
  };

  return (
    <div ref={wrapRef} style={{ position: 'relative', flexShrink: 0 }}>
      <button
        type="button"
        aria-label={ariaLabel}
        aria-expanded={open}
        title={`Icon: ${currentOpt.label} (click to change)`}
        onClick={() => {
          setQuery('');
          setHoveredOpt(null);
          setOpen((prev) => !prev);
        }}
        style={{
          width: compact ? 24 : 28,
          height: compact ? 22 : 26,
          borderRadius: 7,
          border: `1px solid ${open ? 'var(--accent)' : 'var(--recessed-border)'}`,
          background: open ? 'var(--accent-soft)' : 'var(--recessed-bg)',
          color: open ? 'var(--accent-text)' : 'var(--text)',
          display: 'grid',
          placeItems: 'center',
          cursor: 'pointer',
          padding: 0,
          transition: 'border-color 0.12s, background 0.12s'
        }}
      >
        <NavGlyph name={value || 'home'} size={compact ? 12 : 13} />
      </button>

      {open &&
        popoverPos &&
        createPortal(
          <div
            ref={menuRef}
            data-nav-icon-picker="true"
            onKeyDown={handleGridKeyDown}
            style={{
              position: 'fixed',
              top: popoverPos.top,
              left: popoverPos.left,
              zIndex: 280,
              width: 222,
              padding: 8,
              borderRadius: 12,
              background: 'var(--glass-bg-strong)',
              border: '1px solid var(--glass-border-strong)',
              boxShadow: 'var(--glass-shadow)',
              display: 'flex',
              flexDirection: 'column',
              gap: 7
            }}
          >
            <input
              ref={searchRef}
              className="input"
              aria-label="Filter navigation icons"
              placeholder="Filter icons..."
              style={{ height: 25, fontSize: 11, padding: '2px 8px' }}
              value={query}
              onChange={(e) => {
                setQuery(e.target.value);
                setFocusedIdx(0);
                setHoveredOpt(null);
              }}
            />

            {filteredIcons.length === 0 ? (
              <div style={{ padding: '14px 6px', textAlign: 'center', fontSize: 11, color: 'var(--text-soft)' }}>
                No icons match &ldquo;{query.trim()}&rdquo;
              </div>
            ) : (
              <div
                role="listbox"
                aria-label="Choose navigation icon"
                style={{
                  display: 'grid',
                  gridTemplateColumns: 'repeat(6, minmax(0, 1fr))',
                  gap: 3
                }}
              >
                {filteredIcons.map((opt, idx) => {
                  const active = (value || 'home') === opt.id;
                  const isFocused = idx === focusedIdx;
                  return (
                    <button
                      key={opt.id}
                      type="button"
                      role="option"
                      aria-selected={active}
                      title={opt.label}
                      onMouseEnter={() => {
                        setHoveredOpt(opt);
                        setFocusedIdx(idx);
                      }}
                      onFocus={() => {
                        setHoveredOpt(opt);
                        setFocusedIdx(idx);
                      }}
                      onClick={() => {
                        onChange(opt.id);
                        setOpen(false);
                      }}
                      style={{
                        width: 31,
                        height: 28,
                        borderRadius: 7,
                        border: `1px solid ${
                          active
                            ? 'var(--accent)'
                            : isFocused
                              ? 'var(--glass-border-strong)'
                              : 'transparent'
                        }`,
                        background: active
                          ? 'var(--accent-soft)'
                          : isFocused
                            ? 'var(--hover-bg)'
                            : 'transparent',
                        color: active ? 'var(--accent-text)' : 'var(--text-muted)',
                        display: 'grid',
                        placeItems: 'center',
                        cursor: 'pointer',
                        padding: 0
                      }}
                    >
                      <NavGlyph name={opt.id} size={13.5} />
                    </button>
                  );
                })}
              </div>
            )}

            <div
              style={{
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'space-between',
                gap: 6,
                paddingTop: 5,
                borderTop: '1px solid var(--glass-border)',
                fontSize: 10.5,
                color: 'var(--text-muted)'
              }}
            >
              <span style={{ fontWeight: 600, color: 'var(--text)', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                {activeFooterOpt.label}
              </span>
              <span className="mono" style={{ fontSize: 9.5, color: 'var(--text-soft)', flexShrink: 0 }}>
                {filteredIcons.length} {filteredIcons.length === 1 ? 'icon' : 'icons'}
              </span>
            </div>
          </div>,
          document.body
        )}
    </div>
  );
};
