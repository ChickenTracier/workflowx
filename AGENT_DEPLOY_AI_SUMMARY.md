# WorkflowX Agent Deploy — ClientDesktop AI Summary 展示

> 基线版本：WorkflowX v0.7.3\
> 适用范围：`Client_Desktop/` 为主，必要时仅做最小后端/API 适配\
> 目标：在 Civitai 模型详情页展示现有 AI Summary，并提供“查看原文 / Show original”功能\
> 原则：不改变现有 AI Summary 生成链路，不让 ClientDesktop 主动触发 Summary 生成

---

## 1. 项目背景

WorkflowX 当前由 4 个主要组件组成：

- `Server/`：Go + Gin + GORM + MySQL
- `Client_Desktop/`：Nuxt 4 + Vue 3 + Tailwind
- `Admin/`：Vben Admin v5 + Ant Design Vue + TypeScript
- `frontend/`：ComfyUI frontend 子模块，用于工作流预览

本次迭代只针对 **ClientDesktop 的 AI Summary 展示能力缺失**。

当前后端已经存在公开 Summary API：

```http
GET /api/v1/models/:id/summary
```

当前数据库 `model_summaries` 已包含：

- `civitai_model_id`
- `summary_text`
- `summary_text_en`
- `persona_id`
- `status`
- `is_hidden`

当前 Admin 已经具备 AI Summary 管理和 Markdown 展示能力。

---

## 2. 最终目标

在：

```text
Client_Desktop/pages/models/[id].vue
```

对应的 Civitai 模型详情页中加入 AI Summary 展示区域。

要求：

1. 根据 ClientDesktop 当前设置语言自动选择 Summary。
2. 中文优先显示 `summary_text`。
3. 英文优先显示 `summary_text_en`。
4. 当前语言版本缺失时自动 fallback 到另一语言。
5. AI Summary 按 Markdown 安全渲染。
6. 提供“查看原文 / Show original”。
7. “原文”指 **Civitai 原始 Model Description**。
8. 原文不得被 AI 改写、摘要、翻译、审查或删除内容。
9. 原文仅允许做渲染安全层面的 sanitize。
10. ClientDesktop 不允许触发 AI Summary 生成。
11. Summary 不存在、加载失败、未完成等情况不得影响模型详情页其他内容。
12. 不使用 Modal，原文直接在 Summary 区域内展开。
13. 主要逻辑放入独立组件，不把全部逻辑堆进 `[id].vue`。

---

# 3. AI Summary 数据语义

必须明确：

```text
summary_text
summary_text_en
```

均属于 **AI 生成后的 Summary**。

它们都不是 Civitai 原始 Description。

当前约定：

```text
summary_text
= 中文 AI Summary / primary Summary

summary_text_en
= 英文 AI Summary
```

不要实现以下错误逻辑：

```text
summary_text = original description
```

这是错误的。

---

# 4. 原文定义

“查看原文 / Show original”中的“原文”必须定义为：

```text
Civitai 原始 Model Description
```

数据流：

```text
Civitai Model Description
        │
        ├──────────────────────→ Show Original
        │
        ▼
   AI Summary Pipeline
        │
        ├── summary_text
        └── summary_text_en
```

## 原文必须保持不可变语义

Agent 必须遵守：

- 不总结原文
- 不翻译原文
- 不审查原文
- 不过滤 NSFW/R18/Gore 文本
- 不删除成人内容
- 不重写链接
- 不替换词语
- 不调用 AI 重新处理原文
- 不因为 Summary Prompt 的安全要求修改原文

允许的唯一处理：

```text
XSS / executable HTML sanitization
```

也就是说：

```text
原始 Description
→ 保留内容语义
→ 防止脚本/危险 HTML 执行
→ Render
```

sanitize 属于浏览器展示安全，不属于内容过滤。

---

# 5. AI Summary Prompt 的内容结构

现有 AI Summary Prompt 要求 AI 从 Civitai Model Description 中生成固定结构：

