import { createRouter, createWebHistory } from 'vue-router'
import { useUserAuthStore } from '../stores/userAuth'
import { useAppStore } from '../stores/app'
import { useTelegramMiniAppStore } from '../stores/telegramMiniApp'
import { captureAffiliateFromRoute } from '../utils/affiliate'
import { templateRoute } from '../templates/registry'
import { GOOGLE_REDIRECT_FRONTEND_CALLBACK_PATH } from '../utils/googleRedirect'
import { waitForListScrollSignal } from '../utils/listScrollSignal'

type RouteComponentLoader = () => Promise<unknown>

const homeViewLoader: RouteComponentLoader = () => import('../views/Home.vue')
const productsViewLoader: RouteComponentLoader = () => import('../views/Products.vue')
const productDetailViewLoader: RouteComponentLoader = () => import('../views/ProductDetail.vue')
const cartViewLoader: RouteComponentLoader = () => import('../views/Cart.vue')
const checkoutViewLoader: RouteComponentLoader = () => import('../views/Checkout.vue')
const paymentViewLoader: RouteComponentLoader = () => import('../views/Payment.vue')
const blogViewLoader: RouteComponentLoader = () => import('../views/Blog.vue')
const noticeViewLoader: RouteComponentLoader = () => import('../views/Notice.vue')
const loginViewLoader: RouteComponentLoader = () => import('../views/auth/Login.vue')
const resellerLayoutLoader: RouteComponentLoader = () => import('../views/reseller/ResellerConsoleLayout.vue')
const personalCenterViewLoader: RouteComponentLoader = () => import('../views/PersonalCenter.vue')

const accountRoute = (view: string | readonly string[], loader: RouteComponentLoader) =>
    templateRoute(view, loader, { region: 'account', meta: { requiresUserAuth: true } })

const resellerRoute = (view: string, loader: RouteComponentLoader) =>
    templateRoute(`reseller/${view}`, loader, { region: 'account', meta: { resellerConsole: true } })

const routeWarmupLoaders: RouteComponentLoader[] = [
    productsViewLoader,
    productDetailViewLoader,
    cartViewLoader,
    checkoutViewLoader,
    paymentViewLoader,
    blogViewLoader,
    noticeViewLoader,
    loginViewLoader,
]

let hasScheduledRouteWarmup = false

const shouldWarmupRoutes = () => {
    if (typeof window === 'undefined' || typeof navigator === 'undefined') {
        return false
    }

    const connection = (navigator as Navigator & {
        connection?: {
            saveData?: boolean
            effectiveType?: string
        }
    }).connection

    if (connection?.saveData) {
        return false
    }

    return connection?.effectiveType !== 'slow-2g' && connection?.effectiveType !== '2g'
}

const scheduleIdleTask = (task: () => void) => {
    if (typeof window === 'undefined') {
        return
    }

    if ('requestIdleCallback' in window && typeof window.requestIdleCallback === 'function') {
        window.requestIdleCallback(task, { timeout: 1500 })
        return
    }

    window.setTimeout(task, 600)
}

const runRouteWarmupQueue = (loaders: RouteComponentLoader[]) => {
    const nextLoader = loaders.shift()
    if (!nextLoader || typeof window === 'undefined') {
        return
    }

    void nextLoader()
        .catch(() => undefined)
        .finally(() => {
            window.setTimeout(() => {
                scheduleIdleTask(() => runRouteWarmupQueue(loaders))
            }, 400)
        })
}

export const warmupCommonRoutes = () => {
    if (hasScheduledRouteWarmup || !shouldWarmupRoutes()) {
        return
    }

    hasScheduledRouteWarmup = true

    const startWarmup = () => {
        window.setTimeout(() => {
            scheduleIdleTask(() => runRouteWarmupQueue([...routeWarmupLoaders]))
        }, 1200)
    }

    if (document.readyState === 'complete') {
        startWarmup()
        return
    }

    window.addEventListener('load', startWarmup, { once: true })
}

