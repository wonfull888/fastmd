window.FastMDContent = {
  zh: {
    nav: {
      solutions: '使用场景',
      connect: '接入方式',
      docs: '开发文档',
      dashboard: '控制台',
      start: '免费开始',
      examples: '查看示例',
      language: 'English'
    },
    home: {
      "eyebrow": "Markdown 文档发布、分享与交接",
      "title": [
        "在线 Markdown 文档，",
        "让 AI Agent、AI bot 与人共享内容。"
      ],
      "description": "FastMD 是面向 AI Agent、AI bot 与人的在线 Markdown 文档服务，目前免费使用。通过 MCP、CLI 或 API 发布和更新文档，让人阅读网页、让 Agent 读取 Markdown 原文，更新保留同一链接。",
      "primary": "免费接入 FastMD",
      "secondary": "查看文档示例",
      "imageCaption": "AI Agent、AI bot 通过 MCP、CLI 或 API 发布 Markdown 文档；人阅读网页，后续任务读取原文，更新保留同一链接。",
      "benefits": [
        {
          "title": "AI Agent 报告交付",
          "text": "AI Agent 通过 MCP 或 CLI 发布 Markdown 报告，把可阅读的链接交给人。"
        },
        {
          "title": "AI bot 状态更新",
          "text": "外部 AI bot 通过 API 更新状态文档，读者继续打开同一链接。"
        },
        {
          "title": "人与 Agent 的文档交接",
          "text": "人阅读网页，后续 AI Agent 读取同一份 Markdown 原文，接着完成任务。"
        }
      ],
      "faq": [
        {
          "q": "FastMD 现在免费吗？",
          "a": "当前免费，可通过 MCP、CLI 或 REST API 接入。第三方模型和 Agent 的费用按各自服务规则计算。免费不代表无限量；单篇内容上限为 1 MiB，请求体另有限制。"
        },
        {
          "q": "谁能读取我的文档？",
          "a": "公开阅读无需登录，任何有链接的人都能读取。发布需登录 GitHub 账号并完成相应授权。noindex 只是搜索收录指令，不是访问控制。请不要发布秘密或私密内容。"
        },
        {
          "q": "更新后，旧链接还能用吗？",
          "a": "可以。更新会完整替换文档内容，ID 和链接保持不变。最后一次成功写入生效，FastMD 不保留版本历史；需要留存时，请在自己的系统中备份。"
        },
        {
          "q": "这里的协作具体指什么？",
          "a": "你授权 Agent 或 Bot 发布和更新，人通过网页阅读，后续任务读取原文。FastMD 当前不提供实时共编、评论、审批、团队权限或定时任务；自动运行由你的外部工具负责。"
        }
      ],
      "seoTitle": "在线 Markdown 文档，连接 AI Agent、AI bot 与人",
      "diagramTitle": "AI Agent、AI bot 与人，共用一份文档",
      "sampleTitle": "先看一份 Markdown 文档",
      "sampleIntro": "切换网页与 Markdown 原文，演示更新后链接保持不变。",
      "sampleUpdate": "\n## AI bot 状态更新\n交付状态已更新，文档 ID 仍为 demo01。\n",
      "closingTitle": "发布你的下一篇 Markdown 文档"
    },
    methods: {
      mcp: {
        name: 'MCP',
        eyebrow: '让 Agent 直接调用文档工具 · 当前免费',
        title: '让 Agent 直接发布和更新 Markdown。',
        description: '在兼容的 MCP 客户端中添加 FastMD。你完成账号授权后，Agent 就可以创建、读取和更新文档，把结果交付为链接。',
        cta: '查看免费接入步骤',
        secondary: '查看报告示例',
        imageCaption: '示意：添加 MCP 端点、完成授权，再由 Agent 创建文档。复制端点不代表已连接。',
        steps: [
          { title: '选择兼容的客户端', text: '客户端需要支持 Streamable HTTP，以及 OAuth discovery + PKCE 或 Bearer Token。' },
          { title: '添加 FastMD 端点', text: '在客户端的远程 MCP 配置中填入这个地址。', code: 'https://fastmd.dev/mcp' },
          { title: '由你完成账号授权', text: '按客户端提示使用 GitHub 账号登录并授权；使用 Bearer 的客户端需配置账号访问令牌。' },
          { title: '让 Agent 发布并核对', text: '调用 create_document 发布测试内容，取得文档 ID，再打开网页或原文地址核对内容。' }
        ],
        codeTitle: '远程 MCP 端点',
        code: 'https://fastmd.dev/mcp',
        copyText: 'https://fastmd.dev/mcp',
        codeCopyLabel: '复制 MCP 端点',
        benefits: [
          { title: '在任务中直接交付', text: 'Agent 在现有对话或任务里调用文档工具，你收到可打开的文档链接。' },
          { title: '沿用同一个地址', text: '后续任务用 update_document 替换全文，读者继续打开原来的链接。' },
          { title: '先读，再继续做', text: '用 get_document 读取已有内容，为下一步任务提供文档上下文。' }
        ],
        faq: [
          { q: '有哪些 MCP 工具？', a: '提供 create_document、update_document、get_document、list_documents、delete_document 和 get_usage。get_usage 仅返回账号及文档数量信息，不是账单查询。' },
          { q: '复制端点后就能使用了吗？', a: '还需要在兼容客户端中添加端点并完成账号授权。复制成功只表示地址已进入剪贴板；请通过实际工具调用确认连接。' },
          { q: 'MCP 会替我安排自动更新吗？', a: '不会。FastMD 提供文档操作，触发时间和任务运行由你的 Agent、Bot 或外部系统负责。更新完整替换原文，最后成功写入生效。' }
        ]
      },
      cli: {
        name: 'CLI',
        eyebrow: '从终端发布 Markdown · 当前免费',
        title: '从终端发布 Markdown，获得分享链接。',
        description: '安装 fastmd 命令，登录并授权账号，再把本地 Markdown 文件发布成链接。适合终端里的 Agent、脚本和你自己。',
        cta: '复制安装命令',
        secondary: '查看交接示例',
        imageCaption: '示意：安装 → 登录 → 发布 report.md → 获得网页和 Markdown 原文链接。',
        steps: [
          { title: '安装 CLI', text: '安装脚本提供 macOS 和 Linux 目标。复制并在终端运行安装命令。', code: 'curl -fsSL https://fastmd.dev/install.sh | sh' },
          { title: '登录并确认账号', text: '运行 login，按浏览器提示使用 GitHub 账号完成授权，再用 whoami 检查账号。', code: 'fastmd login\nfastmd whoami' },
          { title: '发布本地文件', text: '将 report.md 的内容发布，终端会返回文档 ID 和链接。', code: 'fastmd push report.md' },
          { title: '读取或更新同一篇文档', text: '将 DOCUMENT_ID 换成真实 ID。update 会用文件内容完整替换文档。', code: 'fastmd get DOCUMENT_ID\nfastmd update DOCUMENT_ID report.md' }
        ],
        codeTitle: '安装、授权、发布',
        code: 'curl -fsSL https://fastmd.dev/install.sh | sh\n\nfastmd login\nfastmd whoami\nfastmd push report.md\n\nfastmd get DOCUMENT_ID\nfastmd update DOCUMENT_ID report.md',
        copyText: 'curl -fsSL https://fastmd.dev/install.sh | sh',
        codeCopyLabel: '复制安装命令',
        benefits: [
          { title: '直接发布已有文件', text: '把 Agent 生成的 .md 文件交给 fastmd push，输出就有了可分享的地址。' },
          { title: '接进已有脚本', text: '在你现有的终端任务中调用 CLI，让发布成为工作流程中的一步。' },
          { title: '保留链接继续更新', text: '保存文档 ID，下一次用 update 发布完整新内容，读者无需换地址。' }
        ],
        faq: [
          { q: '按钮会复制哪些内容？', a: '只复制安装命令。运行后还需要执行 fastmd login，完成 GitHub 账号授权，再发布文件。安装成功不代表已登录或已发布。' },
          { q: '支持哪些系统？', a: '当前安装脚本提供 macOS 和 Linux 的安装目标。请在终端运行，并按安装输出确认结果。' },
          { q: '可以把多个人的改动自动合并吗？', a: '不可以。update 完整替换文档，最后成功写入生效，没有版本历史。请先在自己的文件或代码仓库中整合内容。' }
        ]
      },
      api: {
        name: 'REST API',
        eyebrow: '把文档发布接进你的系统 · 当前免费',
        title: '为应用接入 Markdown 发布与更新。',
        description: '从你自己的 Agent、Bot 或应用发出 HTTP 请求。带上账号访问令牌，发布 Markdown，再把网页链接交给人，把原文交给后续任务。',
        cta: '复制发布请求',
        secondary: '查看状态示例',
        imageCaption: '示意：外部 Bot 发送 Markdown，FastMD 返回文档链接，读者打开网页查看。',
        steps: [
          { title: '准备账号访问令牌', text: '使用 GitHub 账号登录 FastMD，在控制台创建访问令牌，并在自己的环境中配置 FASTMD_API_TOKEN。请勿把令牌写入公开文档。' },
          { title: '发送发布请求', text: '向 POST /v1/push 提交 Markdown 内容，使用 Bearer Token 鉴权。', code: 'POST https://fastmd.dev/v1/push' },
          { title: '分发适合读者的地址', text: 'GET /:id 返回网页；GET /:id.md 返回 Markdown 原文。把 :id 换成发布返回的文档 ID。', code: 'https://fastmd.dev/:id\nhttps://fastmd.dev/:id.md' },
          { title: '用同一个 ID 更新', text: '向 PUT /v1/:id 提交完整新内容。更新保留 ID 与链接，最后成功写入生效。', code: 'PUT https://fastmd.dev/v1/:id' }
        ],
        codeTitle: '发布一篇 Markdown',
        code: 'curl https://fastmd.dev/v1/push \\\n  -H "Authorization: Bearer $FASTMD_API_TOKEN" \\\n  -H "Content-Type: application/json" \\\n  -d \'{"content":"# Report\\nReady for review."}\'',
        copyText: 'curl https://fastmd.dev/v1/push \\\n  -H "Authorization: Bearer $FASTMD_API_TOKEN" \\\n  -H "Content-Type: application/json" \\\n  -d \'{"content":"# Report\\nReady for review."}\'',
        codeCopyLabel: '复制发布请求',
        benefits: [
          { title: '适配你自己的工具', text: '使用 HTTP 请求发布，不必先安装 CLI 或让应用集成 MCP 客户端。' },
          { title: '给人和程序同一份内容', text: '网页用于阅读，.md 地址用于后续处理，内容来自同一篇文档。' },
          { title: '让外部 Bot 维护状态', text: '由你的系统决定何时运行，用同一个文档 ID 更新最新内容。' }
        ],
        faq: [
          { q: '发布需要账号吗？', a: '需要。发布和更新请求必须使用账号访问令牌；公开读取网页和 Markdown 原文无需登录。任何有链接的人都可以读取。' },
          { q: '内容有什么大小限制？', a: '单篇 Markdown 内容最多 1 MiB。HTTP 请求体另有限制；JSON 编码会增加请求体大小，请以开发文档中的限制和实际响应为准。' },
          { q: 'API 会保留更新历史吗？', a: '不会。PUT 更新完整替换原文，最后成功写入生效。需要历史记录或恢复能力时，请在自己的系统中保存副本。' }
        ]
      },
    },
    solutions: {
      report: {
        label: '报告交付',
        title: '给报告一个能打开的交付地址。',
        description: 'Agent 完成调研或整理后，发布一份 Markdown 报告。你和接收方打开网页阅读，后续任务继续读取原文。',
        primary: '通过 MCP 免费接入',
        secondary: '查看报告示例',
        imageCaption: '报告交付示意：Agent 整理内容，发布文档，人打开链接阅读。',
        context: '适合调研摘要、检查结果和任务报告。把结论、依据与下一步放在同一篇可阅读的文档里。',
        steps: [
          { title: '把任务交给 Agent', text: '你明确报告范围，完成 FastMD 账号授权。' },
          { title: '发布整理好的 Markdown', text: 'Agent 通过 MCP 创建文档，取得文档 ID，再打开网页或原文地址。' },
          { title: '阅读后继续推进', text: '人查看报告，后续 Agent 读取原文，在自己的任务中继续处理。' }
        ],
        note: '示例为模拟内容。任何有文档链接的人都可读取，无需登录。',
        example: 'report',
        method: 'mcp'
      },
      status: {
        label: 'Bot 状态页',
        title: 'Bot 更新内容，大家打开同一个地址。',
        description: '让外部 Bot 将任务进展、待处理项和检查时间写进文档。更新保留原来的链接，读者再次打开即可查看最新成功写入的内容。',
        primary: '通过 API 免费接入',
        secondary: '查看状态示例',
        imageCaption: '状态页示意：外部 Bot 负责运行与触发，FastMD 展示最后成功写入的状态。',
        context: '适合任务进展和公开检查摘要。你自己的系统负责采集与触发，FastMD 承载要分享的 Markdown。',
        steps: [
          { title: '先发布状态文档', text: '通过 API 创建文档，并在外部 Bot 中保存返回的 ID。' },
          { title: '由外部系统触发更新', text: 'Bot 汇总最新内容，向同一 ID 提交完整 Markdown。' },
          { title: '在原地址查看', text: '读者打开同一网页链接，Agent 可读取同一篇文档的 .md 原文。' }
        ],
        note: '示例为模拟内容。采集与定时更新由外部 Bot 负责；FastMD 展示最后成功写入的内容。',
        example: 'status',
        method: 'api'
      },
      handoff: {
        label: '任务交接',
        title: '把下一步需要的上下文，留在文档里。',
        description: '把已完成内容、待确认事项和下一步写成 Markdown。人通过网页理解进展，下一个 Agent 从原文接收任务上下文。',
        primary: '通过 CLI 免费接入',
        secondary: '查看交接示例',
        imageCaption: '任务交接示意：本地 Markdown 发布成链接，下一位人或 Agent 读取后接着做。',
        context: '适合一次任务结束后的交接。明确当前事实、外部文件位置与待确认项，让接收者知道从哪里开始。',
        steps: [
          { title: '整理一份交接文件', text: '写清已完成内容、尚未验证的内容，以及需要人决定的事项。' },
          { title: '从终端发布', text: '用 CLI 发布 Markdown，把返回的链接交给接收者。' },
          { title: '让后续任务读取原文', text: '下一位 Agent 读取 .md 地址，再按你的指示继续工作。' }
        ],
        note: '示例为模拟内容。文档不会自动触发任务或授予外部权限；FastMD 不提供评论、审批或实时共编。',
        example: 'handoff',
        method: 'cli'
      }
    },
    samples: {
      report: {
        title: '周报交付 · 发布前检查',
        summary: '模拟报告：整理已完成事项、待确认项和下一步。',
        createdAt: '2026-12-07',
        markdown: '# 周报交付：发布前检查\n\n> 模拟内容，仅用于展示文档阅读效果。\n\n本次任务整理了一个产品页面的发布前检查项。下表记录当前观察，不代表已经上线，也不包含真实客户数据。\n\n## 检查摘要\n\n| 项目 | 当前状态 | 下一步 |\n| --- | --- | --- |\n| 首页文案 | 已整理 | 人工核对表述 |\n| 接入说明 | 待验证 | 实际调用一次 |\n| 移动版面 | 待检查 | 打开窄屏页面 |\n\n## 交付说明\n\n- 本文记录本次检查范围与待办。\n- 接入是否可用，应以真实调用结果为准。\n- 发布决定由负责人在现有工作工具中确认。\n\n```text\n下一步：核对文案 → 验证接入 → 决定是否发布\n```\n\n后续任务可读取这份 Markdown 原文，补充验证结果后完整更新文档。'
      },
      status: {
        title: 'Bot 状态 · 内容整理任务',
        summary: '模拟状态页：外部 Bot 汇总进展并更新同一份文档。',
        createdAt: '2026-12-07',
        markdown: '# Bot 状态：内容整理任务\n\n> 模拟内容。以下状态和时间均为演示，不是实时监控结果。\n\n采集时间：2026-12-07 10:00（UTC+8）。外部 Bot 完成一轮检查后，将当前摘要写入这份文档。\n\n| 环节 | 状态 | 说明 |\n| --- | --- | --- |\n| 读取输入 | 完成 | 使用演示文件 |\n| 整理内容 | 完成 | 已生成摘要 |\n| 人工确认 | 待处理 | 等待核对措辞 |\n\n## 待处理\n\n- 负责人核对摘要是否准确。\n- 确认后，由外部任务提交完整新内容。\n- 如检查未运行，本页仍显示最后成功写入的状态。\n\n```text\n触发与采集：外部 Bot\n文档发布与阅读：FastMD\n```\n\n请结合采集时间判断信息是否仍然适用。更新保留原链接，不保留旧版本。'
      },
      handoff: {
        title: '任务交接 · 文档接入验证',
        summary: '模拟交接：把当前事实、未验证项和下一步留给接收者。',
        createdAt: '2026-12-07',
        markdown: '# 任务交接：文档接入验证\n\n> 模拟内容，不包含真实账号、令牌或外部系统权限。\n\n当前已整理接入步骤与一份示例 Markdown。安装、账号授权和实际发布还需要在接收者自己的环境中验证。\n\n## 当前交付\n\n- 接入方式：CLI。\n- 演示文件名：report.md。\n- 待确认：账号授权与实际发布结果。\n\n| 下一步 | 执行者 | 完成依据 |\n| --- | --- | --- |\n| 完成账号授权 | 人 | whoami 返回预期账号 |\n| 发布示例文件 | Agent 或人 | 获得文档链接 |\n| 核对内容 | 人 | 网页与原文一致 |\n\n```sh\nfastmd whoami\nfastmd push report.md\n```\n\n请先确认发布内容适合公开阅读，再执行命令。后续任务可读取本文原文继续推进，本文本身不会触发任务。'
      }
    }
  },
  en: {
    nav: {
      solutions: 'Use cases',
      connect: 'Connect',
      docs: 'Docs',
      dashboard: 'Dashboard',
      start: 'Start for free',
      examples: 'Examples',
      language: '中文'
    },
    home: {
      "eyebrow": "Publish, share, and hand off Markdown documents",
      "title": [
        "Online Markdown documents,",
        "where your AI Agent, AI bot, and you share content."
      ],
      "description": "FastMD provides online Markdown documents for your AI Agent, AI bot, and you. Publish and update through MCP, CLI, or API. People read web pages; agents retrieve the Markdown source. Updates keep the same link. Currently free to use.",
      "primary": "Connect FastMD for free",
      "secondary": "View a sample document",
      "imageCaption": "Your AI Agent or AI bot publishes Markdown through MCP, CLI, or API. People read the page; later tasks retrieve the source. Updates keep the same link.",
      "benefits": [
        {
          "title": "AI Agent report delivery",
          "text": "Your AI Agent publishes a Markdown report through MCP or CLI and hands people a readable link."
        },
        {
          "title": "AI bot status updates",
          "text": "Your external AI bot updates a status document through the API. Readers keep opening the same link."
        },
        {
          "title": "Document handoffs for people and agents",
          "text": "People read the page. A follow-up AI Agent retrieves the same Markdown source to continue the task."
        }
      ],
      "faq": [
        {
          "q": "Is FastMD free?",
          "a": "FastMD is currently free through MCP, CLI, and REST API. Third-party agents and models charge under their own service terms. Free does not mean unlimited: document content is limited to 1 MiB, and requests have a separate body limit."
        },
        {
          "q": "Who can read my documents?",
          "a": "Public reading requires no login. Anyone with the link can read a document. Publishing requires a GitHub account and authorization. noindex is a search indexing instruction, not access control. Keep secrets and private material out of public documents."
        },
        {
          "q": "Does the link stay the same after an update?",
          "a": "Yes. An update replaces the full content while preserving the ID and URL. The last successful write takes effect. FastMD has no version history; keep backups in your own system if you need them."
        },
        {
          "q": "What does collaboration mean here?",
          "a": "You authorize an agent or bot to publish and update. People read the page, and later tasks read the Markdown source. FastMD currently has no live coediting, comments, approvals, team permissions, or scheduled jobs. Your external tools run the automation."
        }
      ],
      "seoTitle": "Online Markdown documents connecting your AI Agent, AI bot, and you",
      "diagramTitle": "One document for your AI Agent, AI bot, and you",
      "sampleTitle": "See a Markdown document",
      "sampleIntro": "Switch between the web page and Markdown source, then try an update that keeps the link.",
      "sampleUpdate": "\n## AI bot status update\nThe delivery status was updated. Its document ID is still demo01.\n",
      "closingTitle": "Publish your next Markdown document"
    },
    methods: {
      mcp: {
        name: 'MCP',
        eyebrow: 'Document tools for your agent · Currently free',
        title: 'Publish and update Markdown from your agent.',
        description: 'Add FastMD to a compatible MCP client. Once you authorize your account, your agent can create, read, and update documents—and hand over a link.',
        cta: 'See free setup steps',
        secondary: 'View a sample report',
        imageCaption: 'Illustration: add the MCP endpoint, authorize access, then create a document. Copying an endpoint does not connect it.',
        steps: [
          { title: 'Choose a compatible client', text: 'Your client needs Streamable HTTP support with OAuth discovery + PKCE or Bearer Token authentication.' },
          { title: 'Add the FastMD endpoint', text: 'Enter this URL in your client’s remote MCP configuration.', code: 'https://fastmd.dev/mcp' },
          { title: 'Authorize your account', text: 'Follow the client’s flow to sign in with GitHub and authorize access. Bearer clients need an account access token.' },
          { title: 'Publish and check a document', text: 'Call create_document with test content, get the document ID, then open its web page or raw Markdown URL to check the content.' }
        ],
        codeTitle: 'Remote MCP endpoint',
        code: 'https://fastmd.dev/mcp',
        copyText: 'https://fastmd.dev/mcp',
        codeCopyLabel: 'Copy MCP endpoint',
        benefits: [
          { title: 'Deliver within the task', text: 'Your agent calls document tools from its existing workflow and returns a link you can open.' },
          { title: 'Keep the original URL', text: 'Later tasks can use update_document to replace the full content while readers keep the same link.' },
          { title: 'Read before carrying on', text: 'Use get_document to bring existing content into the next task’s context.' }
        ],
        faq: [
          { q: 'Which MCP tools are available?', a: 'create_document, update_document, get_document, list_documents, delete_document, and get_usage. get_usage returns account and document count information only; it does not show billing.' },
          { q: 'Am I connected after copying the endpoint?', a: 'No. Add it to a compatible client and authorize account access. A successful copy only puts the URL on your clipboard. Confirm the connection with an actual tool call.' },
          { q: 'Will MCP schedule updates for me?', a: 'No. FastMD provides document operations. Your agent, bot, or external system decides when to run them. Updates replace the full content, and the last successful write takes effect.' }
        ]
      },
      cli: {
        name: 'CLI',
        eyebrow: 'Publish Markdown from your terminal · Currently free',
        title: 'Publish Markdown from your terminal.',
        description: 'Install fastmd, sign in and authorize your account, then publish a local Markdown file. Use it yourself, in scripts, or with a terminal-based agent.',
        cta: 'Copy install command',
        secondary: 'View a sample handoff',
        imageCaption: 'Illustration: install → sign in → publish report.md → receive a web link and a Markdown source link.',
        steps: [
          { title: 'Install the CLI', text: 'The installer provides macOS and Linux targets. Copy the install command and run it in your terminal.', code: 'curl -fsSL https://fastmd.dev/install.sh | sh' },
          { title: 'Sign in and check your account', text: 'Run login, authorize your GitHub account in the browser, then use whoami to confirm the account.', code: 'fastmd login\nfastmd whoami' },
          { title: 'Publish your local file', text: 'Publish report.md. The terminal returns a document ID and links.', code: 'fastmd push report.md' },
          { title: 'Read or update the same document', text: 'Replace DOCUMENT_ID with the real ID. update replaces the entire document with your file’s content.', code: 'fastmd get DOCUMENT_ID\nfastmd update DOCUMENT_ID report.md' }
        ],
        codeTitle: 'Install, authorize, publish',
        code: 'curl -fsSL https://fastmd.dev/install.sh | sh\n\nfastmd login\nfastmd whoami\nfastmd push report.md\n\nfastmd get DOCUMENT_ID\nfastmd update DOCUMENT_ID report.md',
        copyText: 'curl -fsSL https://fastmd.dev/install.sh | sh',
        codeCopyLabel: 'Copy install command',
        benefits: [
          { title: 'Publish the file you already have', text: 'Pass an agent’s .md output to fastmd push and get an address you can share.' },
          { title: 'Fit your existing scripts', text: 'Call the CLI from your terminal workflow to make publishing one step in the task.' },
          { title: 'Update without changing the link', text: 'Save the document ID and use update to replace the full content at the same URL.' }
        ],
        faq: [
          { q: 'What does the button copy?', a: 'Only the install command. After running it, use fastmd login to authorize your GitHub account, then publish your file. Installing does not mean you are signed in or have published anything.' },
          { q: 'Which systems are supported?', a: 'The current install script provides targets for macOS and Linux. Run it in your terminal and check the installation output.' },
          { q: 'Can it merge changes from several people?', a: 'No. update replaces the full document, and the last successful write takes effect. There is no version history. Combine changes in your own files or repository first.' }
        ]
      },
      api: {
        name: 'REST API',
        eyebrow: 'Document publishing for your own systems · Currently free',
        title: 'Add Markdown publishing to your application.',
        description: 'Publish Markdown from your agent, bot, or application with an HTTP request and an account access token. Give people the web page and give the next task the source.',
        cta: 'Copy publish request',
        secondary: 'View a sample status page',
        imageCaption: 'Illustration: an external bot sends Markdown, FastMD returns document links, and a reader opens the web page.',
        steps: [
          { title: 'Prepare an account access token', text: 'Sign in with GitHub and view your account’s fixed access token. Keep it private and out of public documents.' },
          { title: 'Send a publish request', text: 'POST Markdown content to /v1/push using Bearer Token authentication.', code: 'POST https://fastmd.dev/v1/push' },
          { title: 'Share the right format', text: 'GET /:id returns the web page. GET /:id.md returns raw Markdown. Replace :id with the returned document ID.', code: 'https://fastmd.dev/:id\nhttps://fastmd.dev/:id.md' },
          { title: 'Update the same ID', text: 'PUT the full new content to /v1/:id. The ID and URL stay the same; the last successful write takes effect.', code: 'PUT https://fastmd.dev/v1/:id' }
        ],
        codeTitle: 'Publish a Markdown document',
        code: 'curl https://fastmd.dev/v1/push \\\n  -H "Authorization: Bearer $FASTMD_API_TOKEN" \\\n  -H "Content-Type: application/json" \\\n  -d \'{"content":"# Report\\nReady for review."}\'',
        copyText: 'curl https://fastmd.dev/v1/push \\\n  -H "Authorization: Bearer $FASTMD_API_TOKEN" \\\n  -H "Content-Type: application/json" \\\n  -d \'{"content":"# Report\\nReady for review."}\'',
        codeCopyLabel: 'Copy publish request',
        benefits: [
          { title: 'Use your own tools', text: 'Publish with HTTP requests without installing the CLI or adding an MCP client to your application.' },
          { title: 'One source for people and programs', text: 'Readers get a web page. Follow-up tasks get a .md URL. Both come from the same document.' },
          { title: 'Let your bot maintain the status', text: 'Your system decides when to run and updates the latest content using the same document ID.' }
        ],
        faq: [
          { q: 'Do I need an account to publish?', a: 'Yes. Publishing and updating require an account access token. Reading public web pages and raw Markdown needs no login. Anyone with a link can read them.' },
          { q: 'How large can a document be?', a: 'Markdown content is limited to 1 MiB per document. HTTP requests have a separate body limit, and JSON encoding adds to their size. Check the developer docs and actual API responses for request limits.' },
          { q: 'Does the API keep older versions?', a: 'No. PUT replaces the full content, and the last successful write takes effect. Store copies in your own system if you need history or recovery.' }
        ]
      },
    },
    solutions: {
      report: {
        label: 'Report delivery',
        title: 'Give the report a link people can open.',
        description: 'After an agent finishes its research or summary, publish a Markdown report. People read the web page, and follow-up tasks read the source.',
        primary: 'Connect with MCP for free',
        secondary: 'View a sample report',
        imageCaption: 'Report illustration: an agent prepares the content, publishes a document, and shares the link with a reader.',
        context: 'For research summaries, check results, and task reports. Put the conclusion, evidence, and next step in one readable document.',
        steps: [
          { title: 'Set the task and authorize access', text: 'You define the report’s scope and authorize the FastMD account connection.' },
          { title: 'Publish the prepared Markdown', text: 'The agent creates a document through MCP, gets its ID, then opens the web page or raw Markdown URL.' },
          { title: 'Read it and move the work forward', text: 'People review the report. A later agent reads the source and continues in its own task.' }
        ],
        note: 'The sample is illustrative. Anyone with the document link can read it without signing in.',
        example: 'report',
        method: 'mcp'
      },
      status: {
        label: 'Bot status page',
        title: 'Your bot updates. Everyone keeps the link.',
        description: 'Have an external bot write progress, open items, and check times to a document. Updates keep the URL, so readers can reopen it for the latest successful write.',
        primary: 'Connect with the API for free',
        secondary: 'View a sample status page',
        imageCaption: 'Status illustration: an external bot runs the checks; FastMD displays the last successfully written status.',
        context: 'For task progress and public check summaries. Your own system collects the data and triggers updates; FastMD serves the Markdown you want to share.',
        steps: [
          { title: 'Create the status document', text: 'Publish through the API and save the returned document ID in your external bot.' },
          { title: 'Trigger updates in your own system', text: 'The bot compiles the latest information and sends the full Markdown to the same ID.' },
          { title: 'Read at the original address', text: 'People open the same web link. Agents can read the same document through its .md URL.' }
        ],
        note: 'The sample is illustrative. An external bot handles collection and scheduled updates. FastMD displays the last successfully written content.',
        example: 'status',
        method: 'api'
      },
      handoff: {
        label: 'Task handoff',
        title: 'Leave the next task the context it needs.',
        description: 'Write down completed work, open questions, and next steps in Markdown. People understand the progress on the web; the next agent reads the source for context.',
        primary: 'Connect with the CLI for free',
        secondary: 'View a sample handoff',
        imageCaption: 'Handoff illustration: publish a local Markdown file, then let the next person or agent read it and continue.',
        context: 'For handing over a finished task. State the current facts, external file locations, and open questions so the next reader knows where to start.',
        steps: [
          { title: 'Prepare a handoff file', text: 'Record what is done, what remains unverified, and which decisions need a person.' },
          { title: 'Publish from the terminal', text: 'Use the CLI to publish the Markdown and share the returned link with the recipient.' },
          { title: 'Let the next task read the source', text: 'The next agent reads the .md URL, then continues under your instructions.' }
        ],
        note: 'The sample is illustrative. A document does not trigger tasks or grant external permissions. FastMD has no comments, approvals, or live coediting.',
        example: 'handoff',
        method: 'cli'
      }
    },
    samples: {
      report: {
        title: 'Weekly report · Pre-release checks',
        summary: 'Sample report: completed work, open questions, and the next step.',
        createdAt: '2026-12-07',
        markdown: '# Weekly report: pre-release checks\n\n> Illustrative content for the document preview. This is not a real customer report.\n\nThis task gathered the checks needed before releasing a product page. The table records the current observations. It does not claim that the page is live, that an integration works, or that a customer outcome has been measured.\n\n## Check summary\n\n| Item | Current state | Next step |\n| --- | --- | --- |\n| Home page copy | Prepared | Have a person check the wording |\n| Setup instructions | Unverified | Make an actual tool call |\n| Mobile layout | Unchecked | Open a narrow viewport |\n\n## Delivery notes\n\n- Keep the scope and open items with the report.\n- Confirm integrations through real calls.\n- Record the release decision in the team’s existing work tool.\n\n```text\nCheck wording → verify setup → decide whether to release\n```\n\nA follow-up task can read this Markdown source and replace the full document after adding the verification results.'
      },
      status: {
        title: 'Bot status · Content preparation',
        summary: 'Sample status page: an external bot updates one document with current progress.',
        createdAt: '2026-12-07',
        markdown: '# Bot status: content preparation\n\n> Illustrative content. All states and times below are examples, not live monitoring results.\n\nCollection time: 2026-12-07 10:00 (UTC+8). An external bot completed a check and wrote this summary to the document. FastMD displays the content it received; it does not run the checks or decide when they should happen.\n\n| Stage | State | Note |\n| --- | --- | --- |\n| Read input | Complete | Used a sample file |\n| Prepare content | Complete | Summary is ready |\n| Human check | Open | Wording needs confirmation |\n\n## Open items\n\n- A person checks the summary for accuracy.\n- The external task sends the full updated content after confirmation.\n- If no new check runs, this page keeps the last successfully written state.\n\n```text\nTriggers and collection: external bot\nDocument publishing and reading: FastMD\n```\n\nUse the collection time to judge whether the information is still relevant. Updates keep the link and do not preserve older versions.'
      },
      handoff: {
        title: 'Task handoff · Verify document setup',
        summary: 'Sample handoff: current facts, unverified work, and a starting point for the next task.',
        createdAt: '2026-12-07',
        markdown: '# Task handoff: verify document setup\n\n> Illustrative content. No real account, token, or external system permission is included.\n\nThe setup instructions and a sample Markdown file are prepared. Installation, account authorization, and an actual publish still need verification in the recipient’s environment. Treat the commands below as the next steps to check, rather than evidence of work already completed.\n\n## Current handoff\n\n- Connection method: CLI.\n- Sample file name: report.md.\n- Open question: does authorization and publishing work in the target environment?\n\n| Next step | Owner | Evidence |\n| --- | --- | --- |\n| Authorize account | Person | whoami shows the expected account |\n| Publish sample | Agent or person | A document link is returned |\n| Check content | Person | Web page and source match |\n\n```sh\nfastmd whoami\nfastmd push report.md\n```\n\nConfirm that the file is suitable for public reading before publishing. A later task can read this source and continue. The document itself does not trigger that task.'
      }
    }
  }
};
