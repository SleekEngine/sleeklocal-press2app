function e(e){let t=[],n=new Set,r=new Set(e.bottom_tabs.map(e=>e.screen_id)),i=[...e.screens.filter(e=>e.kind!==`detail`&&r.has(e.id)),...e.screens.filter(e=>e.kind!==`detail`&&!r.has(e.id)&&!e.id.includes(`_copy`))];for(let e of i)n.has(e.id)||t.length>=6||(n.add(e.id),t.push({id:`drw-${e.id}`,label:e.title,icon:e.icon||`layers`,target:e.id,section:`main`}));let a=e.screens.some(e=>e.blocks.some(e=>[`product_grid`,`cart_summary`,`checkout_handoff`].includes(e.type)));return a&&t.push({id:`drw-orders`,label:`My Orders`,icon:`package`,target:`/account/orders`,section:`main`},{id:`drw-wishlist`,label:`Saved & Wishlist`,icon:`heart`,target:`/account/wishlist`,section:`main`}),t.push({id:`drw-privacy`,label:`Privacy Policy`,icon:`shield`,target:`legal:privacy`,section:`legal`},{id:`drw-terms`,label:`Terms of Service`,icon:`file-text`,target:`legal:terms`,section:`legal`}),a&&t.push({id:`drw-refunds`,label:`Refund Policy`,icon:`rotate-ccw`,target:`legal:refunds`,section:`legal`}),t}function t(e,t,n,r,i,a,o){let s=e?.mode===`wp_sync`||e?.mode===`native_draft`?e.mode:o?`wp_sync`:`native_draft`,c=(e?.wp_slug||``).trim().replace(/^\/+|\/+$/g,``)||i,l=(e?.public_url||``).trim()||(o&&s===`wp_sync`?`${o}/${c}`:``);return{enabled:t?!0:e?.enabled===void 0?n:!!e.enabled,mode:s,title:(e?.title||``).trim()||r,wp_slug:c,wp_page_id:typeof e?.wp_page_id==`number`?e.wp_page_id:0,public_url:l,body:(e?.body||``).trim()||a}}function n(e){let t=e.system_screens?.legal,n=e.screens.some(e=>e.blocks.some(e=>e.visible&&[`product_grid`,`product_detail`,`cart_summary`,`checkout_handoff`,`flash_sale_countdown`,`product_carousel`].includes(e.type))),r=1;return(t?.terms?.enabled===void 0||t.terms.enabled)&&r++,(t?.refunds?.enabled===void 0||t.refunds.enabled)&&r++,(t?.shipping?.enabled===void 0?n:t.shipping.enabled)&&r++,(t?.accessibility?.enabled===void 0||t.accessibility.enabled)&&r++,t?.imprint?.enabled!==void 0&&t.imprint.enabled&&r++,r}function r(e,t){let n=a(e),r={...n.legal,privacy:{...n.legal.privacy},terms:{...n.legal.terms},refunds:{...n.legal.refunds},shipping:{...n.legal.shipping},accessibility:{...n.legal.accessibility},imprint:{...n.legal.imprint}},i=[`privacy`,`terms`,`refunds`,`shipping`,`accessibility`,`imprint`],o=0;for(let e of i){let n=t.matches?.[e];n&&(o++,r[e]={...r[e],enabled:!0,mode:`wp_sync`,wp_slug:n.slug||r[e].wp_slug,wp_page_id:n.page_id||0,public_url:n.url||r[e].public_url,title:n.title||r[e].title})}return{updated:{...e,system_screens:{...n,legal:r}},matchedCount:o}}function i(t){let n=t.theme.drawer_items;return Array.isArray(n)?n:e(t)}function a(e){let n=e.system_screens||{},r=(e.name||`My App`).trim(),i=e.theme.primary_hex||`#2563EB`,a=(n.splash?.bg_hex||e.publish.splash_bg||`#090E17`).trim()||`#090E17`,o=n.splash?.variant===`light`||n.splash?.variant===`dark`?n.splash.variant:a.toUpperCase()===`#FFFFFF`||a.toUpperCase()===`#FAF8F5`?`light`:`dark`,s=[{id:`slide-1`,icon:`sparkles`,title:`Welcome to ${r}`,subtitle:`Fast, calm native browsing synced live with your store and stories.`,photo:`heroDesk`},{id:`slide-2`,icon:`shopping-bag`,title:`Shop & Save Favorites`,subtitle:`Add to cart in one tap, save items for later, and check out securely.`,photo:`keyboard`},{id:`slide-3`,icon:`bell`,title:`Stay in the Loop`,subtitle:`Track orders, read offline articles, and catch seasonal drops early.`,photo:`headphones`}],c=Array.isArray(n.welcome?.slides)&&n.welcome.slides.length>=2?n.welcome.slides.slice(0,4):s,l=(e.source?.wp_url||``).trim().replace(/\/+$/,``),u=/^https:\/\//i.test(l)?l:``,d=e.screens.some(e=>e.blocks.some(e=>e.visible&&[`product_grid`,`product_detail`,`cart_summary`,`checkout_handoff`,`flash_sale_countdown`,`product_carousel`].includes(e.type))),f=(n.legal?.company_name||e.source?.site_name||r).trim(),p=(n.legal?.contact_email||e.publish?.support_email||``).trim(),m=p||`our support team inside the app`;return{splash:{bg_style:n.splash?.bg_style===`gradient`?`gradient`:`solid`,bg_hex:a,gradient_end_hex:(n.splash?.gradient_end_hex||i).trim()||i,logo_mode:n.splash?.logo_mode===`monogram`||n.splash?.logo_mode===`icon`?n.splash.logo_mode:`auto`,tagline:n.splash?.tagline??``,variant:o,loader:n.splash?.loader===`spinner`||n.splash?.loader===`dots`?n.splash.loader:`none`},welcome:{enabled:!!n.welcome?.enabled,skip_label:n.welcome?.skip_label||`Skip`,cta_label:n.welcome?.cta_label||`Get Started`,slides:c},auth:{header_style:n.auth?.header_style===`minimal`||n.auth?.header_style===`centered`?n.auth.header_style:`branded`,show_logo:n.auth?.show_logo!==!1,headline:n.auth?.headline||`Welcome back`,subtitle:n.auth?.subtitle||`Sign in to sync your cart, track orders, and manage saved items.`,register_headline:n.auth?.register_headline||`Create your account`,register_subtitle:n.auth?.register_subtitle||`Enjoy faster checkout, order tracking, and saved favorites.`,reset_headline:n.auth?.reset_headline||`Reset Password`,reset_subtitle:n.auth?.reset_subtitle||`Enter your account email to receive reset instructions.`,reset_button:n.auth?.reset_button||`Send Reset Link`,allow_guest_browse:n.auth?.allow_guest_browse!==!1},empty_states:{illustration_style:n.empty_states?.illustration_style===`minimal`||n.empty_states?.illustration_style===`outlined`?n.empty_states.illustration_style:`icon_badge`,cart:{headline:n.empty_states?.cart?.headline||`Your cart is empty`,message:n.empty_states?.cart?.message||`Add products from the catalog to start checkout.`,cta_label:n.empty_states?.cart?.cta_label||`Browse Catalog`},search:{headline:n.empty_states?.search?.headline||`No matching results`,message:n.empty_states?.search?.message||`Try a shorter keyword or browse popular categories.`,cta_label:n.empty_states?.search?.cta_label||`Clear Search`},orders:{headline:n.empty_states?.orders?.headline||`No orders yet`,message:n.empty_states?.orders?.message||`Your completed purchases and live shipment tracking will appear here.`,cta_label:n.empty_states?.orders?.cta_label||`Start Shopping`},wishlist:{headline:n.empty_states?.wishlist?.headline||`Nothing saved yet`,message:n.empty_states?.wishlist?.message||`Tap the heart icon on any item to save it for later.`,cta_label:n.empty_states?.wishlist?.cta_label||`Explore Picks`}},offline_not_found:{offline_headline:n.offline_not_found?.offline_headline||`Offline Mode`,offline_message:n.offline_not_found?.offline_message||`Viewing cached products & articles. Reconnect to refresh.`,offline_retry_label:n.offline_not_found?.offline_retry_label||`Retry`,not_found_headline:n.offline_not_found?.not_found_headline||`Page not found`,not_found_message:n.offline_not_found?.not_found_message||`The page or link you opened isn't available in this app.`,not_found_cta_label:n.offline_not_found?.not_found_cta_label||`Back to Home`},legal:{company_name:f,contact_email:p,grievance_officer_name:(n.legal?.grievance_officer_name||``).trim(),grievance_officer_email:(n.legal?.grievance_officer_email||``).trim(),privacy:t(n.legal?.privacy,!0,!0,`Privacy Policy`,`privacy-policy`,`Starter Draft — Customize and review with legal counsel for your jurisdiction (not legal advice).

1. Who We Are
${f} operates this mobile application to deliver products, articles, and customer account services.

2. Data We Collect
We collect only the information you provide directly, such as your name, email address, and order details when you sign in or place an order.

3. Your Privacy Rights & Erasure
You may access, update, or permanently delete your account anytime from Profile -> Delete Account, or contact ${m}.`,u),terms:t(n.legal?.terms,!1,!0,`Terms of Service`,`terms`,`Starter Draft — Customize and review with legal counsel for your jurisdiction (not legal advice).

1. Acceptance of Terms
By using the ${f} mobile app, you agree to these Terms of Service.

2. Accounts & Acceptable Use
You are responsible for keeping your login credentials confidential. Abusive content may be reported and removed.

3. Contact
Questions about these terms can be directed to ${m}.`,u),refunds:t(n.legal?.refunds,!1,!0,`Refund & Return Policy`,`refund_returns`,`Starter Draft — Customize and review with legal counsel for your jurisdiction (not legal advice).

1. Returns & Cancellations
Unused physical items purchased from ${f} may be returned within 30 days of delivery. Pending orders can be cancelled prior to shipment in My Orders.

2. Digital Purchases & App Store Billing
Digital content billed through Apple In-App Purchase or Google Play Billing is governed by Apple App Store or Google Play refund policies.

3. Contact
Contact ${m} with your order number.`,u),shipping:t(n.legal?.shipping,!1,d,`Shipping & Delivery Policy`,`shipping-policy`,`Starter Draft — Customize and review with legal counsel for your jurisdiction (not legal advice).

1. Processing Times
Orders placed with ${f} are typically processed within 1–2 business days.

2. Delivery & Tracking
Shipping methods and rates are calculated at checkout, with tracking available inside My Orders.

3. Questions
Contact ${m}.`,u),accessibility:t(n.legal?.accessibility,!1,!0,`Accessibility Statement`,`accessibility`,`Starter Draft — Customize and review with legal counsel for your jurisdiction (not legal advice).

1. Our Commitment (EAA / WCAG 2.2 AA)
${f} is committed to WCAG 2.2 Level AA and European Accessibility Act (EAA 2025) accessibility.

2. Built-in Features
Supports dynamic system text scaling, screen reader labels, high-contrast palettes, and >= 44pt touch targets.

3. Accessibility Feedback
Please contact ${m} if you encounter any barrier.`,u),imprint:t(n.legal?.imprint,!1,!1,`Business Disclosure (Imprint)`,`imprint`,`Starter Draft — Customize and review with legal counsel for your jurisdiction (not legal advice).

Provider Information (Impressum / EU Commercial Disclosure)
Business Name: ${f}
Contact: ${m}
Registered Address: [Add Street Address, City, Postal Code, Country]
Registration / VAT ID: [Add Company Registry & VAT Number if applicable]`,u)}}}export{i as a,a as i,e as n,n as r,r as t};