```markdown
# AI Summary

...

# Tag

`
#tag1, #tag2, #tag3
`

# Related Links

- [Name1](https://...)
- [Name2](https://...)
```

ClientDesktop 第一阶段必须把这一结果视为 **Markdown 展示源**。

不要使用正则表达式硬拆：

```text
# AI Summary
# Tag
# Related Links
```

原因：

- Prompt 后续可能迭代；
- Markdown 内容内部可能存在复杂格式；
- 手写 parser 容易和 AI 输出细节耦合；
- Admin 已经采用 Markdown 展示思路。

第一阶段：

```text
summary_text / summary_text_en
→ Markdown parser
→ sanitizer
→ HTML render
```

---

# 6. Summary Prompt 的既有业务规则

Agent 不需要在 ClientDesktop 重新实现以下过滤逻辑，这些属于 AI Summary 生成阶段。

Prompt 的目标为：

- 总结模型用途
- 模型定位
- 绘画风格
- 擅长生成内容
- 推荐应用场景
- Base Model
- Steps / CFG / Sampler / Clip Skip / VAE / Trigger Words / LoRA 权重
- 与模型使用有关的作者提示

忽略：

- Changelog
- 作者自我介绍
- 鸣谢
- 打赏
- 社交宣传
- 下载说明
- 安装教程
- 评论
- FAQ
- 重复内容
- 图片说明
- Markdown/HTML 装饰
- Emoji
- Banner
- 广告

AI 生成结果需要过滤：

- NSFW
- R18
- Explicit
- 成人内容
- Fetish
- BDSM
- 性暗示
- 敏感身体部位描述
- 成人 Prompt
- Gore
- 情色标签
- Violence / Offensive 等被 Prompt 禁止的标签

注意：

**以上规则仅影响 AI Summary 结果，不影响“查看原文”。**

---

# 7. 语言选择规则

必须复用 ClientDesktop 已有：

```text
composables/useLocale.ts
```

不得新增独立的 Summary Language 设置。

逻辑：

```text
locale == zh
    → 优先 summary_text
    → 若为空，fallback summary_text_en

locale == en
    → 优先 summary_text_en
    → 若为空，fallback summary_text
```

建议实现为单独 computed：

```ts
const localizedSummary = computed(() => {
  if (locale.value === 'en') {
    return summary.value?.summary_text_en || summary.value?.summary_text || ''
  }

  return summary.value?.summary_text || summary.value?.summary_text_en || ''
})
```

不要把 fallback 分散在模板多个位置。

---

# 8. ClientDesktop 文件修改建议

## 8.1 新增组件

新增：

```text
Client_Desktop/components/ModelAISummary.vue
```

该组件负责：

- 获取 Summary
- loading 状态
- error 状态
- empty / unavailable 状态
- 当前语言选择
- fallback
- Markdown render
- Show Original toggle
- 原文安全渲染
- AI-generated 标识

建议 props：

```ts
defineProps<{
  modelId: number | string
  originalDescription?: string | null
}>()
```

不要让组件自己重复请求完整 Model Details，避免：

```text
models/[id].vue 请求 model
+
ModelAISummary 再请求 model
```

原始 Description 应由父页面已有 model 数据直接传入。

---

## 8.2 修改模型详情页

修改：

```text
Client_Desktop/pages/models/[id].vue
```

职责：

1. 按现有逻辑获取模型详情。
2. 从模型详情数据获得 Civitai `description`。
3. 插入：

```vue
<ModelAISummary
  :model-id="model.id"
  :original-description="model.description"
/>
```

具体 prop 名可按照实际 API 字段调整。

不要把以下逻辑直接全部写在 `[id].vue`：

- Summary fetch
- Markdown parsing
- locale fallback
- 展开状态
- sanitizer

这些应由 `ModelAISummary.vue` 管理。

---

## 8.3 修改 useAPI

修改：

```text
Client_Desktop/composables/useAPI.ts
```

新增统一 API 方法，例如：

