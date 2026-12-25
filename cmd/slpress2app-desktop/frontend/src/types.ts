export interface UIResult<T = unknown> {
  ok: boolean;
  data?: T;
  error?: {
    code: string;
    message: string;
    hint?: string;
    retryable?: boolean;
  };
}

export interface AppInfo {
  version: string;
  home: string;
  home_source: string;
  webview_data_dir: string;
  webview2_version: string;
  startup_ms: number;
  pid: number;
  initial_view: string;
  theme: string;
  memory_mb: number;
}

export interface DaemonStatusInfo {
  running: boolean;
  pid: number;
  version: string;
  home: string;
  pipe_name: string;
  uptime_seconds: number;
  memory_mb: number;
  apps_count: number;
  theme: string;
  update_channel?: 'stable' | 'beta' | string;
}

export interface AppTag {
  name: string;
  color: string;
}

export interface AppSummary {
  slug: string;
  name: string;
  starter_kit: string;
  source_mode: 'sample' | 'press_local' | 'wp_live' | string;
  wp_url: string;
  bundle_id: string;
  primary_hex: string;
  pinned: boolean;
  locked: boolean;
  group?: string;
  tags?: AppTag[];
  screens: number;
  updated_at: string;
  created_at: string;
}

export interface TapAction {
  type: 'none' | 'open_screen' | 'open_product' | 'open_post' | 'add_to_cart' | 'open_url' | 'submit_form' | string;
  target: string;
}

export interface BlockSpacing {
  preset?: 'tight' | 'normal' | 'roomy';
  full_bleed?: boolean;
  mt?: number;
  mb?: number;
  py?: number;
  px?: number;
}

export interface BlockVisualStyle {
  bg_color?: string;
  text_color?: string;
  font_preset?: '' | 'clean' | 'editorial' | 'geometric';
  text_size?: '' | 'sm' | 'md' | 'lg';
  text_align?: '' | 'left' | 'center';
  radius?: '' | 'sharp' | 'soft' | 'pill';
}

export interface Block {
  id: string;
  type: string;
  title: string;
  data_binding: string;
  style_preset: string;
  accent: string;
  visible: boolean;
  locked: boolean;
  action: TapAction;
  props?: Record<string, unknown>;
}

export interface Screen {
  id: string;
  title: string;
  icon: string;
  kind: 'tab' | 'detail' | string;
  locked: boolean;
  blocks: Block[];
}

export interface BottomTab {
  screen_id: string;
  label: string;
  icon: string;
  action_type?: '' | 'screen' | 'open_drawer' | 'open_url' | string;
  action_target?: string;
}

export interface DrawerNavItem {
  id: string;
  label: string;
  icon: string;
  target: string;
  section?: 'main' | 'legal' | string;
}

export interface SplashScreenConfig {
  bg_style?: 'solid' | 'gradient' | string;
  bg_hex?: string;
  gradient_end_hex?: string;
  logo_mode?: 'auto' | 'monogram' | 'icon' | string;
  tagline?: string;
  variant?: 'dark' | 'light' | string;
  loader?: 'none' | 'spinner' | 'dots' | string;
}

export interface WelcomeSlide {
  id: string;
  icon?: string;
  title: string;
  subtitle: string;
  photo?: string;
  image_url?: string;
}

export interface WelcomeSlidesConfig {
  enabled: boolean;
  skip_label?: string;
  cta_label?: string;
  slides?: WelcomeSlide[];
}

export interface AuthScreenConfig {
  header_style?: 'minimal' | 'branded' | 'centered' | string;
  show_logo?: boolean;
  headline?: string;
  subtitle?: string;
  register_headline?: string;
  register_subtitle?: string;
  reset_headline?: string;
  reset_subtitle?: string;
  reset_button?: string;
  allow_guest_browse?: boolean;
}

export interface EmptyStateCopy {
  headline?: string;
  message?: string;
  cta_label?: string;
}

