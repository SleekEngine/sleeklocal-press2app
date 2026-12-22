import{y as e}from"./index-D6aOR7VL.js";var t={name:`package`,size:24,node:[[`path`,{d:`M11 21.73a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73z`,key:`1a0edw`}],[`path`,{d:`M12 22V12`,key:`d0xqtd`}],[`polyline`,{points:`3.29 7 12 12 20.71 7`,key:`ousv84`}],[`path`,{d:`m7.5 4.27 9 5.15`,key:`1c824w`}]]};t.node;var n=e(t);function r(e){let t=[],n=new Set,r=new Set(e.bottom_tabs.map(e=>e.screen_id)),i=[...e.screens.filter(e=>e.kind!==`detail`&&r.has(e.id)),...e.screens.filter(e=>e.kind!==`detail`&&!r.has(e.id)&&!e.id.includes(`_copy`))];for(let e of i)n.has(e.id)||t.length>=6||(n.add(e.id),t.push({id:`drw-${e.id}`,label:e.title,icon:e.icon||`layers`,target:e.id,section:`main`}));let a=e.screens.some(e=>e.blocks.some(e=>[`product_grid`,`cart_summary`,`checkout_handoff`].includes(e.type)));return a&&t.push({id:`drw-orders`,label:`My Orders`,icon:`package`,target:`/account/orders`,section:`main`},{id:`drw-wishlist`,label:`Saved & Wishlist`,icon:`heart`,target:`/account/wishlist`,section:`main`}),t.push({id:`drw-privacy`,label:`Privacy Policy`,icon:`shield`,target:`legal:privacy`,section:`legal`},{id:`drw-terms`,label:`Terms of Service`,icon:`file-text`,target:`legal:terms`,section:`legal`}),a&&t.push({id:`drw-refunds`,label:`Refund Policy`,icon:`rotate-ccw`,target:`legal:refunds`,section:`legal`}),t}function i(e,t,n,r,i,a,o){let s=e?.mode===`wp_sync`||e?.mode===`native_draft`?e.mode:o?`wp_sync`:`native_draft`,c=(e?.wp_slug||``).trim().replace(/^\/+|\/+$/g,``)||i,l=(e?.public_url||``).trim()||(o&&s===`wp_sync`?`${o}/${c}`:``);return{enabled:t?!0:e?.enabled===void 0?n:!!e.enabled,mode:s,title:(e?.title||``).trim()||r,wp_slug:c,wp_page_id:typeof e?.wp_page_id==`number`?e.wp_page_id:0,public_url:l,body:(e?.body||``).trim()||a}}function a(e){let t=e.system_screens?.legal,n=e.screens.some(e=>e.blocks.some(e=>e.visible&&[`product_grid`,`product_detail`,`cart_summary`,`checkout_handoff`,`flash_sale_countdown`,`product_carousel`].includes(e.type))),r=1;return(t?.terms?.enabled===void 0||t.terms.enabled)&&r++,(t?.refunds?.enabled===void 0||t.refunds.enabled)&&r++,(t?.shipping?.enabled===void 0?n:t.shipping.enabled)&&r++,(t?.accessibility?.enabled===void 0||t.accessibility.enabled)&&r++,t?.imprint?.enabled!==void 0&&t.imprint.enabled&&r++,r}function o(e,t){let n=c(e),r={...n.legal,privacy:{...n.legal.privacy},terms:{...n.legal.terms},refunds:{...n.legal.refunds},shipping:{...n.legal.shipping},accessibility:{...n.legal.accessibility},imprint:{...n.legal.imprint}},i=[`privacy`,`terms`,`refunds`,`shipping`,`accessibility`,`imprint`],a=0;for(let e of i){let n=t.matches?.[e];n&&(a++,r[e]={...r[e],enabled:!0,mode:`wp_sync`,wp_slug:n.slug||r[e].wp_slug,wp_page_id:n.page_id||0,public_url:n.url||r[e].public_url,title:n.title||r[e].title})}return{updated:{...e,system_screens:{...n,legal:r}},matchedCount:a}}function s(e){let t=e.theme.drawer_items;return Array.isArray(t)?t:r(e)}function c(e){let t=e.system_screens||{},n=(e.name||`My App`).trim(),r=e.theme.primary_hex||`#2563EB`,a=(t.splash?.bg_hex||e.publish.splash_bg||`#090E17`).trim()||`#090E17`,o=t.splash?.variant===`light`||t.splash?.variant===`dark`?t.splash.variant:a.toUpperCase()===`#FFFFFF`||a.toUpperCase()===`#FAF8F5`?`light`:`dark`,s=[{id:`slide-1`,icon:`sparkles`,title:`Welcome to ${n}`,subtitle:`Fast, calm native browsing synced live with your store and stories.`,photo:`heroDesk`},{id:`slide-2`,icon:`shopping-bag`,title:`Shop & Save Favorites`,subtitle:`Add to cart in one tap, save items for later, and check out securely.`,photo:`keyboard`},{id:`slide-3`,icon:`bell`,title:`Stay in the Loop`,subtitle:`Track orders, read offline articles, and catch seasonal drops early.`,photo:`headphones`}],c=Array.isArray(t.welcome?.slides)&&t.welcome.slides.length>=2?t.welcome.slides.slice(0,4):s,l=(e.source?.wp_url||``).trim().replace(/\/+$/,``),u=/^https:\/\//i.test(l)?l:``,d=e.screens.some(e=>e.blocks.some(e=>e.visible&&[`product_grid`,`product_detail`,`cart_summary`,`checkout_handoff`,`flash_sale_countdown`,`product_carousel`].includes(e.type))),f=(t.legal?.company_name||e.source?.site_name||n).trim(),p=(t.legal?.contact_email||e.publish?.support_email||``).trim(),m=p||`our support team inside the app`;return{splash:{bg_style:t.splash?.bg_style===`gradient`?`gradient`:`solid`,bg_hex:a,gradient_end_hex:(t.splash?.gradient_end_hex||r).trim()||r,logo_mode:t.splash?.logo_mode===`monogram`||t.splash?.logo_mode===`icon`?t.splash.logo_mode:`auto`,tagline:t.splash?.tagline??``,variant:o,loader:t.splash?.loader===`spinner`||t.splash?.loader===`dots`?t.splash.loader:`none`},welcome:{enabled:!!t.welcome?.enabled,skip_label:t.welcome?.skip_label||`Skip`,cta_label:t.welcome?.cta_label||`Get Started`,slides:c},auth:{header_style:t.auth?.header_style===`minimal`||t.auth?.header_style===`centered`?t.auth.header_style:`branded`,show_logo:t.auth?.show_logo!==!1,headline:t.auth?.headline||`Welcome back`,subtitle:t.auth?.subtitle||`Sign in to sync your cart, track orders, and manage saved items.`,register_headline:t.auth?.register_headline||`Create your account`,register_subtitle:t.auth?.register_subtitle||`Enjoy faster checkout, order tracking, and saved favorites.`,allow_guest_browse:t.auth?.allow_guest_browse!==!1},empty_states:{illustration_style:t.empty_states?.illustration_style===`minimal`||t.empty_states?.illustration_style===`outlined`?t.empty_states.illustration_style:`icon_badge`,cart:{headline:t.empty_states?.cart?.headline||`Your cart is empty`,message:t.empty_states?.cart?.message||`Add products from the catalog to start checkout.`,cta_label:t.empty_states?.cart?.cta_label||`Browse Catalog`},search:{headline:t.empty_states?.search?.headline||`No matching results`,message:t.empty_states?.search?.message||`Try a shorter keyword or browse popular categories.`,cta_label:t.empty_states?.search?.cta_label||`Clear Search`},orders:{headline:t.empty_states?.orders?.headline||`No orders yet`,message:t.empty_states?.orders?.message||`Your completed purchases and live shipment tracking will appear here.`,cta_label:t.empty_states?.orders?.cta_label||`Start Shopping`},wishlist:{headline:t.empty_states?.wishlist?.headline||`Nothing saved yet`,message:t.empty_states?.wishlist?.message||`Tap Save on any item to keep it handy for later.`,cta_label:t.empty_states?.wishlist?.cta_label||`Explore Picks`}},offline_not_found:{offline_headline:t.offline_not_found?.offline_headline||`Offline Mode`,offline_message:t.offline_not_found?.offline_message||`Viewing cached products & articles. Reconnect to refresh.`,offline_retry_label:t.offline_not_found?.offline_retry_label||`Retry`,not_found_headline:t.offline_not_found?.not_found_headline||`Page not found`,not_found_message:t.offline_not_found?.not_found_message||`The screen or link you opened isn't available in this app.`,not_found_cta_label:t.offline_not_found?.not_found_cta_label||`Back to Home`},legal:{company_name:f,contact_email:p,grievance_officer_name:(t.legal?.grievance_officer_name||``).trim(),grievance_officer_email:(t.legal?.grievance_officer_email||``).trim(),privacy:i(t.legal?.privacy,!0,!0,`Privacy Policy`,`privacy-policy`,`Starter Draft — Customize and review with legal counsel for your jurisdiction (not legal advice).

1. Who We Are
${f} operates this mobile application to deliver products, articles, and customer account services.

2. Data We Collect
We collect only the information you provide directly, such as your name, email address, and order details when you sign in or place an order.

3. Your Privacy Rights & Erasure
You may access, update, or permanently delete your account anytime from Profile -> Delete Account, or contact ${m}.`,u),terms:i(t.legal?.terms,!1,!0,`Terms of Service`,`terms`,`Starter Draft — Customize and review with legal counsel for your jurisdiction (not legal advice).

1. Acceptance of Terms
By using the ${f} mobile app, you agree to these Terms of Service.

2. Accounts & Acceptable Use
You are responsible for keeping your login credentials confidential. Abusive content may be reported and removed.

3. Contact
Questions about these terms can be directed to ${m}.`,u),refunds:i(t.legal?.refunds,!1,!0,`Refund & Return Policy`,`refund_returns`,`Starter Draft — Customize and review with legal counsel for your jurisdiction (not legal advice).

1. Returns & Cancellations
Unused physical items purchased from ${f} may be returned within 30 days of delivery. Pending orders can be cancelled prior to shipment in My Orders.

2. Digital Purchases & App Store Billing
Digital content billed through Apple In-App Purchase or Google Play Billing is governed by Apple App Store or Google Play refund policies.

3. Contact
Contact ${m} with your order number.`,u),shipping:i(t.legal?.shipping,!1,d,`Shipping & Delivery Policy`,`shipping-policy`,`Starter Draft — Customize and review with legal counsel for your jurisdiction (not legal advice).

1. Processing Times
Orders placed with ${f} are typically processed within 1–2 business days.

2. Delivery & Tracking
Shipping methods and rates are calculated at checkout, with tracking available inside My Orders.

3. Questions
Contact ${m}.`,u),accessibility:i(t.legal?.accessibility,!1,!0,`Accessibility Statement`,`accessibility`,`Starter Draft — Customize and review with legal counsel for your jurisdiction (not legal advice).

1. Our Commitment (EAA / WCAG 2.2 AA)
${f} is committed to WCAG 2.2 Level AA and European Accessibility Act (EAA 2025) accessibility.

2. Built-in Features
Supports dynamic system text scaling, screen reader labels, high-contrast palettes, and >= 44pt touch targets.

3. Accessibility Feedback
Please contact ${m} if you encounter any barrier.`,u),imprint:i(t.legal?.imprint,!1,!1,`Business Disclosure (Imprint)`,`imprint`,`Starter Draft — Customize and review with legal counsel for your jurisdiction (not legal advice).

Provider Information (Impressum / EU Commercial Disclosure)
Business Name: ${f}
Contact: ${m}
Registered Address: [Add Street Address, City, Postal Code, Country]
Registration / VAT ID: [Add Company Registry & VAT Number if applicable]`,u)}}}export{s as a,c as i,r as n,n as o,a as r,o as t};