```ts
getModelSummary(modelId)
```

内部请求：

```http
GET /api/v1/models/:id/summary
```

禁止组件内散落直接 `$fetch()` 到硬编码 API 地址。

必须继续走项目已有 API Client。

---

# 9. Summary API 返回结构

Agent 应首先检查当前：

```text
Server/internal/handler/public_summary.go
```

及对应 service / repository 的实际 JSON 返回。

不要凭本文件臆造字段。

目标 Client 类型至少需要能够读取：

```ts
interface ModelSummary {
  summary_text?: string | null
  summary_text_en?: string | null
  status?: string
  is_hidden?: boolean
}
```

如果现有 API 已经提供等价字段：

**不要修改 Server。**

只有在 Client 无法通过现有公开 API 正常取得这两个 Summary 字段时，才允许进行最小 Server 修改。

---

# 10. Server 修改原则

默认：

```text
NO SERVER CHANGE
```

现有公开 API 已经存在：

```http
GET /api/v1/models/:id/summary
```

Client 不允许新增：

```http
POST /summarize
```

Client 不允许调用 Admin summarize API。

Client 不允许：

- 创建 Summary
- 修改 Summary
- 删除 Summary
- 重新生成 Summary
- 选择 persona
- 调 AstrBot

AI Summary 生成权限仍然属于现有 Admin 流程。

---

# 11. Markdown 渲染

AI Summary 当前输出是 Markdown，因此不能简单用：

```vue
{{ summary }}
```

作为最终展示方案。

应使用 Markdown renderer。

如果 ClientDesktop 当前尚未安装 Markdown parser，可以选择稳定、轻量方案，例如：

```text
marked
```

但 Agent 应首先检查现有依赖，避免重复引入已有功能。

渲染流程必须是：

```text
Markdown
↓
HTML
↓
sanitize
↓
v-html
```

禁止：

```text
Markdown
↓
raw HTML
↓
v-html
```

---

# 12. Sanitizer

AI Summary 和 Civitai 原始 Description 都属于不可完全信任的文本源。

必须进行 HTML sanitization。

推荐使用成熟 sanitizer，例如：

```text
DOMPurify
```

或项目已有等价实现。

要求：

- 禁止 `<script>`
- 禁止 inline event handler
- 禁止 `javascript:` URL
- 禁止可执行危险节点
- 保留安全 Markdown HTML
- 保留安全链接
- 保留基础排版
- 保留原始 Description 的文本语义

不要自己写脆弱的 regex sanitizer。

---

# 13. Original Description 渲染

原始 Description 可能包含：

- Markdown
- HTML
- URL
- Civitai 格式化文本

优先按照当前 Civitai 数据的实际格式处理。

Agent 必须先查看：

```text
Server/internal/service/civitai.go
Client_Desktop/pages/models/[id].vue
```

确认 `description` 字段当前是：

- 原始 HTML
- Markdown
- 已清洗 HTML
- 纯文本

然后采取最小正确方案。

无论如何：

```text
DO NOT alter semantic content
```

---

# 14. UI 结构

建议 UI：

```text
┌───────────────────────────────────────────┐
│ ✦ AI Summary                              │
│                                           │
│ [rendered localized AI summary]           │
│                                           │
│ AI-generated content                      │
│                                           │
│ Show original                             │
│                                           │
│ ───────────────────────────────────────   │
│ original description ...                  │
│ original description ...                  │
└───────────────────────────────────────────┘
```

要求：

## AI Summary

- 正常正文尺寸
- 与模型 Description 有明确视觉区别
- 不要伪装成作者自己写的 Description

## AI-generated 标识

显示：

中文：

```text
AI 生成内容
```

英文：

```text
AI-generated content
```

使用较弱视觉层级。

## Show Original

中文：

```text
查看原文
隐藏原文
```

英文：

```text
Show original
Hide original
```

可使用 text button / link style。

不要 Modal。

## 原文

默认：

```text
collapsed
```

展开后：

