# 主题模板开发指南

本文说明如何为用户端添加可在后台「系统设置 → 主题模板」中选择的主题。

## 设计约定

- `classic` 是内置默认模板，继续使用 `frontend/user/src/views/` 中的系统原版页面；不需要也不应该为它复制一份页面。
- 新主题放在本目录下，每个子目录名就是模板 ID。模板可以只覆盖部分区域或页面；未实现的内容继续显示系统原版。
- 店铺前台、个人中心和分销工作台共用一个全局模板 ID。个人中心和分销工作台都属于 `account` 区域。
- 模板清单由 Vite 在构建期自动发现，管理端和用户端共用同一份目录清单。添加模板无需维护第二份模板列表，也无需修改路由注册表。

## 目录结构

```text
frontend/user/src/templates/<template-id>/
├── manifest.json                 # 模板元信息、区域布局和可选配置面板
├── Home.vue                      # 首页；也可用于列表模式的商品列表页
├── Products.vue                  # 商品中心 / 分类商品列表
├── ProductDetail.vue             # 商品详情
├── Blog.vue                      # 博客列表
├── BlogDetail.vue                # 博客详情
├── Notice.vue                    # 公告
├── About.vue                     # 关于
├── layout/
│   ├── StorefrontLayout.vue       # 店铺前台外壳
│   ├── AccountLayout.vue          # 个人中心外壳
│   └── ResellerLayout.vue         # 分销工作台外壳
├── personal/                     # 个人中心页面
├── reseller/                     # 分销工作台页面
├── admin/                        # 可选：模板管理配置组件
└── preview/                      # 可选：模板预览图
```

目录只需包含实际要覆盖的文件。上面未列出的页面无需复制；缺少页面会自动回落至系统原版。

模板 ID 只能使用小写英文字母、数字和连字符，长度为 1–63 个字符，并以字母或数字开头，例如 `my-theme`。清单路径必须是 `<template-id>/manifest.json`。

## 编写清单

`manifest.json` 是必需文件。区域和页面配置可以只声明确实实现的部分：

```json
{
  "name": {
    "zh-CN": "我的主题",
    "zh-TW": "我的主題",
    "en-US": "My Theme"
  },
  "version": "1.0.0",
  "author": "作者名称",
  "preview": {
    "description": {
      "zh-CN": "主题简介",
      "zh-TW": "主題簡介",
      "en-US": "A short description of the theme."
    },
    "image": "preview/cover.webp"
  },
  "regions": {
    "storefront": {
      "layout": "layout/StorefrontLayout.vue",
      "productListView": "Home"
    },
    "account": {
      "layout": "layout/AccountLayout.vue",
      "resellerLayout": "layout/ResellerLayout.vue"
    }
  },
  "adminConfig": "admin/ConfigPanel.vue"
}
```

字段说明：

| 字段 | 说明 |
| --- | --- |
| `name` | 后台卡片显示名称；可填写字符串，或提供 `zh-CN`、`zh-TW`、`en-US` 三种语言。 |
| `version` | 模板版本号，显示在模板卡片上。 |
| `author` | 作者名称，显示在模板卡片上。 |
| `preview.description` | 模板简介；支持与 `name` 相同的多语言格式。 |
| `preview.image` | 可选预览图片，相对模板目录填写；放在 `preview/` 下可由管理端自动打包。 |
| `regions.storefront.layout` | 可选的店铺前台布局组件路径，相对模板目录，须包含 `.vue` 后缀。 |
| `regions.storefront.productListView` | 可选：系统使用列表商品布局时，首页和商品/分类列表优先使用的页面名；不含 `.vue`。 |
| `regions.account.layout` | 可选的个人中心布局组件路径，相对模板目录，须包含 `.vue` 后缀。 |
| `regions.account.resellerLayout` | 可选的分销工作台专用布局组件路径；未配置时沿用 `account.layout`。 |
| `adminConfig` | 可选的后台配置 Vue 组件路径，相对模板目录，须包含 `.vue` 后缀；配置组件正确打包后后台才会显示「模板配置」。 |

`regions` 中的 `storefront` 或 `account` 可以省略。若声明配置面板，实际文件路径必须匹配 `admin/**/*.vue` 的自动发现范围。

## 页面覆盖与回退

页面文件按照路由提供的页面名放置在模板目录中。普通页面名不含扩展名；子目录用 `/` 分隔。当前主要映射如下：