export interface EmptyStatesConfig {
  illustration_style?: 'icon_badge' | 'minimal' | 'outlined' | string;
  cart?: EmptyStateCopy;
  search?: EmptyStateCopy;
  orders?: EmptyStateCopy;
  wishlist?: EmptyStateCopy;
}

export interface OfflineNotFoundConfig {
  offline_headline?: string;
  offline_message?: string;
  offline_retry_label?: string;
  not_found_headline?: string;
  not_found_message?: string;
  not_found_cta_label?: string;
}

export type LegalPolicyKey = 'privacy' | 'terms' | 'refunds' | 'shipping' | 'accessibility' | 'imprint';

export interface LegalPolicyItem {
  enabled?: boolean;
  mode?: 'wp_sync' | 'native_draft' | string;
  title?: string;
  wp_slug?: string;
  wp_page_id?: number;
  public_url?: string;
  body?: string;
}

export interface LegalPoliciesConfig {
  company_name?: string;
  contact_email?: string;
  grievance_officer_name?: string;
  grievance_officer_email?: string;
  privacy?: LegalPolicyItem;
  terms?: LegalPolicyItem;
  refunds?: LegalPolicyItem;
  shipping?: LegalPolicyItem;
  accessibility?: LegalPolicyItem;
  imprint?: LegalPolicyItem;
}

export interface WPLegalPageMatch {
  policy_key: LegalPolicyKey | string;
  page_id: number;
  slug: string;
  title: string;
  url: string;
}

export interface WPLegalDiscoveryResult {
  site_url: string;
  total_pages: number;
  matches: Record<string, WPLegalPageMatch>;
}

export interface SystemScreensConfig {
  splash?: SplashScreenConfig;
  welcome?: WelcomeSlidesConfig;
  auth?: AuthScreenConfig;
  empty_states?: EmptyStatesConfig;
  offline_not_found?: OfflineNotFoundConfig;
  legal?: LegalPoliciesConfig;
}

export type SystemScreenId = 'splash' | 'welcome' | 'auth' | 'empty' | 'offline' | 'legal';

export interface ThemeConfig {
  primary_hex: string;
  dark_hex: string;
  mode: 'light' | 'dark' | 'system' | string;
  font_preset: string;
  radius: 'sharp' | 'soft' | 'pill' | string;
  navigation_mode?: 'tabs' | 'tabs_drawer' | 'drawer_only' | string;
  tab_bar_style?: 'standard' | 'floating_pill' | 'active_pill' | 'top_line' | 'dot' | 'center_action' | string;
  tab_bar_surface?: 'auto' | 'dark' | 'brand' | string;
  tab_bar_labels?: 'always' | 'active_only' | 'icons_only' | string;
  color_style?: 'solid' | 'gradient' | string;
  gradient_end_hex?: string;
  gradient_angle?: number;
  surface_mood?: 'clean' | 'warm_paper' | 'midnight' | 'tinted' | string;
  density?: 'compact' | 'balanced' | 'airy' | string;
  drawer_enabled?: boolean;
  drawer_header_style?: 'brand' | 'profile' | string;
  drawer_logo_display?: 'logo_text' | 'logo_only' | 'text_only' | string;
  drawer_logo_url?: string;
  drawer_side?: 'left' | 'right' | string;
  drawer_style?: 'slide_over' | 'floating_card' | 'scale_reveal' | string;
  drawer_show_categories?: boolean;
  drawer_show_theme_toggle?: boolean;
  drawer_items?: DrawerNavItem[];
}

export interface DataSourceConfig {
  mode: 'sample' | 'press_local' | 'wp_live' | string;
  wp_url: string;
  press_slug?: string;
  site_name?: string;
  woo_store_api_ready: boolean;
  bridge_plugin_ready: boolean;
  bridge_version?: string;
  discovered_plugins?: string[];
}

