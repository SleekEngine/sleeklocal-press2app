import React, { useEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import {
  Award,
  Bell,
  Bookmark,
  BookOpen,
  Calendar,
  Compass,
  FileText,
  Gift,
  Globe,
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
  Users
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
  { id: 'settings', label: 'Settings' }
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

export const NavIconPicker: React.FC<NavIconPickerProps> = ({
  value,
  onChange,
  ariaLabel = 'Choose icon',
  compact = false
}) => {
  const [open, setOpen] = useState(false);
  const [popoverPos, setPopoverPos] = useState<{ top: number; left: number } | null>(null);
  const wrapRef = useRef<HTMLDivElement | null>(null);
  const menuRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    if (!open) return;
    const updatePosition = () => {
      const rect = wrapRef.current?.getBoundingClientRect();
      if (!rect) return;
      const menuW = 220;
      const menuH = 156;
      const left = Math.max(8, Math.min(rect.left, window.innerWidth - menuW - 8));
      const preferBelow = rect.bottom + 4 + menuH <= window.innerHeight - 8;
      const top = preferBelow ? rect.bottom + 4 : Math.max(8, rect.top - menuH - 4);
      setPopoverPos({ top, left });
    };
    updatePosition();
    const onPointerDown = (e: MouseEvent) => {
      const target = e.target as Node;
      if (wrapRef.current?.contains(target) || menuRef.current?.contains(target)) {
        return;
      }
      setOpen(false);
    };
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.stopPropagation();
        setOpen(false);
      }
    };
    document.addEventListener('mousedown', onPointerDown);
    document.addEventListener('keydown', onKeyDown);
    window.addEventListener('resize', updatePosition);
    window.addEventListener('scroll', updatePosition, true);
    return () => {
      document.removeEventListener('mousedown', onPointerDown);
      document.removeEventListener('keydown', onKeyDown);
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

  return (
    <div ref={wrapRef} style={{ position: 'relative', flexShrink: 0 }}>
      <button
        type="button"
        aria-label={ariaLabel}
        aria-expanded={open}
        title={`Icon: ${currentOpt.label} (click to change)`}
        onClick={() => setOpen((prev) => !prev)}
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
            role="listbox"
            aria-label="Choose navigation icon"
            style={{
              position: 'fixed',
              top: popoverPos.top,
              left: popoverPos.left,
              zIndex: 280,
              width: 220,
              padding: 7,
              borderRadius: 11,
              background: 'var(--glass-bg-strong)',
              border: '1px solid var(--glass-border-strong)',
              boxShadow: 'var(--glass-shadow)',
              display: 'grid',
              gridTemplateColumns: 'repeat(7, minmax(0, 1fr))',
              gap: 3
            }}
          >
            {NAV_ICON_OPTIONS.map((opt) => {
              const active = (value || 'home') === opt.id;
              return (
                <button
                  key={opt.id}
                  type="button"
                  role="option"
                  aria-selected={active}
                  title={opt.label}
                  onClick={() => {
                    onChange(opt.id);
                    setOpen(false);
                  }}
                  style={{
                    width: 26,
                    height: 26,
                    borderRadius: 7,
                    border: `1px solid ${active ? 'var(--accent)' : 'transparent'}`,
                    background: active ? 'var(--accent-soft)' : 'transparent',
                    color: active ? 'var(--accent-text)' : 'var(--text-muted)',
                    display: 'grid',
                    placeItems: 'center',
                    cursor: 'pointer',
                    padding: 0
                  }}
                >
                  <NavGlyph name={opt.id} size={13} />
                </button>
              );
            })}
          </div>,
          document.body
        )}
    </div>
  );
};