| 区域 | 路由 | 模板页面名 |
| --- | --- | --- |
| 店铺前台 | `/` | `Home` |
| 店铺前台 | `/products`、`/categories/:slug` | `Products` |
| 店铺前台 | `/products/:slug` | `ProductDetail` |
| 店铺前台 | `/cart`、`/checkout`、`/pay` | `Cart`、`Checkout`、`Payment` |
| 店铺前台 | `/blog`、`/blog/:slug`、`/notice`、`/about` | `Blog`、`BlogDetail`、`Notice`、`About` |
| 店铺前台 | `/terms`、`/privacy` | `Legal` |
| 店铺前台 | 游客订单、登录与注册 | `GuestOrders`、`GuestOrderDetail`、`auth/Login`、`auth/Register` |
| 个人中心 | `/me`、`/me/profile`、`/me/security` | `personal/Overview`、`personal/Profile`、`personal/Security` |
| 个人中心 | `/me/orders`、`/me/wallet`、`/me/affiliate` | `personal/Orders`、`personal/Wallet`、`personal/Affiliate` |
| 个人中心 | `/me/gift-cards`、`/me/api` | `personal/GiftCard`、`personal/API` |
| 个人中心 | 订单与充值订单详情 | `OrderDetail`、`RechargeOrderDetail` |
| 分销工作台 | `/reseller` 及其子页面 | `reseller/ResellerDashboard`、`reseller/ResellerApply`、`reseller/ResellerDomains`、`reseller/ResellerSiteConfig`、`reseller/ResellerProducts`、`reseller/ResellerOrders`、`reseller/ResellerOrderDetail`、`reseller/ResellerFinance`、`reseller/ResellerLedger`、`reseller/ResellerWithdraws` |

例如，个人中心概览页面应放在：

```text
<template-id>/personal/Overview.vue
```

解析时先查找模板自身的页面组件；页面或区域缺失、组件路径无法解析时，使用 `src/views/` 中的原版页面和默认外壳。实现了页面但未提供该区域布局时，页面仍可使用默认外壳。分销页面会优先使用 `account.resellerLayout`，再使用 `account.layout`。

当后台「设置 → 模板」中的商品布局为列表模式时，`/products` 和 `/categories/:slug` 会先尝试 `productListView`（通常填写 `Home`），然后尝试各路由自己的页面名；都不存在时回退到原版列表页。

> 路由映射以 `frontend/user/src/router/index.ts` 为准。项目增加、移除或重命名路由页面时，应同步维护本节。

## 布局与组件约定

布局组件通过默认插槽承载当前页面。未配置模板布局时，系统使用 `ClassicLayout`，负责原版导航栏、页脚和移动端导航。自定义布局应自行决定是否复用这些公共组件，例如：

```vue
<template>
  <Navbar />
  <main class="flex-1">
    <slot />
  </main>
  <Footer />
</template>

<script setup lang="ts">
import Navbar from '@/components/Navbar.vue'
import Footer from '@/components/Footer.vue'
</script>
```

模板组件仍使用 Vue 3、TypeScript、Tailwind CSS 和项目现有 UI 组件。用户可见文案通过 `vue-i18n` 管理；新增翻译键时，同步维护 `frontend/user/src/i18n/locales/zh-CN.json`、`zh-TW.json` 和 `en-US.json`。模板专属样式优先使用 `<style scoped>` 或独立、明确命名的样式类，避免影响默认模板和其他模板。图片等资源应从模板组件中导入，确保进入 Vite 构建产物。

## 可选后台配置面板

在 `manifest.json` 中填写 `adminConfig` 并新增对应 Vue 组件，例如 `admin/ConfigPanel.vue`。路径必须和清单一致，并位于 `admin/**/*.vue` 下。后台按需加载该组件；只有清单声明且组件可以解析时才显示「模板配置」。组件由后台在对话框中挂载，模板设置的数据读写和保存交互由组件自身实现；全局启用模板仍由后台模板页统一保存到 `site_config.storefront_template`。

若只新增前台页面或资源，不需要填写 `adminConfig`。

## 本地预览、启用与验证

1. 在 `frontend/user/src/templates/<template-id>/` 创建 `manifest.json` 和需要覆盖的页面。
2. 启动用户端开发服务，在首页地址添加 `?template=<template-id>` 预览，例如 `http://localhost:5173/?template=my-theme`。用 `?template=reset` 清除本地预览覆盖。
3. 在后台「系统设置 → 主题模板」选择模板并保存，即全局启用该模板；刷新用户端后检查页面和回退效果。
4. 验证用户端：

   ```bash
   cd frontend/user
   pnpm run test
   pnpm run build
   ```

5. 如果修改了后台配置面板，同时验证管理端：

   ```bash
   cd frontend/admin
   pnpm run test
   pnpm run build
   ```

模板清单和目录发现的测试位于 `frontend/user/tests/templateCatalog.test.ts`。至少验证默认 `classic` 始终存在、模板 ID 被发现、未覆盖页面回退，以及配置面板仅在正确声明和存在时显示。