export interface PublishConfig {
  bundle_id: string;
  version: string;
  build_number: number;
  splash_bg: string;
  icon_accent_hex: string;
  icon_initials: string;
  custom_icon_path?: string;
  hybrid_checkout: boolean;
  offline_caching: boolean;
  enable_tts?: boolean;
  enable_barcode?: boolean;
  enable_biometric?: boolean;
  enable_ugc_report?: boolean;
  enable_haptics?: boolean;
  enable_sharing?: boolean;
  enable_push?: boolean;
  enable_audio?: boolean;
  enable_flash_list?: boolean;
  enable_gdpr_consent?: boolean;
  enable_ccpa_opt_out?: boolean;
  enable_dpdp_notice?: boolean;
  enable_cross_app_tracking?: boolean;
  audience_age_rating?: 'general_13' | 'restricted_18' | 'family_kids' | string;
  ios_team_id?: string;
  ios_app_store_url?: string;
  android_sha256_debug?: string;
  android_sha256_release?: string;
  android_keystore_path?: string;
  android_key_alias?: string;
  eas_project_id?: string;
  google_services_json_path?: string;
  free_shipping_threshold?: number;
  support_whatsapp?: string;
  support_phone?: string;
  support_email?: string;
  support_chat_url?: string;
  last_exported_dir?: string;
  last_exported_at?: string;
}

export interface AppProject {
  schema: number;
  slug: string;
  name: string;
  starter_kit: string;
  pinned: boolean;
  locked: boolean;
  group?: string;
  tags?: AppTag[];
  theme: ThemeConfig;
  source: DataSourceConfig;
  publish: PublishConfig;
  bottom_tabs: BottomTab[];
  screens: Screen[];
  system_screens?: SystemScreensConfig;
  created_at: string;
  updated_at: string;
}

export interface StarterKitMeta {
  id: string;
  name: string;
  category: string;
  group?: string;
  featured?: boolean;
  tagline: string;
  accent_hex: string;
  dark_hex: string;
  screens: number;
  highlights: string[];
  recommended_for: string;
}

export interface CustomTemplateMeta {
  slug: string;
  name: string;
  description: string;
  category: string;
  source_kit?: string;
  accent_hex: string;
  dark_hex: string;
  color_style?: 'solid' | 'gradient' | string;
  gradient_end_hex?: string;
  surface_mood?: string;
  theme_mode: 'light' | 'dark' | 'system' | string;
  screens: number;
  blocks: number;
  created_at: string;
  updated_at: string;
}

export interface TemplateExportResult {
  slug?: string;
  name?: string;
  output_path?: string;
  size_bytes?: number;
  cancelled?: boolean;
}

export interface SectionPresetMeta {
  id: string;
  name: string;
  category: string;
  description: string;
  blocks: Block[];
}

export interface BlockCatalogItem {
  type: string;
  label: string;
  category: string;
  description: string;
  default_bind: string;
}

export interface LocalPressSite {
  slug: string;
  name: string;
  url: string;
  domain: string;
  port: number;
  https_enabled: boolean;
  has_woocommerce: boolean;
  has_bridge_plugin?: boolean;
  running?: boolean;
  wp_version?: string;
  php_version?: string;
  group?: string;
}

export interface LocalPressDiscoveryResult {
  installed: boolean;
  press_home?: string;
  sites: LocalPressSite[];
}

export interface DoctorCheck {
  id: string;
  label: string;
  status: 'ok' | 'warn' | 'error' | 'info';
  summary: string;
  fix_hint?: string;
}

export interface DiscoveredPlugin {
  namespace: string;
  name: string;
  category: string;
  native_fit: string;
}

export interface DiagnosisResult {
  url: string;
  normalized_url: string;
  site_name: string;
  site_description?: string;
  healthy: boolean;
  wordpress_rest_ready: boolean;
  woo_store_api_ready: boolean;
  store_api_nonce_detected?: boolean;
  store_api_cart_token_detected?: boolean;
  bridge_plugin_ready: boolean;
  bridge_files_present?: boolean;
  bridge_version?: string;
  cors_allowed: boolean;
  latency_ms: number;
  products_count?: number;
  categories_count?: number;
  posts_count?: number;
  media_count?: number;
  checks: DoctorCheck[];
  namespaces: string[];
  discovered_plugins: DiscoveredPlugin[];
  recommended_starter: string;
  security_note: string;
}