- 显示在 AI Summary 下方
- 小字号
- 弱化颜色
- 仍然可正常选择复制
- Links 可正常点击
- 不重新翻译
- 不 AI 重写

建议 Tailwind 层级：

```text
text-sm
text-gray-400 / dark equivalent
leading-relaxed
```

应适配现有 dark UI，而不是生搬硬编码颜色。

---

# 15. i18n

修改：

```text
Client_Desktop/locales/zh.ts
Client_Desktop/locales/en.ts
```

至少增加：

```text
model.aiSummary
model.aiSummaryLoading
model.aiSummaryUnavailable
model.aiSummaryError
model.showOriginal
model.hideOriginal
model.aiGenerated
```

建议中文：

```text
AI 总结
正在加载 AI 总结…
暂无 AI 总结
AI 总结加载失败
查看原文
隐藏原文
AI 生成内容
```

英文：

```text
AI Summary
Loading AI summary…
AI summary unavailable
Failed to load AI summary
Show original
Hide original
AI-generated content
```

必须继续使用现有：

```text
useLocale.ts
t()
```

不要在 Vue 组件中硬编码中英文双语。

---

# 16. 状态设计

`ModelAISummary.vue` 至少需要覆盖：

```text
loading
ready
empty
processing
error
```

实际 status 名称必须以 Server 当前 API 为准。

---

## loading

显示轻量 loading：

```text
Loading AI summary…
```

不得阻塞整个模型页面。

---

## ready

正常显示 Summary。

---

## empty / unavailable

如果 Summary 不存在：

可以显示：

```text
暂无 AI 总结
```

或者在设计上直接隐藏 Summary 正文区域。

但：

**Show Original 是否保留应根据页面整体布局决定。**

优先建议：

即使 Summary 不存在，如果原始 Description 存在，仍允许用户正常阅读模型原始 Description。

不要因为 AI Summary 不存在就把 Description 一起隐藏。

---

## processing

如果公开 API 能识别 Summary 正在异步生成：

显示：

```text
AI Summary 正在生成
```

Client 第一版不需要主动触发生成。

是否自动轮询：

- 若现有公开 API / Client 已有明确轮询协议，则复用；
- 否则第一版可以不增加新的永久轮询逻辑。

不要自行新增无限 polling。

---

## error

Summary API 失败：

- 不得破坏 model page
- 不抛全局 fatal error
- 不影响模型图片/参数/下载等内容
- 可显示轻量错误文字

---

# 17. Related Links

AI Prompt 允许输出：

```markdown
# Related Links

- [GitHub](https://...)
- [Hugging Face](https://...)
```

这些链接属于 AI Summary Markdown。

必须：

- 安全渲染
- 保留 href
- 推荐 external link 使用：
  - `target="_blank"`
  - `rel="noopener noreferrer"`

不要在 Client 再重新请求这些 URL。

不要修改 URL。

---

# 18. Tags

Prompt 当前输出类似：

```markdown
# Tag

`
#anime, #illustration, #sdxl
`
```

第一阶段：

**按 Markdown 原样展示。**

不要：

- 建立 Tag 数据表
- 自动变成搜索按钮
- 修改为 Client 内部 taxonomy
- 去掉 `#`
- 再次 AI 分类

Tag 结构化可以作为未来迭代，不属于本次。

---

# 19. Prompt 后续修正建议

这部分不要求 Client 实现，但 Agent 如果需要调整 AI Prompt，应遵循下面的最终语义。

当前 Prompt 有几个表达容易造成模型行为不稳定：

## 19.1 语言要求

不要同时出现：

```text
翻译为要求语言
```

和：

```text
500 字中文摘要
```

建议改成：

```text
使用请求指定的输出语言生成摘要。
中文输出不超过 500 字；
其他语言保持等量、简洁的信息密度。
```

---

## 19.2 “中药铺式”

“中药铺式”属于不稳定语义。

建议改成明确要求：

