import React from 'react'
import ReactDOM from 'react-dom/client'
import App from './App'
/* CSS 导入顺序（2026-10-06 Track C 收尾）：旧 styles/tokens.css 已随页面迁移完成删除，
   theme/tokens.css 是唯一 token 权威；base.css 承接文档级默认与动效。 */
import './theme/tokens.css'
import './theme/base.css'
import { applyFontSize, applyTheme, storedFontSize, storedTheme, watchSystemTheme } from './theme/theme'

/* 渲染前接线主题运行时。
   data-theme 已由 index.html 的内联脚本在首帧前设好（消除深色启动白闪），
   这里补齐字号档位，并订阅系统主题变化——仅在用户档位为 system 时跟随，
   显式选了 light/dark 的不被系统偏好覆盖。 */
applyFontSize(storedFontSize())
applyTheme(storedTheme())
watchSystemTheme(() => {
  if (storedTheme() === 'system') applyTheme('system')
})

async function boot() {
  let Page: React.ComponentType = App
  if (import.meta.env.DEV) {
    const modules = import.meta.glob<{ default: () => React.ComponentType }>('./local-dev.tsx')
    const load = modules['./local-dev.tsx']
    if (load) Page = (await load()).default()
  }
  ReactDOM.createRoot(document.getElementById('root')!).render(
    <React.StrictMode>
      <Page />
    </React.StrictMode>,
  )
}

void boot()