export interface ProductSpecItem {
  label: string;
  value: string;
}

export interface ProductReviewItem {
  reviewer: string;
  rating: number;
  date: string;
  verified: boolean;
  text: string;
}

export interface ProductAttributeItem {
  name: string;
  slug?: string;
  options: string[];
}

export interface ProductItem {
  id: string;
  name: string;
  price: string;
  regular_price?: string;
  category: string;
  image?: string;
  gallery?: string[];
  badge?: string;
  rating: number;
  rating_count?: number;
  in_stock: boolean;
  stock_status?: string;
  stock_quantity?: number;
  sku?: string;
  short_desc: string;
  short_description?: string;
  description?: string;
  specs?: ProductSpecItem[];
  reviews?: ProductReviewItem[];
  attributes?: ProductAttributeItem[];
  tags?: string[];
}

export interface CategoryItem {
  id: string;
  name: string;
  count: number;
  icon: string;
  parent?: string;
  image?: string;
}

export interface PostItem {
  id: string;
  title: string;
  excerpt: string;
  category: string;
  date: string;
  author: string;
  read_time: string;
  image?: string;
}

export interface PreviewData {
  site_name: string;
  site_url: string;
  live: boolean;
  source_label: string;
  currency_symbol: string;
  products: ProductItem[];
  categories: CategoryItem[];
  posts: PostItem[];
  media_count?: number;
  notice?: string;
}

export interface SnapshotMeta {
  id: string;
  app_slug: string;
  label: string;
  auto: boolean;
  created_at: string;
  size_bytes: number;
  screen_count?: number;
  block_count?: number;
}

export interface ModuleEntry {
  name: string;
  version: string;
  reason: string;
}

export interface ModularManifest {
  expo_sdk: string;
  dependencies: ModuleEntry[];
  omitted_modules: ModuleEntry[];
  total_dependencies: number;
}

export interface ComplianceCheckItem {
  id: string;
  category: 'apple' | 'play' | 'security' | 'legal' | string;
  label: string;
  status: 'pass' | 'warn' | 'fail';
  detail: string;
  technical_detail?: string;
  fix_hint?: string;
  screen_id?: string;
  block_id?: string;
}

export interface ComplianceReport {
  slug: string;
  app_name: string;
  overall_status: 'pass' | 'warn' | 'fail';
  pass_count: number;
  warn_count: number;
  fail_count: number;
  export_dir_checked?: string;
  checks: ComplianceCheckItem[];
  features: {
    enable_tts: boolean;
    enable_barcode: boolean;
    enable_biometric: boolean;
    enable_ugc_report: boolean;
    enable_haptics?: boolean;
    enable_sharing?: boolean;
    enable_push?: boolean;
    enable_audio?: boolean;
    enable_flash_list?: boolean;
    enable_gdpr_consent?: boolean;
    enable_ccpa_opt_out?: boolean;
    enable_dpdp_notice?: boolean;
    enable_cross_app_tracking?: boolean;
    effective_att_enabled?: boolean;
    audience_age_rating?: string;
    is_digital_goods?: boolean;
    has_commerce: boolean;
    has_editorial: boolean;
    has_deep_links: boolean;
  };
  manifest: ModularManifest;
}

export interface UpdateCheckResult {
  current_version: string;
  latest_version: string;
  tag_name: string;
  channel: 'stable' | 'beta' | string;
  update_available: boolean;
  prerelease: boolean;
  release_name?: string;
  release_notes?: string;
  highlights?: string[];
  release_url: string;
  release_base_url?: string;
  asset_name?: string;
  download_url?: string;
  checksums_url?: string;
  signature_url?: string;
  minisign_signed: boolean;
  published_at?: string;
  checked_at: string;
  from_cache: boolean;
  offline: boolean;
  status_message?: string;
}