const router = createRouter({
    history: createWebHistory(import.meta.env.BASE_URL),
    async scrollBehavior(to, from, savedPosition) {
        const isListRoute = ['home', 'products', 'category-products'].includes(String(to.name))
        if (savedPosition) {
            // 后退/前进到列表页时，等数据加载完再恢复位置，避免页面未撑开就截断
            if (isListRoute) {
                await waitForListScrollSignal()
            }
            return savedPosition
        }
        // 列表页内翻页/搜索只改 query，滚动由 useProductList 决定（首页要停在商品区而不是横幅）
        if (isListRoute && to.path === from.path) {
            return false
        }
        if (to.hash) {
            return { el: to.hash, top: 80 }
        }
        return { top: 0 }
    },
    routes: [
        {
            path: '/',
            name: 'home',
            ...templateRoute('Home', homeViewLoader),
        },
        {
            path: '/products',
            name: 'products',
            ...templateRoute('Products', productsViewLoader, { listFallback: homeViewLoader }),
        },
        {
            path: '/categories/:slug',
            name: 'category-products',
            ...templateRoute('Products', productsViewLoader, { listFallback: homeViewLoader }),
        },
        {
            path: '/products/:slug',
            name: 'product-detail',
            ...templateRoute('ProductDetail', productDetailViewLoader),
        },
        {
            path: '/cart',
            name: 'cart',
            ...templateRoute('Cart', cartViewLoader),
        },
        {
            path: '/checkout',
            name: 'checkout',
            ...templateRoute('Checkout', checkoutViewLoader),
        },
        {
            path: '/pay',
            name: 'payment',
            ...templateRoute('Payment', paymentViewLoader),
        },
        {
            path: '/me',
            name: 'personal-center',
            ...accountRoute(['personal/Overview', 'PersonalCenter'], personalCenterViewLoader),
            props: { section: 'overview' },
        },
        {
            path: '/me/profile',
            name: 'personal-center-profile',
            ...accountRoute(['personal/Profile', 'PersonalCenter'], personalCenterViewLoader),
            props: { section: 'profile' },
        },
        {
            path: '/me/security',
            name: 'personal-center-security',
            ...accountRoute(['personal/Security', 'PersonalCenter'], personalCenterViewLoader),
            props: { section: 'security' },
        },
        {
            path: '/me/orders',
            name: 'personal-center-orders',
            ...accountRoute(['personal/Orders', 'PersonalCenter'], personalCenterViewLoader),
            props: { section: 'orders' },
        },
        {
            path: '/me/wallet',
            name: 'personal-center-wallet',
            ...accountRoute(['personal/Wallet', 'PersonalCenter'], personalCenterViewLoader),
            props: { section: 'wallet' },
        },
        {
            path: '/me/gift-cards',
            name: 'personal-center-gift-cards',
            ...accountRoute(['personal/GiftCard', 'PersonalCenter'], personalCenterViewLoader),
            props: { section: 'giftCard' },
        },
        {
            path: '/me/api',
            name: 'personal-center-api',
            ...accountRoute(['personal/API', 'PersonalCenter'], personalCenterViewLoader),
            props: { section: 'api' },
        },
        {
            path: '/me/affiliate',
            name: 'personal-center-affiliate',
            ...accountRoute(['personal/Affiliate', 'PersonalCenter'], personalCenterViewLoader),
            props: { section: 'affiliate' },
        },
        {
            path: '/me/reseller',
            name: 'personal-center-reseller',
            redirect: '/reseller',
            meta: { requiresUserAuth: true, resellerConsole: true }
        },
        {
            path: '/reseller',
            component: resellerLayoutLoader,
            meta: { requiresUserAuth: true, resellerConsole: true },
            children: [
                { path: '', name: 'reseller-dashboard', ...resellerRoute('ResellerDashboard', () => import('../views/reseller/ResellerDashboard.vue')) },
                { path: 'apply', name: 'reseller-apply', ...resellerRoute('ResellerApply', () => import('../views/reseller/ResellerApply.vue')) },
                { path: 'domains', name: 'reseller-domains', ...resellerRoute('ResellerDomains', () => import('../views/reseller/ResellerDomains.vue')) },
                { path: 'site', name: 'reseller-site', ...resellerRoute('ResellerSiteConfig', () => import('../views/reseller/ResellerSiteConfig.vue')) },
                { path: 'products', name: 'reseller-products', ...resellerRoute('ResellerProducts', () => import('../views/reseller/ResellerProducts.vue')) },
                { path: 'orders', name: 'reseller-orders', ...resellerRoute('ResellerOrders', () => import('../views/reseller/ResellerOrders.vue')) },
                { path: 'orders/:order_no', name: 'reseller-order-detail', ...resellerRoute('ResellerOrderDetail', () => import('../views/reseller/ResellerOrderDetail.vue')) },
                { path: 'finance', name: 'reseller-finance', ...resellerRoute('ResellerFinance', () => import('../views/reseller/ResellerFinance.vue')) },
                { path: 'ledger', name: 'reseller-ledger', ...resellerRoute('ResellerLedger', () => import('../views/reseller/ResellerLedger.vue')) },
                { path: 'withdraws', name: 'reseller-withdraws', ...resellerRoute('ResellerWithdraws', () => import('../views/reseller/ResellerWithdraws.vue')) },
            ],
        },
        {
            path: '/orders/:order_no',
            name: 'order-detail',
            ...accountRoute('OrderDetail', () => import('../views/OrderDetail.vue')),
        },
        {
            path: '/recharge-orders/:recharge_no',
            name: 'recharge-order-detail',
            ...accountRoute('RechargeOrderDetail', () => import('../views/RechargeOrderDetail.vue')),
        },
        {
            path: '/guest/orders',
            name: 'guest-orders',
            ...templateRoute('GuestOrders', () => import('../views/GuestOrders.vue')),
        },
        {
            path: '/guest/orders/:order_no',
            name: 'guest-order-detail',
            ...templateRoute('GuestOrderDetail', () => import('../views/GuestOrderDetail.vue')),
        },
        {
            path: '/blog',
            name: 'blog',
            ...templateRoute('Blog', blogViewLoader),
        },
        {
            path: '/blog/:slug',
            name: 'blog-detail',
            ...templateRoute('BlogDetail', () => import('../views/BlogDetail.vue')),
        },
        {
            path: '/notice',
            name: 'notice',
            ...templateRoute('Notice', noticeViewLoader),
        },
        {
            path: '/about',
            name: 'about',
            ...templateRoute('About', () => import('../views/About.vue')),
        },
        {
            path: '/terms',
            name: 'terms',
            ...templateRoute('Legal', () => import('../views/Legal.vue')),
            props: { type: 'terms' }
        },
        {
            path: '/privacy',
            name: 'privacy',
            ...templateRoute('Legal', () => import('../views/Legal.vue')),
            props: { type: 'privacy' }
        },
        {
            path: '/auth/login',
            name: 'user-login',
            ...templateRoute('auth/Login', loginViewLoader, { meta: { userGuest: true } }),
        },
        {
            path: '/auth/register',
            name: 'user-register',
            ...templateRoute('auth/Register', () => import('../views/auth/Register.vue'), { meta: { userGuest: true } }),
        },
        {
            path: '/auth/forgot',
            name: 'user-forgot',
            ...templateRoute('auth/Forgot', () => import('../views/auth/Forgot.vue'), { meta: { userGuest: true } }),
        },
        {
            path: '/auth/telegram/callback',
            name: 'user-telegram-callback',
            ...templateRoute('auth/TelegramCallback', () => import('../views/auth/TelegramCallback.vue')),
        },
        {
            path: GOOGLE_REDIRECT_FRONTEND_CALLBACK_PATH,
            name: 'user-google-callback',
            ...templateRoute('auth/GoogleCallback', () => import('../views/auth/GoogleCallback.vue')),
        },
        {
            path: '/:pathMatch(.*)*',
            name: 'not-found',
            ...templateRoute('NotFound', () => import('../views/NotFound.vue')),
        },
    ],
})

// Navigation Guard
router.beforeEach(async (to, _from, next) => {
    const userAuthStore = useUserAuthStore()
    const appStore = useAppStore()
    void captureAffiliateFromRoute(to)

    // Ensure config is loaded before checking template mode
    if (!appStore.config) {
        await appStore.loadConfig()
    }

    if (to.meta.requiresUserAuth) {
        if (!userAuthStore.isAuthenticated) {
            const redirect = encodeURIComponent(to.fullPath)
            next(`/auth/login?redirect=${redirect}`)
        } else if (to.meta.resellerConsole && !appStore.canAccessResellerConsole) {
            next('/me/orders')
        } else {
            next()
        }
    }
    else if (to.meta.userGuest) {
        if (userAuthStore.isAuthenticated) {
            next('/me/orders')
        } else {
            next()
        }
    }
    else {
        next()
    }
})

// Update SEO on route change
router.afterEach(() => {
    const appStore = useAppStore()
    const telegramMiniAppStore = useTelegramMiniAppStore()
    appStore.applySEO()
    telegramMiniAppStore.syncRouteBackButton(router.currentRoute.value.path, () => {
        if (window.history.length > 1) {
            router.back()
            return
        }
        void router.push('/')
    })
})

export default router
