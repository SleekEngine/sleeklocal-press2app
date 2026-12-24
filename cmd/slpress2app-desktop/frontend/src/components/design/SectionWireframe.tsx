import React from 'react';

interface SectionWireframeProps {
  type: string;
  accent?: string;
}

/**
 * Lightweight inline SVG mini-wireframes for the unified "+ Add Section" visual drawer.
 * Zero external image assets or heavy DOM nodes — instant render in Light & Dark modes.
 */
export const SectionWireframe: React.FC<SectionWireframeProps> = ({ type, accent = '#2563EB' }) => {
  const fill = 'var(--recessed-bg)';
  const stroke = 'var(--glass-border-strong)';
  const ink = 'var(--text-soft)';

  switch (type) {
    case 'hero_slider':
    case 'cta_banner':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          <rect x="2" y="2" width="84" height="32" rx="6" fill={accent} fillOpacity="0.18" stroke={accent} strokeOpacity="0.45" />
          <rect x="8" y="8" width="24" height="4" rx="2" fill={accent} />
          <rect x="8" y="15" width="46" height="4" rx="2" fill={ink} fillOpacity="0.65" />
          <rect x="8" y="23" width="22" height="6" rx="3" fill={accent} />
        </svg>
      );
    case 'bento_grid':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          <rect x="2" y="2" width="44" height="32" rx="5" fill={accent} fillOpacity="0.22" stroke={accent} strokeOpacity="0.4" />
          <rect x="50" y="2" width="36" height="14" rx="4" fill={fill} stroke={stroke} />
          <rect x="50" y="20" width="36" height="14" rx="4" fill={fill} stroke={stroke} />
        </svg>
      );
    case 'product_grid':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          <rect x="2" y="2" width="40" height="32" rx="5" fill={fill} stroke={stroke} />
          <rect x="6" y="6" width="32" height="14" rx="3" fill={accent} fillOpacity="0.16" />
          <rect x="6" y="23" width="22" height="3" rx="1.5" fill={ink} fillOpacity="0.6" />
          <rect x="6" y="28" width="14" height="3" rx="1.5" fill={accent} />
          <rect x="46" y="2" width="40" height="32" rx="5" fill={fill} stroke={stroke} />
          <rect x="50" y="6" width="32" height="14" rx="3" fill={accent} fillOpacity="0.16" />
          <rect x="50" y="23" width="22" height="3" rx="1.5" fill={ink} fillOpacity="0.6" />
          <rect x="50" y="28" width="14" height="3" rx="1.5" fill={accent} />
        </svg>
      );
    case 'product_carousel':
    case 'promo_banner_grid':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          <rect x="2" y="4" width="30" height="28" rx="5" fill={fill} stroke={stroke} />
          <rect x="36" y="4" width="30" height="28" rx="5" fill={fill} stroke={stroke} />
          <rect x="70" y="4" width="16" height="28" rx="5" fill={accent} fillOpacity="0.16" stroke={accent} strokeOpacity="0.4" />
        </svg>
      );
    case 'category_strip':
    case 'brand_strip':
    case 'tabbed_feed':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          <rect x="2" y="10" width="24" height="14" rx="7" fill={accent} />
          <rect x="30" y="10" width="24" height="14" rx="7" fill={fill} stroke={stroke} />
          <rect x="58" y="10" width="28" height="14" rx="7" fill={fill} stroke={stroke} />
        </svg>
      );
    case 'stories_bar':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          {[14, 34, 54, 74].map((cx, i) => (
            <circle key={cx} cx={cx} cy="18" r="10" fill={i === 0 ? accent : fill} fillOpacity={i === 0 ? 0.22 : 1} stroke={i === 0 ? accent : stroke} strokeWidth="1.5" />
          ))}
        </svg>
      );
    case 'flash_sale_countdown':
    case 'announcement_bar':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          <rect x="2" y="8" width="84" height="20" rx="6" fill={accent} fillOpacity="0.18" stroke={accent} strokeOpacity="0.45" />
          <rect x="8" y="15" width="32" height="5" rx="2.5" fill={accent} />
          <rect x="52" y="13" width="12" height="9" rx="3" fill={accent} />
          <rect x="68" y="13" width="12" height="9" rx="3" fill={accent} />
        </svg>
      );
    case 'posts_feed':
    case 'feature_cards':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          <rect x="2" y="3" width="84" height="13" rx="4" fill={fill} stroke={stroke} />
          <rect x="6" y="6" width="12" height="7" rx="2" fill={accent} fillOpacity="0.28" />
          <rect x="22" y="7" width="44" height="3" rx="1.5" fill={ink} fillOpacity="0.65" />
          <rect x="2" y="20" width="84" height="13" rx="4" fill={fill} stroke={stroke} />
          <rect x="6" y="23" width="12" height="7" rx="2" fill={accent} fillOpacity="0.28" />
          <rect x="22" y="24" width="38" height="3" rx="1.5" fill={ink} fillOpacity="0.65" />
        </svg>
      );
    case 'contact_form':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          <rect x="4" y="3" width="80" height="8" rx="3" fill={fill} stroke={stroke} />
          <rect x="4" y="14" width="80" height="8" rx="3" fill={fill} stroke={stroke} />
          <rect x="4" y="25" width="34" height="8" rx="4" fill={accent} />
        </svg>
      );
    case 'faq_accordion':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          <rect x="4" y="3" width="80" height="9" rx="3" fill={fill} stroke={stroke} />
          <rect x="4" y="14" width="80" height="9" rx="3" fill={fill} stroke={stroke} />
          <rect x="4" y="25" width="80" height="8" rx="3" fill={fill} stroke={stroke} />
        </svg>
      );
    case 'video_spotlight':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          <rect x="4" y="2" width="80" height="32" rx="6" fill={fill} stroke={stroke} />
          <circle cx="44" cy="18" r="9" fill={accent} />
          <polygon points="42,14 49,18 42,22" fill="#FFFFFF" />
        </svg>
      );
    case 'search_bar':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          <rect x="4" y="10" width="80" height="16" rx="8" fill={fill} stroke={stroke} />
          <circle cx="15" cy="18" r="3.5" fill="none" stroke={accent} strokeWidth="1.5" />
          <rect x="24" y="16" width="34" height="4" rx="2" fill={ink} fillOpacity="0.45" />
        </svg>
      );
    case 'trust_strip':
    case 'reviews_carousel':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          {[4, 32, 60].map((x) => (
            <g key={x}>
              <rect x={x} y="6" width="24" height="24" rx="5" fill={fill} stroke={stroke} />
              <circle cx={x + 12} cy="15" r="4" fill={accent} fillOpacity="0.3" />
              <rect x={x + 5} y="22" width="14" height="3" rx="1.5" fill={ink} fillOpacity="0.55" />
            </g>
          ))}
        </svg>
      );
    case 'pricing_tiers':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          <rect x="4" y="4" width="38" height="28" rx="5" fill={fill} stroke={stroke} />
          <rect x="9" y="9" width="16" height="4" rx="2" fill={ink} fillOpacity="0.6" />
          <rect x="9" y="16" width="24" height="3" rx="1.5" fill={ink} fillOpacity="0.35" />
          <rect x="9" y="23" width="28" height="5" rx="2.5" fill={accent} fillOpacity="0.3" />
          <rect x="46" y="2" width="38" height="32" rx="5" fill={accent} fillOpacity="0.14" stroke={accent} strokeWidth="1.4" />
          <rect x="51" y="7" width="18" height="4" rx="2" fill={accent} />
          <rect x="51" y="14" width="24" height="3" rx="1.5" fill={ink} fillOpacity="0.55" />
          <rect x="51" y="22" width="28" height="6" rx="3" fill={accent} />
        </svg>
      );
    case 'booking_slots':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          <rect x="4" y="3" width="18" height="8" rx="4" fill={accent} />
          <rect x="26" y="3" width="18" height="8" rx="4" fill={fill} stroke={stroke} />
          <rect x="48" y="3" width="18" height="8" rx="4" fill={fill} stroke={stroke} />
          <rect x="4" y="14" width="24" height="8" rx="3" fill={accent} fillOpacity="0.22" stroke={accent} />
          <rect x="32" y="14" width="24" height="8" rx="3" fill={fill} stroke={stroke} />
          <rect x="60" y="14" width="24" height="8" rx="3" fill={fill} stroke={stroke} />
          <rect x="4" y="26" width="80" height="7" rx="3.5" fill={accent} />
        </svg>
      );
    case 'team_grid':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          <rect x="4" y="3" width="38" height="30" rx="5" fill={fill} stroke={stroke} />
          <circle cx="23" cy="13" r="5.5" fill={accent} fillOpacity="0.35" />
          <rect x="12" y="22" width="22" height="3" rx="1.5" fill={ink} fillOpacity="0.6" />
          <rect x="15" y="27" width="16" height="2.5" rx="1.2" fill={accent} />
          <rect x="46" y="3" width="38" height="30" rx="5" fill={fill} stroke={stroke} />
          <circle cx="65" cy="13" r="5.5" fill={accent} fillOpacity="0.35" />
          <rect x="54" y="22" width="22" height="3" rx="1.5" fill={ink} fillOpacity="0.6" />
          <rect x="57" y="27" width="16" height="2.5" rx="1.2" fill={accent} />
        </svg>
      );
    case 'location_hours':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          <rect x="4" y="3" width="80" height="30" rx="5" fill={fill} stroke={stroke} />
          <circle cx="13" cy="12" r="4" fill={accent} />
          <rect x="21" y="9" width="34" height="4" rx="2" fill={ink} fillOpacity="0.65" />
          <rect x="62" y="8" width="17" height="6" rx="3" fill="#10B981" fillOpacity="0.28" />
          <rect x="10" y="22" width="32" height="7" rx="3.5" fill={fill} stroke={stroke} />
          <rect x="46" y="22" width="32" height="7" rx="3.5" fill={accent} />
        </svg>
      );
    case 'stats_counter':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          <rect x="4" y="5" width="80" height="26" rx="5" fill={fill} stroke={stroke} />
          {[16, 44, 72].map((cx) => (
            <g key={cx}>
              <rect x={cx - 8} y="11" width="16" height="6" rx="2" fill={accent} />
              <rect x={cx - 9} y="21" width="18" height="3" rx="1.5" fill={ink} fillOpacity="0.5" />
            </g>
          ))}
        </svg>
      );
    case 'loyalty_card':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          <rect x="4" y="3" width="80" height="30" rx="6" fill={accent} fillOpacity="0.24" stroke={accent} />
          <rect x="10" y="8" width="28" height="4" rx="2" fill={accent} />
          {[15, 27, 39, 51, 63].map((cx, i) => (
            <circle key={cx} cx={cx} cy="22" r="4" fill={i < 3 ? accent : fill} stroke={accent} strokeWidth="1" />
          ))}
        </svg>
      );
    case 'schedule_timeline':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          <line x1="12" y1="8" x2="12" y2="28" stroke={stroke} strokeWidth="1.5" />
          {[8, 18, 28].map((cy) => (
            <g key={cy}>
              <circle cx="12" cy={cy} r="3" fill={accent} />
              <rect x="20" y={cy - 2.5} width="20" height="4" rx="2" fill={accent} fillOpacity="0.7" />
              <rect x="44" y={cy - 2.5} width="36" height="4" rx="2" fill={ink} fillOpacity="0.5" />
            </g>
          ))}
        </svg>
      );
    case 'legal_links':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          <rect x="4" y="4" width="80" height="28" rx="5" fill={fill} stroke={stroke} />
          <rect x="10" y="9" width="22" height="7" rx="3.5" fill={accent} fillOpacity="0.22" />
          <rect x="36" y="9" width="20" height="7" rx="3.5" fill={accent} fillOpacity="0.22" />
          <rect x="60" y="9" width="18" height="7" rx="3.5" fill={accent} fillOpacity="0.22" />
          <rect x="10" y="20" width="28" height="7" rx="3.5" fill={fill} stroke={stroke} />
          <rect x="42" y="20" width="26" height="7" rx="3.5" fill={fill} stroke={stroke} />
        </svg>
      );
    case 'quick_action_grid':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          {[4, 25, 46, 67].map((x) => (
            <g key={x}>
              <rect x={x} y="5" width="17" height="26" rx="4" fill={fill} stroke={stroke} />
              <rect x={x + 4} y="9" width="9" height="9" rx="3" fill={accent} fillOpacity="0.28" />
              <rect x={x + 3} y="22" width="11" height="3" rx="1.5" fill={ink} fillOpacity="0.55" />
            </g>
          ))}
        </svg>
      );
    case 'listing_cards':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          <rect x="4" y="2" width="80" height="32" rx="5" fill={fill} stroke={stroke} />
          <rect x="8" y="6" width="32" height="24" rx="3" fill={accent} fillOpacity="0.22" />
          <rect x="11" y="22" width="16" height="5" rx="2.5" fill={accent} />
          <rect x="45" y="7" width="32" height="4" rx="2" fill={ink} fillOpacity="0.7" />
          <rect x="45" y="14" width="24" height="3" rx="1.5" fill={ink} fillOpacity="0.4" />
          <rect x="45" y="22" width="10" height="5" rx="2" fill={accent} fillOpacity="0.2" />
          <rect x="57" y="22" width="10" height="5" rx="2" fill={accent} fillOpacity="0.2" />
          <rect x="69" y="22" width="10" height="5" rx="2" fill={accent} fillOpacity="0.2" />
        </svg>
      );
    case 'category_grid':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          <rect x="4" y="2" width="38" height="15" rx="4" fill={accent} fillOpacity="0.22" stroke={accent} strokeOpacity="0.45" />
          <rect x="8" y="10" width="18" height="3" rx="1.5" fill={accent} />
          <rect x="46" y="2" width="38" height="15" rx="4" fill={fill} stroke={stroke} />
          <rect x="50" y="10" width="18" height="3" rx="1.5" fill={ink} fillOpacity="0.6" />
          <rect x="4" y="19" width="38" height="15" rx="4" fill={fill} stroke={stroke} />
          <rect x="8" y="27" width="18" height="3" rx="1.5" fill={ink} fillOpacity="0.6" />
          <rect x="46" y="19" width="38" height="15" rx="4" fill={accent} fillOpacity="0.16" stroke={accent} strokeOpacity="0.35" />
          <rect x="50" y="27" width="18" height="3" rx="1.5" fill={accent} />
        </svg>
      );
    case 'image_gallery':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          {[4, 32, 60].map((x, idx) => (
            <g key={x}>
              <rect x={x} y="3" width="24" height="30" rx="4" fill={idx === 1 ? accent : fill} fillOpacity={idx === 1 ? 0.2 : 1} stroke={idx === 1 ? accent : stroke} />
              <circle cx={x + 8} cy="12" r="2.5" fill={accent} fillOpacity="0.6" />
              <path d={`M${x + 4} 27 L${x + 11} 19 L${x + 16} 24 L${x + 20} 21 L${x + 22} 27 Z`} fill={ink} fillOpacity="0.35" />
            </g>
          ))}
        </svg>
      );
    case 'menu_list':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          {[3, 19].map((y) => (
            <g key={y}>
              <rect x="4" y={y} width="80" height="14" rx="4" fill={fill} stroke={stroke} />
              <rect x="7" y={y + 2.5} width="9" height="9" rx="2.5" fill={accent} fillOpacity="0.28" />
              <rect x="20" y={y + 3.5} width="26" height="3" rx="1.5" fill={ink} fillOpacity="0.7" />
              <rect x="20" y={y + 8.5} width="16" height="2.5" rx="1.2" fill={ink} fillOpacity="0.35" />
              <rect x="58" y={y + 4.5} width="12" height="5" rx="2.5" fill={accent} fillOpacity="0.25" />
              <circle cx="77" cy={y + 7} r="4" fill={accent} />
            </g>
          ))}
        </svg>
      );
    case 'newsletter_card':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          <rect x="4" y="3" width="80" height="30" rx="6" fill={accent} fillOpacity="0.14" stroke={accent} strokeOpacity="0.45" />
          <rect x="10" y="8" width="38" height="4" rx="2" fill={accent} />
          <rect x="10" y="14" width="54" height="2.5" rx="1.2" fill={ink} fillOpacity="0.45" />
          <rect x="10" y="20" width="44" height="9" rx="4.5" fill={fill} stroke={stroke} />
          <rect x="57" y="20" width="21" height="9" rx="4.5" fill={accent} />
        </svg>
      );
    case 'order_status_card':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          <rect x="4" y="7" width="80" height="22" rx="11" fill={fill} stroke={accent} strokeOpacity="0.55" />
          <circle cx="15" cy="18" r="4" fill="#10B981" />
          <rect x="24" y="13" width="34" height="4" rx="2" fill={ink} fillOpacity="0.7" />
          <rect x="24" y="19.5" width="22" height="3" rx="1.5" fill={accent} />
          <path d="M72 14 L76 18 L72 22" fill="none" stroke={accent} strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" />
        </svg>
      );
    case 'before_after':
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          <rect x="4" y="3" width="40" height="30" rx="5" fill={fill} stroke={stroke} />
          <rect x="44" y="3" width="40" height="30" rx="5" fill={accent} fillOpacity="0.24" stroke={accent} strokeOpacity="0.55" />
          <line x1="44" y1="3" x2="44" y2="33" stroke={accent} strokeWidth="2" />
          <circle cx="44" cy="18" r="6" fill={accent} />
          <path d="M42.2 16 L40.5 18 L42.2 20 M45.8 16 L47.5 18 L45.8 20" fill="none" stroke="#FFFFFF" strokeWidth="1.3" strokeLinecap="round" strokeLinejoin="round" />
        </svg>
      );
    default:
      return (
        <svg viewBox="0 0 88 36" width="84" height="34" aria-hidden="true">
          <rect x="4" y="4" width="80" height="28" rx="5" fill={fill} stroke={stroke} />
          <rect x="10" y="11" width="38" height="4" rx="2" fill={accent} fillOpacity="0.7" />
          <rect x="10" y="19" width="60" height="3" rx="1.5" fill={ink} fillOpacity="0.45" />
          <rect x="10" y="24" width="44" height="3" rx="1.5" fill={ink} fillOpacity="0.3" />
        </svg>
      );
  }
};