export interface StagedUpdateResult {
  release_base_url: string;
  asset_name: string;
  staged_path: string;
  sha256: string;
  size_bytes: number;
  verified_key_index: number;
  verified_key_label: string;
  trusted_comment: string;
  staged_at: string;
}

export interface BridgeGenerateResult {
  path: string;
  version: string;
  size_bytes: number;
  sha256: string;
  files: string[];
  security_guarantees: string[];
}

export interface BridgeInstallLocalResult {
  press_slug: string;
  site_url: string;
  plugin_dir: string;
  version: string;
  files_written: string[];
  activate_hint: string;
}

export interface ExportResult {
  slug: string;
  output_dir: string;
  files_written: string[];
  preserved_files?: string[];
  logs: string[];
  includes_ci: boolean;
  includes_eas: boolean;
  security_check: string;
  manifest?: ModularManifest;
  exported_at: string;
}

export interface SecretStatusResult {
  encrypted_with_dpapi: boolean;
  providers: Array<{
    provider: string;
    configured: boolean;
    masked: string;
    updated_at?: string;
  }>;
}

export interface PreviewQRState {
  running: boolean;
  slug?: string;
  phase: 'idle' | 'exporting' | 'installing' | 'starting_metro' | 'running' | 'error' | string;
  mode: string;
  lan_ip: string;
  port: number;
  expo_url: string;
  node_available: boolean;
  node_version?: string;
  node_download_url?: string;
  preview_dir?: string;
  log_file?: string;
  logs: string[];
  last_error?: string;
  note: string;
  pid?: number;
  started_at?: string;
  hot_synced_at?: string;
}

export interface AIPlanStep {
  action: string;
  target: string;
  rationale: string;
}

export interface AIPlan {
  summary: string;
  steps: AIPlanStep[];
  ops?: Array<Record<string, unknown>>;
}

export interface AIAppliedChange {
  op: string;
  target: string;
  detail: string;
}

export interface AIChatResponse {
  request_id?: string;
  provider: string;
  model: string;
  mode: 'plan' | 'build' | string;
  summary: string;
  plan?: AIPlan;
  changes?: AIAppliedChange[];
  snapshot_id?: string;
  project?: AppProject;
  used_fallback?: boolean;
  needs_configuration?: boolean;
  setup_hint?: string;
  cancelled?: boolean;
}

export interface AIFixErrorResponse {
  diagnosis: string;
  plain_cause: string;
  suggested_fix: string;
  safe_action: 'restart_clean' | 'install_node' | 'check_wp_url' | 'manual' | string;
  retry_count: number;
  max_retries: number;
  can_retry: boolean;
  provider: string;
  used_fallback?: boolean;
  cap_reached?: boolean;
}

export interface AITestConnectionResponse {
  provider: string;
  ok: boolean;
  model?: string;
  models?: string[];
  latency_ms: number;
  message: string;
  configured: boolean;
}

export interface OllamaModelsResponse {
  url: string;
  reachable: boolean;
  models: string[];
  message?: string;
}

export interface DiscoverAIModelsResponse {
  provider: string;
  url?: string;
  default_model: string;
  reachable: boolean;
  configured: boolean;
  models: string[];
  curated_models?: string[];
  message?: string;
}

export interface MCPEditorStatus {
  id: string;
  name: string;
  format: 'json' | 'toml' | string;
  config_path: string;
  detected: boolean;
  connected: boolean;
  backup_path?: string;
  command_path?: string;
}

export interface MCPEditorConnectResult {
  editor_id: string;
  name: string;
  config_path: string;
  backup_path?: string;
  connected: boolean;
  command_path: string;
  message: string;
}

export interface PressDualSiteEntry {
  press_slug: string;
  name: string;
  url: string;
  domain: string;
  https_enabled: boolean;
  has_woocommerce: boolean;
  has_bridge_plugin: boolean;
  paired_apps?: string[];
}

export interface PressDualStatusResult {
  dual_loop_ready: boolean;
  press_installed: boolean;
  press_home?: string;
  slpress_cli_detected: boolean;
  sites_count: number;
  bridge_installed_count: number;
  sites: PressDualSiteEntry[];
  press2app_apps_count: number;
  workflow_hint: string;
}

