import { defineOverridesPreferences } from '@vben/preferences';

/**
 * @description 项目配置文件
 * 只需要覆盖项目中的一部分配置，不需要的配置不用覆盖，会自动使用默认配置
 * !!! 更改配置后请清空缓存，否则可能不生效
 */
export const overridesPreferences = defineOverridesPreferences({
  app: {
    name: import.meta.env.VITE_APP_TITLE,
    // 权限模式: 'frontend' 前端控制 | 'backend' 后端控制
    accessMode: 'frontend',
    // 登录页布局: 'panel-left' | 'panel-center' | 'panel-right'
    authPageLayout: 'panel-right',
    // 检查更新间隔（分钟）
    checkUpdatesInterval: 1,
    // 灰色模式
    colorGrayMode: false,
    // 色弱模式
    colorWeakMode: false,
    // 紧凑模式
    compact: false,
    // 内容区宽度模式: 'wide' 流式 | 'compact' 定宽
    contentCompact: 'wide',
    // 内容区定宽时的最大宽度
    contentCompactWidth: 1200,
    // 默认头像
    defaultAvatar:
      'https://unpkg.com/@vbenjs/static-source@0.1.7/source/avatar-v1.webp',
    // 默认首页路径
    defaultHomePath: '/analytics',
    // 动态标题（浏览器标签显示当前路由标题）
    dynamicTitle: true,
    // 是否开启检查更新
    enableCheckUpdates: true,
    // 是否开启偏好设置面板（false 隐藏齿轮按钮和 Drawer）
    enablePreferences: false,
    // 是否允许复制偏好配置
    enableCopyPreferences: true,
    // 是否开启 token 无感刷新
    enableRefreshToken: false,
    // 布局方式: 'sidebar-nav' | 'header-nav' | 'mixed-nav' | 'sidebar-mixed-nav' | 'full-content'
    layout: 'sidebar-nav',
    // 默认语言: 'zh-CN' | 'en-US'
    locale: 'zh-CN',
    // 登录过期处理方式: 'page' 跳转登录页 | 'modal' 弹窗重新登录
    loginExpiredMode: 'page',
    // 是否开启水印
    watermark: false,
    // 水印内容（空则使用用户名）
    watermarkContent: '',
  },
  breadcrumb: {
    // 是否启用面包屑
    enable: true,
    // 只有一级时是否隐藏
    hideOnlyOne: false,
    // 是否显示首页
    showHome: false,
    // 是否显示图标
    showIcon: true,
    // 样式: 'normal' | 'background'
    styleType: 'normal',
  },
  copyright: {
    // 公司名称
    companyName: 'Vben',
    // 公司网址
    companySiteLink: 'https://www.vben.pro',
    // 版权年份
    date: '2024',
    // 是否启用版权
    enable: true,
    // ICP 备案号
    icp: '',
    // ICP 备案链接
    icpLink: '',
  },
  footer: {
    // 是否启用页脚
    enable: false,
    // 是否固定页脚
    fixed: false,
  },
  header: {
    // 是否启用顶栏
    enable: true,
    // 顶栏高度
    height: 50,
    // 菜单对齐方式: 'start' | 'center' | 'end'
    menuAlign: 'start',
    // 顶栏模式: 'fixed' 固定 | 'static' 静态 | 'auto' 自动隐藏
    mode: 'fixed',
  },
  logo: {
    // 是否显示 Logo
    enable: true,
    // Logo 适应方式: 'contain' | 'fill' | 'cover'
    fit: 'contain',
    // Logo 图片地址
    source:
      'https://unpkg.com/@vbenjs/static-source@0.1.7/source/logo-v1.webp',
  },
  navigation: {
    // 菜单手风琴模式（同级只展开一个）
    accordion: true,
    // 导航菜单分割（混合导航时生效）
    split: true,
    // 菜单样式: 'rounded' 圆角 | 'plain' 朴素
    styleType: 'rounded',
  },
  shortcutKeys: {
    // 是否启用全局快捷键
    enable: true,
    // 快捷键 - 锁屏
    globalLockScreen: true,
    // 快捷键 - 登出
    globalLogout: true,
    // 快捷键 - 偏好设置
    globalPreferences: true,
    // 快捷键 - 全局搜索
    globalSearch: true,
  },
  sidebar: {
    // 自动激活子菜单
    autoActivateChild: false,
    // 是否折叠
    collapsed: false,
    // 显示折叠按钮
    collapsedButton: true,
    // 折叠时是否显示标题
    collapsedShowTitle: false,
    // 折叠后宽度
    collapseWidth: 60,
    // 是否可拖拽调整宽度
    draggable: true,
    // 是否启用侧边栏
    enable: true,
    // 鼠标悬停时自动展开
    expandOnHover: true,
    // 是否显示固定按钮
    fixedButton: true,
    // 混合导航时侧边栏宽度
    mixedWidth: 80,
    // 侧边栏宽度
    width: 224,
  },
  tabbar: {
    // 标签页是否可拖拽排序
    draggable: true,
    // 是否启用标签栏
    enable: true,
    // 标签栏高度
    height: 38,
    // 是否开启 KeepAlive 缓存
    keepAlive: true,
    // 最大标签数（0 不限制）
    maxCount: 0,
    // 鼠标中键关闭标签
    middleClickToClose: false,
    // 标签页持久化（刷新后保留）
    persist: true,
    // 是否显示图标
    showIcon: true,
    // 是否显示最大化按钮
    showMaximize: true,
    // 是否显示更多按钮
    showMore: true,
    // 是否显示刷新按钮
    showRefresh: true,
    // 标签样式: 'chrome' | 'card' | 'plain' | 'brisk'
    styleType: 'chrome',
    // 标签页访问历史
    visitHistory: true,
    // 是否支持鼠标滚轮切换
    wheelable: true,
  },
  theme: {
    // 内置主题: 'default' | 'violet' | 'pink' | 'rose' | 'sky-blue' | 'deep-blue' 等
    builtinType: 'default',
    // 危险色
    colorDestructive: 'hsl(348 100% 61%)',
    // 主色
    colorPrimary: 'hsl(212 100% 45%)',
    // 成功色
    colorSuccess: 'hsl(144 57% 58%)',
    // 警告色
    colorWarning: 'hsl(42 84% 61%)',
    // 主题模式: 'light' 亮色 | 'dark' 暗色 | 'auto' 跟随系统
    mode: 'light',
    // 圆角大小
    radius: '0.5',
    // 全局字号
    fontSize: 16,
    // 半深色顶栏
    semiDarkHeader: false,
    // 半深色侧边栏
    semiDarkSidebar: false,
    // 半深色子侧边栏
    semiDarkSidebarSub: false,
  },
  transition: {
    // 是否开启页面切换动画
    enable: true,
    // 是否开启页面加载 loading
    loading: true,
    // 动画名称: 'fade-slide' | 'fade' | 'fade-up' | 'fade-down'
    name: 'fade-slide',
    // 是否开启顶部进度条
    progress: true,
  },
  widget: {
    // 全屏按钮
    fullscreen: true,
    // 全局搜索
    globalSearch: true,
    // 语言切换
    languageToggle: true,
    // 锁屏功能
    lockScreen: true,
    // 通知
    notification: true,
    // 刷新按钮
    refresh: true,
    // 侧边栏切换按钮
    sidebarToggle: true,
    // 主题切换按钮
    themeToggle: true,
    // 时区设置
    timezone: false,
  },
});