```text
使用信息密集、简洁、适合展示页的摘要风格。
允许使用短句与分点。
避免长篇解释和营销性语言。
```

---

## 19.3 Related Links 与忽略规则

Prompt 中：

```text
忽略 Discord 宣传
忽略下载说明
```

但 Related Links 又允许：

```text
Discord
下载地址
```

最终规则应该明确：

```text
宣传文字不得进入 AI Summary，
但其中真实 URL 仍可进入 Related Links。
```

---

## 19.4 Tag

明确：

- 标签语义为英文小写
- 去重
- <= 30
- Markdown 展示可加 `#`
- 不要输出禁止标签

例如：

```text
anime
illustration
sdxl
```

最终 Markdown：

```text
#anime, #illustration, #sdxl
```

---

# 20. 不允许做的事情

Agent 必须严格避免：

## Client

- 不允许 Client 调 AstrBot
- 不允许 Client 触发 summarize
- 不允许 Client 修改 Summary
- 不允许 Client 删除 Summary
- 不允许 Client创建 Summary
- 不新增独立 Summary language preference
- 不把 `summary_text` 当原始 Description
- 不用 Modal 展示原文
- 不用 regex 拆 Markdown sections
- 不对原始 Description 做 AI filtering
- 不对原始 Description 做 NSFW censorship
- 不翻译原始 Description

## Security

- 不允许裸 `v-html` 第三方 Description
- 不允许裸 `v-html` AI Markdown 输出
- 不允许手写 regex 代替 sanitizer
- 不允许执行第三方 HTML script

## Architecture

- 不要把所有逻辑塞入 `models/[id].vue`
- 不要绕开 `useAPI.ts`
- 不要无必要修改 Go Server
- 不要改变现有 Admin AI Summary 生成流程
- 不要修改 AstrBot SSE 协议
- 不要修改数据库 schema，除非检查现有实现后确认绝对必要

---

# 21. 推荐实施顺序

Agent 应按以下顺序执行。

## Phase 1 — 检查现有实现

阅读：

```text
Client_Desktop/pages/models/[id].vue
Client_Desktop/composables/useAPI.ts
Client_Desktop/composables/useLocale.ts
Client_Desktop/locales/zh.ts
Client_Desktop/locales/en.ts

Server/internal/handler/public_summary.go
Server/internal/service/astrbot.go
Server/internal/model/workflow.go
Server/internal/repository/admin_repo.go
```

同时搜索：

```text
summary_text
summary_text_en
/model/:id/summary
/models/:id/summary
description
marked
v-html
DOMPurify
sanitize
```

确认：

- Summary API 实际返回 JSON
- Model Detail 实际 description 字段
- 当前 Markdown 库
- 当前 sanitize 库
- status 枚举/字符串
- 当前错误响应形式

---

## Phase 2 — API 封装

在：

```text
Client_Desktop/composables/useAPI.ts
```

增加 Summary GET 方法和类型。

禁止改后端，除非现有 API 无法完成需求。

---

## Phase 3 — Markdown + sanitize

优先复用已有依赖。

如果不存在：

安装必要 Markdown / sanitizer 依赖。

不要引入大型编辑器或 Markdown UI framework。

---

## Phase 4 — ModelAISummary

新增：

```text
Client_Desktop/components/ModelAISummary.vue
```

完成：

- fetch
- state
- locale-aware computed
- fallback
- Markdown
- sanitize
- original toggle
- error isolation

---

## Phase 5 — Model page 接入

修改：

```text
pages/models/[id].vue
```

传入：

```text
model id
model description
```

保持现有页面逻辑尽量不动。

---

## Phase 6 — i18n

补齐：

```text
zh.ts
en.ts
```

检查所有新增用户可见字符串都经过 `t()`。

---

## Phase 7 — Build

至少执行：

```bash
cd Client_Desktop
npm run build
```

如果项目 lint/typecheck 有对应脚本，也执行。

不要只验证 `npm run dev`。

---

# 22. 验收测试

必须覆盖以下场景。