export interface CustomIconInfo {
  configured: boolean;
  cancelled?: boolean;
  path?: string;
  width?: number;
  height?: number;
  warning?: string;
  data_url?: string;
}

export interface ProjectMediaItem {
  filename: string;
  asset_ref: string;
  size_bytes: number;
  data_url: string;
  cancelled?: boolean;
}

export interface WPMediaItem {
  id: number;
  title: string;
  url: string;
  thumb_url: string;
  mime_type: string;
  width?: number;
  height?: number;
}

export interface ScreenshotResult {
  slug: string;
  screen_id: string;
  theme: string;
  format?: string;
  path: string;
  width: number;
  height: number;
  size_bytes: number;
}

export interface StoreScreenshotPackResult {
  slug: string;
  output_dir: string;
  used_sample_data?: boolean;
  files: ScreenshotResult[];
}

export interface AndroidToolchainItem {
  id: 'jdk' | 'android_sdk' | 'node' | string;
  label: string;
  status: 'ok' | 'missing' | 'outdated' | 'incomplete' | string;
  ready: boolean;
  version?: string;
  path?: string;
  detail: string;
  install_hint?: string;
}

export interface AndroidSDKComponents {
  root?: string;
  portable: boolean;
  has_platform_tools: boolean;
  has_cmdline_tools: boolean;
  has_build_tools: boolean;
  build_tools_version?: string;
  has_platform_36: boolean;
  missing: string[];
}

export interface AndroidToolchainStatus {
  ready: boolean;
  summary: string;
  java_ready: boolean;
  java_version?: string;
  java_major?: number;
  java_home?: string;
  android_sdk_ready: boolean;
  android_sdk_root?: string;
  android_sdk: AndroidSDKComponents;
  node_ready: boolean;
  node_version?: string;
  node_path?: string;
  portable_sdk_dir: string;
  safe_caps: string;
  gradle_opts: string;
  items: AndroidToolchainItem[];
  hints: string[];
  checked_at: string;
}

export interface AndroidBuildState {
  running: boolean;
  slug?: string;
  format?: 'apk' | 'aab' | string;
  debug: boolean;
  gradle_task?: string;
  phase: 'idle' | 'exporting' | 'prebuilding' | 'building_gradle' | 'succeeded' | 'failed' | 'canceled' | string;
  workspace_dir?: string;
  output_dir?: string;
  artifact_path?: string;
  artifact_name?: string;
  artifact_size_bytes?: number;
  log_file?: string;
  logs: string[];
  last_error?: string;
  note: string;
  pid?: number;
  priority_class: string;
  gradle_opts: string;
  started_at?: string;
  finished_at?: string;
}

export interface CloudAccountStatus {
  connected: boolean;
  username?: string;
  auth_method: 'browser' | 'token' | 'none' | string;
  node_ready: boolean;
  eas_available: boolean;
  has_saved_token: boolean;
  login_in_progress: boolean;
  login_url?: string;
  login_message?: string;
  login_error?: string;
  message: string;
}

export interface CloudLoginStartResult {
  started: boolean;
  message: string;
}

export interface CloudBuildState {
  active: boolean;
  slug?: string;
  platform?: 'android' | 'ios' | string;
  profile?: 'preview' | 'production' | string;
  build_id?: string;
  phase:
    | 'idle'
    | 'exporting'
    | 'linking'
    | 'uploading'
    | 'in_queue'
    | 'in_progress'
    | 'finished'
    | 'errored'
    | 'canceled'
    | 'needs_signing_setup'
    | string;
  build_url?: string;
  artifact_url?: string;
  eas_project_id?: string;
  export_dir?: string;
  needs_signing_setup: boolean;
  error_message?: string;
  note: string;
  logs: string[];
  started_at?: string;
  updated_at?: string;
}

export interface CloudSigningSetupResult {
  opened: boolean;
  export_dir: string;
  message: string;
}
