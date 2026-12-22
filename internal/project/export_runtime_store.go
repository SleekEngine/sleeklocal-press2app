package project

// buildStoreContextTSX emits src/core/state/StoreContext.tsx:
// Reactive Cart (preserving Cart-Token across login), Auth, Profile, Wishlist, Recently Viewed (20), Recent Searches (10).
func buildStoreContextTSX() string {
	return `// SleekLocal Press2App — Reactive Store, Cart, Auth, Wishlist & History Context
import React, { createContext, useCallback, useContext, useEffect, useState } from "react";
import AsyncStorage from "@react-native-async-storage/async-storage";
import {
  AccountProfile,
  AuthUser,
  CheckoutHandoffItem,
  CustomerAddress,
  StoreCart,
  addToStoreCart,
  applyCartCoupon,
  clearStoreCartSession,
  fetchAccountProfile,
  fetchCart,
  hasStoredSession,
  isOfflineSource,
  loginAccount,
  logoutAccount,
  mergeGuestCart,
  onSessionExpired,
  registerAccount,
  registerPushToken,
  removeCartCoupon,
  removeCartItem,
  selectShippingRate,
  updateAccountProfile,
  updateCartItem,
} from "../api/storeApi";
import { clearOfflineArticles, hydrateOfflineArticles } from "../storage/offlineReader";
import { triggerImpact, triggerSuccess } from "../utils/haptics";

const WISHLIST_KEY = "sleek_wishlist_ids_v1";
const RECENT_PRODUCTS_KEY = "sleek_recent_products_v1";
const RECENT_SEARCHES_KEY = "sleek_recent_searches_v1";
const THEME_OVERRIDE_KEY = "sleek_theme_override_v1";
const PUSH_TOKEN_KEY = "sleek_push_token_v1";
const PUSH_DEVICE_ID_KEY = "sleek_push_device_id_v1";

const EMPTY_CART: StoreCart = {
  items: [],
  coupons: [],
  items_count: 0,
  errors: [],
  totals: {
    total_items: "0",
    total_discount: "0",
    total_shipping: "0",
    total_tax: "0",
    total_price: "0",
    currency_symbol: "$",
    currency_minor_unit: 2,
  },
};

export interface StoreContextValue {
  cart: StoreCart;
  cartLoading: boolean;
  cartBusy: boolean;
  cartError: string;
  itemCount: number;
  refreshCart: () => Promise<void>;
  clearCart: () => Promise<void>;
  addToCart: (productId: number, quantity?: number, variation?: Array<{ attribute: string; value: string }>) => Promise<StoreCart>;
  updateQty: (itemKey: string, quantity: number) => Promise<void>;
  removeItem: (itemKey: string) => Promise<void>;
  applyCoupon: (code: string) => Promise<void>;
  removeCoupon: (code: string) => Promise<void>;
  chooseShippingRate: (packageId: number | string, rateId: string) => Promise<void>;

  user: AuthUser | null;
  profile: AccountProfile | null;
  isLoggedIn: boolean;
  authLoading: boolean;
  login: (username: string, password: string) => Promise<void>;
  register: (email: string, password: string, name: string) => Promise<void>;
  logout: () => Promise<void>;
  refreshProfile: () => Promise<void>;
  clearLocalUserData: () => Promise<void>;
  saveProfile: (payload: {
    first_name?: string;
    last_name?: string;
    display_name?: string;
    billing?: Partial<CustomerAddress>;
    shipping?: Partial<CustomerAddress>;
  }) => Promise<AccountProfile>;

  wishlist: number[];
  isWishlisted: (id: number) => boolean;
  toggleWishlist: (id: number) => void;
  recentProducts: number[];
  recordRecentProduct: (id: number) => void;
  recentSearches: string[];
  addRecentSearch: (term: string) => void;
  clearRecentSearches: () => void;

  lang: string;
  setLang: (code: string) => void;
  themeOverride: "light" | "dark" | null;
  setThemeOverride: (mode: "light" | "dark" | null) => void;
}

const StoreContext = createContext<StoreContextValue | null>(null);

export function StoreProvider({ children }: { children: React.ReactNode }) {
  const [cart, setCart] = useState<StoreCart>(EMPTY_CART);
  const [cartLoading, setCartLoading] = useState(false);
  const [cartBusy, setCartBusy] = useState(false);
  const [cartError, setCartError] = useState("");

  const [user, setUser] = useState<AuthUser | null>(null);
  const [profile, setProfile] = useState<AccountProfile | null>(null);
  const [authLoading, setAuthLoading] = useState(false);

  const [wishlist, setWishlist] = useState<number[]>([]);
  const [recentProducts, setRecentProducts] = useState<number[]>([]);
  const [recentSearches, setRecentSearches] = useState<string[]>([]);
  const [lang, setLang] = useState("");
  const [themeOverride, setThemeOverrideState] = useState<"light" | "dark" | null>(null);

  const setThemeOverride = useCallback((mode: "light" | "dark" | null) => {
    setThemeOverrideState(mode);
    if (mode) {
      void AsyncStorage.setItem(THEME_OVERRIDE_KEY, mode);
    } else {
      void AsyncStorage.removeItem(THEME_OVERRIDE_KEY);
    }
  }, []);

  const refreshCart = useCallback(async () => {
    if (isOfflineSource()) return;
    setCartLoading(true);
    setCartError("");
    try {
      const next = await fetchCart();
      setCart(next);
    } catch (err) {
      setCartError(err instanceof Error ? err.message: "Could not load cart");
    } finally {
      setCartLoading(false);
    }
  }, []);

  const clearLocalUserData = useCallback(async () => {
    setUser(null);
    setProfile(null);
    setCart(EMPTY_CART);
    setCartError("");
    setWishlist([]);
    setRecentProducts([]);
    setRecentSearches([]);
    await Promise.all([
      clearStoreCartSession().catch(() => {}),
      clearOfflineArticles().catch(() => {}),
      AsyncStorage.removeItem(WISHLIST_KEY).catch(() => {}),
      AsyncStorage.removeItem(RECENT_PRODUCTS_KEY).catch(() => {}),
      AsyncStorage.removeItem(RECENT_SEARCHES_KEY).catch(() => {}),
    ]);
  }, []);

  useEffect(() => {
    return onSessionExpired(() => {
      setUser(null);
      setProfile(null);
    });
  }, []);

  const clearCart = useCallback(async () => {
    setCart(EMPTY_CART);
    setCartError("");
    await clearStoreCartSession();
  }, []);

  const refreshProfile = useCallback(async () => {
    if (isOfflineSource()) return;
    const hasSess = await hasStoredSession();
    if (!hasSess) {
      setUser(null);
      setProfile(null);
      return;
    }
    setAuthLoading(true);
    try {
      const prof = await fetchAccountProfile();
      setProfile(prof);
      setUser({ id: prof.id, display_name: prof.display_name || prof.username, roles: prof.roles || [] });
    } catch {
      setUser(null);
      setProfile(null);
    } finally {
      setAuthLoading(false);
    }
  }, []);

  useEffect(() => {
    let active = true;
    const hydrate = async () => {
      try {
        const [wRaw, rpRaw, rsRaw, thRaw] = await Promise.all([
          AsyncStorage.getItem(WISHLIST_KEY),
          AsyncStorage.getItem(RECENT_PRODUCTS_KEY),
          AsyncStorage.getItem(RECENT_SEARCHES_KEY),
          AsyncStorage.getItem(THEME_OVERRIDE_KEY),
          hydrateOfflineArticles(),
        ]);
        if (!active) return;
        if (thRaw === "light" || thRaw === "dark") {
          setThemeOverrideState(thRaw);
        }
        if (wRaw) {
          const parsed = JSON.parse(wRaw);
          if (Array.isArray(parsed)) setWishlist(parsed.filter((n): n is number => typeof n === "number"));
        }
        if (rpRaw) {
          const parsed = JSON.parse(rpRaw);
          if (Array.isArray(parsed)) setRecentProducts(parsed.filter((n): n is number => typeof n === "number").slice(0, 20));
        }
        if (rsRaw) {
          const parsed = JSON.parse(rsRaw);
          if (Array.isArray(parsed)) setRecentSearches(parsed.filter((s): s is string => typeof s === "string").slice(0, 10));
        }
      } catch {
        // Ignore storage hydration errors
      }
      if (active) {
        void refreshCart();
        void refreshProfile();
      }
    };
    void hydrate();
    return () => {
      active = false;
    };
  }, [refreshCart, refreshProfile]);

  const addToCart = useCallback(
    async (productId: number, quantity = 1, variation?: Array<{ attribute: string; value: string }>) => {
      setCartBusy(true);
      setCartError("");
      try {
        const next = await addToStoreCart(productId, quantity, variation);
        setCart(next);
        triggerSuccess();
        return next;
      } catch (err) {
        const msg = err instanceof Error ? err.message: "Could not add item to cart";
        setCartError(msg);
        throw err;
      } finally {
        setCartBusy(false);
      }
    },
    []
);

  const updateQty = useCallback(async (itemKey: string, quantity: number) => {
    setCartBusy(true);
    setCartError("");
    try {
      const next = quantity <= 0 ? await removeCartItem(itemKey): await updateCartItem(itemKey, quantity);
      setCart(next);
    } catch (err) {
      setCartError(err instanceof Error ? err.message: "Could not update item quantity");
    } finally {
      setCartBusy(false);
    }
  }, []);

  const removeItem = useCallback(async (itemKey: string) => {
    setCartBusy(true);
    setCartError("");
    try {
      const next = await removeCartItem(itemKey);
      setCart(next);
    } catch (err) {
      setCartError(err instanceof Error ? err.message: "Could not remove item");
    } finally {
      setCartBusy(false);
    }
  }, []);

  const applyCoupon = useCallback(async (code: string) => {
    setCartBusy(true);
    setCartError("");
    try {
      const next = await applyCartCoupon(code);
      setCart(next);
    } catch (err) {
      const msg = err instanceof Error ? err.message: "Invalid coupon code";
      setCartError(msg);
      throw err;
    } finally {
      setCartBusy(false);
    }
  }, []);

  const removeCoupon = useCallback(async (code: string) => {
    setCartBusy(true);
    setCartError("");
    try {
      const next = await removeCartCoupon(code);
      setCart(next);
    } catch (err) {
      setCartError(err instanceof Error ? err.message: "Could not remove coupon");
    } finally {
      setCartBusy(false);
    }
  }, []);

  const chooseShippingRate = useCallback(async (packageId: number | string, rateId: string) => {
    setCartBusy(true);
    setCartError("");
    try {
      const next = await selectShippingRate(packageId, rateId);
      setCart(next);
    } catch (err) {
      setCartError(err instanceof Error ? err.message: "Could not select shipping method");
    } finally {
      setCartBusy(false);
    }
  }, []);

  const resyncStoredPushToken = useCallback(async () => {
    try {
      const [token, deviceId] = await Promise.all([
        AsyncStorage.getItem(PUSH_TOKEN_KEY),
        AsyncStorage.getItem(PUSH_DEVICE_ID_KEY),
      ]);
      if (token && token.trim()) {
        await registerPushToken(token.trim(), "expo", deviceId || "").catch(() => {});
      }
    } catch {
      // Ignore push token re-sync errors
    }
  }, []);

  const login = useCallback(
    async (username: string, password: string) => {
      setAuthLoading(true);
      try {
        const guestItems: CheckoutHandoffItem[] = (cart.items || []).map((it) => ({
          product_id: it.id,
          quantity: it.quantity,
          variation: it.variation,
        }));
        const guestCoupons = (cart.coupons || []).map((c) => c.code).filter(Boolean);
        // Send guest items to /sleek/v1/auth/login once; only call mergeGuestCart if server explicitly reports cart_merged === false.
        const res = await loginAccount(username, password, guestItems, guestCoupons);
        setUser(res.user);
        if (guestItems.length > 0 && res.cart_merged === false) {
          await mergeGuestCart(guestItems, guestCoupons).catch(() => {});
        }
        await refreshProfile();
        // Refresh cart while preserving Cart-Token across login
        await refreshCart();
        void resyncStoredPushToken();
      } finally {
        setAuthLoading(false);
      }
    },
    [cart.coupons, cart.items, refreshCart, refreshProfile, resyncStoredPushToken]
);

  const register = useCallback(
    async (email: string, password: string, name: string) => {
      setAuthLoading(true);
      try {
        const res = await registerAccount(email, password, name);
        setUser(res.user);
        await refreshProfile();
        await refreshCart();
        void resyncStoredPushToken();
      } finally {
        setAuthLoading(false);
      }
    },
    [refreshCart, refreshProfile, resyncStoredPushToken]
);

  const logout = useCallback(async () => {
    setAuthLoading(true);
    try {
      await logoutAccount();
      setUser(null);
      setProfile(null);
    } finally {
      setAuthLoading(false);
    }
  }, []);

  const saveProfile = useCallback(
    async (payload: {
      first_name?: string;
      last_name?: string;
      display_name?: string;
      billing?: Partial<CustomerAddress>;
      shipping?: Partial<CustomerAddress>;
    }) => {
      const updated = await updateAccountProfile(payload);
      setProfile(updated);
      setUser({ id: updated.id, display_name: updated.display_name || updated.username, roles: updated.roles || [] });
      return updated;
    },
    []
);

  const isWishlisted = useCallback((id: number) => wishlist.includes(id), [wishlist]);

  const toggleWishlist = useCallback((id: number) => {
    triggerImpact();
    setWishlist((prev) => {
      const next = prev.includes(id) ? prev.filter((x) => x !== id): [id,...prev];
      void AsyncStorage.setItem(WISHLIST_KEY, JSON.stringify(next));
      return next;
    });
  }, []);

  const recordRecentProduct = useCallback((id: number) => {
    if (!id || id <= 0) return;
    setRecentProducts((prev) => {
      const next = [id,...prev.filter((x) => x !== id)].slice(0, 20);
      void AsyncStorage.setItem(RECENT_PRODUCTS_KEY, JSON.stringify(next));
      return next;
    });
  }, []);

  const addRecentSearch = useCallback((term: string) => {
    const clean = term.trim();
    if (!clean) return;
    setRecentSearches((prev) => {
      const next = [clean,...prev.filter((x) => x.toLowerCase() !== clean.toLowerCase())].slice(0, 10);
      void AsyncStorage.setItem(RECENT_SEARCHES_KEY, JSON.stringify(next));
      return next;
    });
  }, []);

  const clearRecentSearches = useCallback(() => {
    setRecentSearches([]);
    void AsyncStorage.removeItem(RECENT_SEARCHES_KEY);
  }, []);

  return (
    <StoreContext.Provider
      value={{
        cart,
        cartLoading,
        cartBusy,
        cartError,
        itemCount: cart.items_count || 0,
        refreshCart,
        clearCart,
        addToCart,
        updateQty,
        removeItem,
        applyCoupon,
        removeCoupon,
        chooseShippingRate,
        user,
        profile,
        isLoggedIn: Boolean(user),
        authLoading,
        login,
        register,
        logout,
        refreshProfile,
        clearLocalUserData,
        saveProfile,
        wishlist,
        isWishlisted,
        toggleWishlist,
        recentProducts,
        recordRecentProduct,
        recentSearches,
        addRecentSearch,
        clearRecentSearches,
        lang,
        setLang,
        themeOverride,
        setThemeOverride,
      }}
    >
      {children}
    </StoreContext.Provider>
);
}

export function useStore(): StoreContextValue {
  const ctx = useContext(StoreContext);
  if (!ctx) {
    throw new Error("useStore must be used inside StoreProvider");
  }
  return ctx;
}

export function useOptionalThemeOverride(): "light" | "dark" | null {
  const ctx = useContext(StoreContext);
  return ctx ? ctx.themeOverride : null;
}
`
}