## Case 1 — 中文 + 双语 Summary

数据：

```text
summary_text = 中文
summary_text_en = English
locale = zh
```

期望：

```text
中文
```

---

## Case 2 — 英文 + 双语 Summary

```text
locale = en
```

期望：

```text
English
```

---

## Case 3 — 中文缺失

```text
summary_text = ""
summary_text_en = English
locale = zh
```

期望 fallback：

```text
English
```

页面不可报错。

---

## Case 4 — 英文缺失

```text
summary_text = 中文
summary_text_en = ""
locale = en
```

期望 fallback：

```text
中文
```

---

## Case 5 — Summary 不存在

期望：

- Model 页面正常
- 无 fatal error
- 可显示 unavailable 状态
- Description 不受影响

---

## Case 6 — API 500

期望：

- Model 页面正常
- AI Summary 区域独立失败
- 不影响其他模型信息

---

## Case 7 — Original Description

原文包含普通 Markdown/HTML。

点击：

```text
Show original
```

期望：

- 内容展开
- 内容语义保持
- 使用较小字体
- 不翻译
- 不 AI 改写

---

## Case 8 — Original Description 含 NSFW 文本

期望：

- 原文依旧保持原文
- 不因为 Summary Prompt 的 NSFW 规则被删除或改写

---

## Case 9 — XSS

原始 Description 包含例如危险 script / event handler。

期望：

- 页面不执行
- 内容安全
- sanitization 生效

---

## Case 10 — Summary Markdown links

Related Links：

```markdown
[GitHub](https://github.com/...)
```

期望：

- 正常展示
- 正常跳转
- 不执行危险 scheme

---

## Case 11 — 语言热切换

在模型页面不刷新浏览器的情况下切换：

```text
zh → en
```

如果现有 locale 系统支持响应式切换：

期望 Summary 同步切换到另一语言版本。

不要重新请求 API，除非现有架构要求。

---

# 23. Definition of Done

只有满足以下所有条件才算完成：

- [ ] 模型详情页出现 AI Summary
- [ ] 根据当前 Client 语言正确选 Summary
- [ ] zh/en fallback 正常
- [ ] Markdown 正常渲染
- [ ] HTML 已 sanitize
- [ ] Show Original 可展开/折叠
- [ ] Original 是真实 Civitai Description
- [ ] Original 不经 AI 修改
- [ ] Original 不做内容审查
- [ ] Original 仅做安全 sanitization
- [ ] Summary API 错误不会破坏 model page
- [ ] Client 不触发 AI Summary 生成
- [ ] 新 UI 字符串进入 i18n
- [ ] 没有散落硬编码 API
- [ ] 没有裸 `v-html`
- [ ] 没有 regex Markdown section parser
- [ ] `npm run build` 成功
- [ ] 不破坏现有模型浏览、下载、收藏等功能

---

# 24. 最终 Agent 行为要求

执行修改前：

1. 先阅读真实代码。
2. 以真实代码结构为准。
3. 本文件描述目标和架构边界，不代表可以猜测具体 API 类型。
4. 如果现有代码已经有可复用实现，优先复用。
5. 不进行与本需求无关的大规模重构。

执行修改后：

1. 输出修改文件列表。
2. 简述每个文件的改动。
3. 给出 build/test 结果。
4. 明确说明是否修改 Server。
5. 如果发现现有 API / 数据结构与本文档假设不同，说明差异及最终采用方案。
6. 不遗留临时代码、debug log、mock 数据或 TODO 占位。

---

# 25. 本次迭代最终结论

本次功能本质上是：

```text
现有 Civitai Model Detail
          +
现有 Public AI Summary API
          ↓
ClientDesktop ModelAISummary
          ↓
locale-aware Markdown Summary
          +
toggleable immutable Original Description
```

核心边界：

```text
AI Summary = 可处理、可本地化的 AI 生成内容

Original Description = 不可改变语义的 Civitai 原文
```

这两者绝对不要混淆。
