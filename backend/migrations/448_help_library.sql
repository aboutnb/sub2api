-- Translations use independent draft and publication histories. The reader
-- only offers them while the matching base article is also published.
WITH seeds(slug, category, title, summary, body, selectors) AS (
VALUES
('guides/keys', 'guide', '密钥管理与智能路由', $h$创建、查看、轮换和排查分组。$h$, $h$## 创建并保存
打开 [API 密钥](/keys)，为每个应用单独命名。选择有目标模型的分组，按需设置额度、到期时间和 IP 规则。先确认应用实际的出口 IP，再启用白名单。

创建后立即复制完整值。默认关闭弹窗后不再提供明文。需要再次查看时，在此弹窗勾选「以后可查看」并按提示用登录密码或两步验证码验证。成功后可从列表的眼睛图标重新验证查看。没有启用且已丢失，请轮换，不要把列表中的星号当成密钥。

## 轮换与路由
轮换会使原值失效。提前列出所有引用位置，更新环境变量、客户端及部署配置，重启后用一条短消息验证。不要在截图、URL、工单或仓库中保存密钥。

普通密钥使用其绑定分组。智能路由从允许的候选分组中按模型和能力选路，不保证所有分组都提供同一模型。站内创作专用密钥由系统管理，不能当通用密钥使用。$h$, '{}'::jsonb),
('en/guides/keys', 'guide', 'Keys and routing', $h$Create, reveal and rotate a key.$h$, $h$## Save a new key
In [API keys](/keys), create a separate key per application. Choose a group that serves your model. Set a budget, expiry and IP rules if needed. Check your application's outbound IP before allowing specific addresses.

Copy the value immediately. By default it cannot be viewed after closing the dialog. To enable later access, opt in **after creation** and complete the password or two-factor check shown. Use the eye icon and verify again to reveal a saved key.

## Rotate and route
A masked prefix is not a credential. Rotate a lost key if reveal was not enabled. Rotation invalidates the old value: update each client and environment, restart and test. Keep credentials out of URLs, screenshots and support messages.

A fixed key uses its group. Smart routing selects eligible groups for the requested model and capability. Studio-managed keys are not general API keys.$h$, '{}'::jsonb),
('guides/models', 'guide', '分组、模型与协议', $h$根据客户端选择兼容的端点。$h$, $h$## 先选分组，再选模型
在 [密钥页](/keys) 点击书本图标，核对教程顶部的分组。模型 ID 请从此分组复制，不要使用展示别名。若只有 YOUR_MODEL_ID，请先重试模型列表，检查分组是否启用及授权；不要直接发送占位符。

## 选择地址
- OpenAI 兼容 SDK 通常以网关根地址加 /v1 为 Base URL。Chat Completions 与 Responses 的请求结构不同，不能只替换路径。
- Claude Code 使用 Messages。按教程填写根地址；仅限 Claude Code 的组不要用于其他客户端。
- Gemini 原生协议按所选渠道配置，勿重复追加 /v1 或 /v1beta。

可在 [API 调用](/help/api) 选择模型和可用协议验证。成功列出模型不代表推理成功。$h$, '{}'::jsonb),
('en/guides/models', 'guide', 'Groups and protocols', $h$Match an endpoint to your client.$h$, $h$## Choose a group first
Open the book icon in [API keys](/keys) and check the group. Use an actual model ID from its list, not a display label. If only YOUR_MODEL_ID appears, retry discovery and check access before sending.

## Select the endpoint
- OpenAI-compatible SDKs usually take the gateway root plus /v1. Responses and Chat Completions have different payloads.
- Claude Code uses Messages. Copy the root URL shown in the tutorial. Claude Code-only groups are not for other clients.
- For native Gemini, follow the generated endpoint. Do not append /v1 or /v1beta twice.

Test the model and protocol in [API integration](/help/api). Listing models does not verify inference.$h$, '{}'::jsonb),
('guides/plaza', 'guide', '模型广场', $h$查找模型、倍率和生效时段。$h$, $h$## 选择模型
在 [模型广场](/model-plaza) 搜索名称，按平台、分组或倍率筛选，复制准确 ID。查看计价单位，区分每百万 Token、每次和其他单位。未定价不代表免费。

## 核对价格
比较同一分组和时段。折后列已计入所示倍率，不要再乘一次。核对峰谷时间、时区和上下文档位。广场展示供比较；实际结算请核对使用记录，有疑问请保留请求 ID。$h$, '{}'::jsonb),
('en/guides/plaza', 'guide', 'Model plaza', $h$Read units, rates and time windows.$h$, $h$## Find a model
Search the [model plaza](/model-plaza) by name and filter by platform, group or rate. Copy the exact ID. Check whether a price is per million tokens, per request or another unit. Unpriced does not mean free.

## Compare prices
Use the same group, context tier and time window. Check the time zone. The discounted column already includes the displayed multiplier. Compare with the usage record for the actual charge and keep the request ID for questions.$h$, '{}'::jsonb),
('guides/usage', 'guide', '用量与计费', $h$读懂首字、TPS、缓存和费用。$h$, $h$## 定位一笔请求
进入 [使用记录](/usage)，缩小时间范围，按密钥和模型筛选。核对请求时间、分组、计费单位和实扣。模型映射时请求名称与实际转发名称可能不同。

## Token 与性能
- 输入、输出、缓存读取与写入分项核对；5 分钟、1 小时、12 小时是不同缓存档位，是否提供取决于模型。比较缓存时保持模型和提示前缀一致。
- 首字反映开始收到输出的等待时间；输出 TPS 反映生成速度，不等于总耗时。未采集不代表零。
- 若上游已经处理请求，中断、超时或拒答也可能有用量。先查记录再重试，避免重复提交。$h$, '{}'::jsonb),
('en/guides/usage', 'guide', 'Usage and charges', $h$Read latency, throughput, cache and costs.$h$, $h$## Locate a request
In [Usage](/usage), narrow the time range and filter by key and model. Check the group, units and actual charge. A mapped upstream model can differ from the requested name.

## Tokens and timing
Check input, output, cache reads and writes separately. Cache durations such as 5m, 1h and 12h depend on the model. Keep the model and prompt prefix stable when comparing reuse.

First-token latency measures the wait for output; output TPS measures generation speed. Missing metrics are not zero. A stopped request, timeout or refusal may still have upstream usage. Check before retrying.$h$, '{}'::jsonb),
('guides/channels', 'guide', '可用渠道', $h$确认当前账户可以使用的分组。$h$, $h$## 查找渠道
打开 [可用渠道](/available-channels)，核对渠道、分组和模型。按应用所需协议选择分组，再到密钥页绑定。不要仅按模型名称判断兼容性。

## 找不到分组
检查账户权限、订阅有效期和分组状态。变更后刷新密钥页，再从对应密钥进入教程。$h$, '{}'::jsonb),
('en/guides/channels', 'guide', 'Available channels', $h$Check group eligibility.$h$, $h$## Choose a channel
Open [Available channels](/available-channels). Compare the group and model with your client's protocol before binding a key.

## Missing group
Check account access, subscription expiry and group status. Refresh the key list and reopen the tutorial from the relevant key.$h$, '{}'::jsonb),
('guides/monitor', 'guide', '渠道状态', $h$判断异常范围和恢复时机。$h$, $h$## 读取状态
在 [渠道状态](/monitor) 选择目标渠道，先看统计时间与样本，再对照可用性和延迟。样本不足不能判定为故障；渠道健康也不代表某把密钥一定有权限。

## 遇到波动
记录时间、模型和请求 ID。429 按 Retry-After 等待；连续 5xx 时降低并发并稍后重试。切换分组前确认协议和费用。$h$, '{}'::jsonb),
('en/guides/monitor', 'guide', 'Channel health', $h$Distinguish an outage from a key issue.$h$, $h$## Check the time window
On [Channel health](/monitor), compare recent samples, availability and latency. Too few samples do not prove an outage. A healthy channel does not guarantee key access.

## During disruption
Record time, model and request ID. Respect Retry-After for 429. Reduce concurrency and back off for repeated 5xx. Check protocol and cost before switching groups.$h$, '{}'::jsonb),
('guides/sdk', 'guide', 'API 开发示例', $h$cURL、Python 同步与 Node.js 流式调用。$h$, $h$## 准备环境
适用于支持 Chat Completions 的分组。先在本机环境设置 BASE_URL（网关根地址，末尾不带 / 或 /v1）、API_KEY（自己的完整密钥）与 MODEL（可用的文本模型 ID）。不要把密钥写进前端或提交到代码仓库。Python 使用 pip install openai，Node.js 使用 npm install openai。下面任选一种执行，每次都可能计费。

### cURL
```sh
curl -sS "$BASE_URL/v1/chat/completions" \
  -H "Authorization: Bearer $API_KEY" -H "Content-Type: application/json" \
  -d "{\"model\":\"$MODEL\",\"messages\":[{\"role\":\"user\",\"content\":\"hi\"}],\"stream\":false}"
```

### Python · openai
```python
import os
from openai import OpenAI
client = OpenAI(base_url=os.environ["BASE_URL"].rstrip("/") + "/v1",
                api_key=os.environ["API_KEY"], max_retries=0)
reply = client.chat.completions.create(model=os.environ["MODEL"],
    messages=[{"role": "user", "content": "hi"}], stream=False)
print(reply.choices[0].message.content)
```

### Node.js · openai (.mjs)
```js
import OpenAI from "openai"
const { BASE_URL, API_KEY, MODEL } = process.env
const client = new OpenAI({ baseURL: BASE_URL.replace(/\/+$/, "") + "/v1", apiKey: API_KEY, maxRetries: 0 })
const stream = await client.chat.completions.create({
  model: MODEL, messages: [{ role: "user", content: "hi" }], stream: true
})
for await (const chunk of stream) process.stdout.write(chunk.choices[0]?.delta?.content ?? "")
```

## 流式与同步
同步等待完整回复；流式逐块读取 delta，空块不代表出错。原始流式请求将 stream 设为 true，并给 curl 加 -N。断线后先核对用量，不要盲目重发。$h$, '{}'::jsonb),
('en/guides/sdk', 'guide', 'API examples', $h$cURL, synchronous Python and streaming Node.js.$h$, $h$## Set up
Use a group with Chat Completions. Set BASE_URL (gateway root without trailing slash or /v1), API_KEY (your full key) and MODEL (available text model ID) locally. Never ship keys in frontend bundles. Install with pip install openai or npm install openai. Choose one example; each call can incur charges.

### cURL
```sh
curl -sS "$BASE_URL/v1/chat/completions" \
  -H "Authorization: Bearer $API_KEY" -H "Content-Type: application/json" \
  -d "{\"model\":\"$MODEL\",\"messages\":[{\"role\":\"user\",\"content\":\"hi\"}],\"stream\":false}"
```

### Python · openai
```python
import os
from openai import OpenAI
client = OpenAI(base_url=os.environ["BASE_URL"].rstrip("/") + "/v1",
                api_key=os.environ["API_KEY"], max_retries=0)
reply = client.chat.completions.create(model=os.environ["MODEL"],
    messages=[{"role": "user", "content": "hi"}], stream=False)
print(reply.choices[0].message.content)
```

### Node.js · openai (.mjs)
```js
import OpenAI from "openai"
const { BASE_URL, API_KEY, MODEL } = process.env
const client = new OpenAI({ baseURL: BASE_URL.replace(/\/+$/, "") + "/v1", apiKey: API_KEY, maxRetries: 0 })
const stream = await client.chat.completions.create({
  model: MODEL, messages: [{ role: "user", content: "hi" }], stream: true
})
for await (const chunk of stream) process.stdout.write(chunk.choices[0]?.delta?.content ?? "")
```

## Streaming versus synchronous
Synchronous calls return a complete reply. Streamed deltas may be empty. For raw streaming set stream to true and add -N to curl. Check usage before repeating interrupted calls.$h$, '{}'::jsonb),
('guides/studio', 'guide', 'AI 绘图', $h$生成第一张图，处理预览失败。$h$, $h$## 生成与编辑
打开 [AI 绘图](/image-studio)，先确认可用分组和模型，再填写画面主体、风格和比例。首次只生成一张。编辑模式需选择支持编辑的模型并添加参考图。

## 已生成但看不到图片
先检查任务状态，在原任务中重试读取或下载，不要重复点击生成。遇到来源限制、链接过期或 404，保留任务 ID 与时间；旧链接失效不代表任务未执行。及时将原图下载至本地。$h$, '{}'::jsonb),
('en/guides/studio', 'guide', 'Image studio', $h$Generate an image and troubleshoot previews.$h$, $h$## Create and edit
Open [Image studio](/image-studio). Choose an available group and model, describe your subject and style, and start with one image. For edits use an edit-capable model and add a reference image.

## Missing preview
Check the existing task and retry downloading before submitting again. Save the task ID and time for blocked or expired links. A missing image does not mean generation failed. Download originals promptly.$h$, '{}'::jsonb),
('guides/canvas', 'guide', '无限画布', $h$使用智能路由、参考图与资产。$h$, $h$## 开始创作
打开 [无限画布](/infinite-canvas)，在创作区选择可用分组与模型。站内模式使用系统管理的专用密钥，不要复制列表里的脱敏值。模型变更后重新进入，若列表为空先确认分组是否开放相应能力。

## 管理作品
生成后点击图片查看原图。「加入参考」用于下一次创作，「加入资产」用于归档。预览图正常不代表原图仍可下载。清理浏览器数据或更换设备前，请下载所需作品并备份本地项目。$h$, '{}'::jsonb),
('en/guides/canvas', 'guide', 'Infinite canvas', $h$Routes, reference images and assets.$h$, $h$## Start a project
Open [Infinite canvas](/infinite-canvas) and pick an available group and model. The embedded workspace uses a managed key. Do not paste a masked value. Reopen after access changes; if no models appear, check the group's capabilities.

## Keep your work
Open an image for the original. Add it as a reference for another generation or save it to assets for reuse. Thumbnails can outlive the original URL. Download originals and back up local projects before clearing browser storage or changing devices.$h$, '{}'::jsonb),
('guides/batch', 'guide', '批量生图', $h$提交、跟踪与下载批次。$h$, $h$## 提交批次
使用已启用批量生图的 Gemini 分组密钥进入 [批量生图](/batch-image)。选模型，检查提示词、参考图和每项输出数量。先用小批次确认预估金额及冻结金额，再提交。

## 跟踪结果
保存批次 ID，刷新原批次查看各项状态。完成后下载成功项，单独核对失败项。API 使用 POST /v1/images/batches 创建，GET /v1/images/batches/{id}/items 查明细，GET /v1/images/batches/{id}/download 下载。取消后检查终态与实际结算。$h$, '{}'::jsonb),
('en/guides/batch', 'guide', 'Batch images', $h$Submit, monitor and download a batch.$h$, $h$## Submit
Use an active key in a batch-enabled Gemini group. In [Batch images](/batch-image), check model, prompts, references, output counts and estimated hold. Start small.

## Collect the results
Keep the batch ID and refresh the existing job. Download successful items and review failures separately. Create with POST /v1/images/batches, inspect GET /v1/images/batches/{id}/items and download via GET /v1/images/batches/{id}/download. After cancellation check final status and settlement.$h$, '{}'::jsonb),
('guides/purchase', 'guide', '在线充值与订单', $h$核对实付、赠金及到账状态。$h$, $h$## 支付前
进入 [在线充值](/purchase)，核对所选方式、金额范围、优惠、手续费、预计到账和赠金。以确认页面为准。不要将站内余额的显示符号当作外币汇率。

## 支付后
在 [我的订单](/orders) 查原单。支付成功但未到账，先刷新原订单，核对支付时间、实付和订单号；不要反复付款。提交问题只提供订单号和脱敏凭证。$h$, '{}'::jsonb),
('en/guides/purchase', 'guide', 'Top-ups and orders', $h$Check payments, bonuses and credit.$h$, $h$## Before paying
In [Top up](/purchase), check the payment method, amount range, discount, fee, expected credit and bonus. The balance symbol is not an exchange-rate quote.

## After payment
Find the original order in [Orders](/orders). If payment succeeded but credit is missing, refresh the order and compare time and amount. Do not pay again. Supply the order ID and redacted receipt for support.$h$, '{}'::jsonb),
('guides/subscriptions', 'guide', '订阅与额度', $h$核对分组、周期和重置时间。$h$, $h$## 查看可用额度
打开 [我的订阅](/subscriptions)，确认生效分组、有效期、各周期用量及下次重置时间。与密钥绑定的分组不一致时，不能仅凭订阅余额判断请求是否可用。

## 受限时
同时检查密钥限额、并发和订阅窗口。等待对应窗口重置后再试，避免连续重发。$h$, '{}'::jsonb),
('en/guides/subscriptions', 'guide', 'Subscriptions', $h$Check quotas, groups and renewal windows.$h$, $h$## Review access
In [Subscriptions](/subscriptions), check the active group, expiry, usage windows and reset times. Compare the subscribed group with the key's actual group.

## When limited
Review the key limit, concurrency and subscription windows separately. Wait for the indicated reset instead of repeatedly retrying.$h$, '{}'::jsonb),
('guides/redeem', 'guide', '兑换码', $h$使用兑换中心并核对入账。$h$, $h$## 兑换
在 [兑换中心](/redeem) 确认当前登录账号，完整粘贴兑换码并提交一次。根据兑换类型核对余额、订阅或其他权益。

## 失败处理
检查空格、使用状态和有效期。若提交时断网，先查兑换记录。不要公开兑换码或完整截图。$h$, '{}'::jsonb),
('en/guides/redeem', 'guide', 'Redeem a code', $h$Apply a code and verify its benefit.$h$, $h$## Redeem
Confirm your account in [Redeem](/redeem). Paste the full code once. Check the relevant balance, subscription or benefit.

## If it fails
Check whitespace, expiry and prior use. If the connection drops, check redemption history first. Do not publish a code or unredacted screenshot.$h$, '{}'::jsonb),
('guides/checkin', 'guide', '每日签到', $h$普通签到与运气签到共享每日机会。$h$, $h$## 选择签到方式
从顶部签到入口查看今日规则。普通签到按当前规则发放；选择运气签到前请看清奖励范围，结果可能为负。两种方式共享每日机会。

## 确认结果
以已签到状态和记录为准。若已在其他入口完成，不能重复领取。$h$, '{}'::jsonb),
('en/guides/checkin', 'guide', 'Daily check-in', $h$Standard and lucky modes share a daily chance.$h$, $h$## Choose one mode
Use the header check-in entry and read today's rules. Check the range before choosing lucky mode: the result can be negative. Both modes share the daily chance.

## Verify
Check the completion status and history. Completing check-in elsewhere does not grant a second reward.$h$, '{}'::jsonb),
('guides/lottery', 'guide', '充值抽奖', $h$单笔与累计门槛、次数和中奖记录。$h$, $h$## 如何获得次数
打开 [抽奖啦](/lottery)，查看当前奖池是单笔还是累计、所需金额和每次消耗。单笔按单次合格金额判断；累计按奖池规则累积。普通在线充值以券后实付本金为准，手续费和额外赠金不计入。管理员正向加款按本金、符合条件的余额兑换码按实际入账计算。

## 抽奖与核对
点击转盘中央按钮，等待结果。奖项显示面积不代表概率。遇到断网先查剩余次数与中奖记录，确认后再操作。$h$, '{}'::jsonb),
('en/guides/lottery', 'guide', 'Recharge lottery', $h$Thresholds, chances and prize history.$h$, $h$## Earn chances
In [Lottery](/lottery), check whether the pool evaluates one payment or accumulated credit and how many chances each spin costs. Eligible online top-ups count net principal after coupons, not fees or bonuses. Qualifying positive administrator credits use principal; eligible balance codes use the credited amount.

## Spin
Press the center button and wait. Sector area is not a probability statement. Check remaining chances and prize history before retrying after a disconnect.$h$, '{}'::jsonb),
('guides/affiliate', 'guide', '邀请好友', $h$获取邀请链接并查看进度。$h$, $h$## 分享邀请
在 [邀请好友](/affiliate) 复制自己的邀请链接。分享前阅读当前有效条件和结算规则，不要附带个人密钥、登录链接或验证码。

## 进度核对
查看邀请记录与奖励状态。注册成功不一定代表已满足奖励条件。未结算时先核对有效时间和待结算记录。$h$, '{}'::jsonb),
('en/guides/affiliate', 'guide', 'Invitations', $h$Share an invitation and track rewards.$h$, $h$## Share
In [Invitations](/affiliate), copy your referral link and check eligibility and settlement rules. Never include personal credentials or verification codes.

## Track
Check invitation and reward status. Registration alone may not qualify. Review pending settlement and eligibility dates before reporting a missing reward.$h$, '{}'::jsonb),
('guides/qq', 'guide', 'QQ 群服务', $h$绑定账号、查看指令与站内同步。$h$, $h$## 绑定
在已接入的群中 @机器人 发送「帮助」，以该群启用的指令为准。按提示使用「绑定 绑定码」，只在本站完成验证。不要在群内发送密码、验证码或 API Key。

## 查询
绑定后可按菜单使用「我的余额」「今日用量」。签到、抽奖等指令受站点和群配置限制，使用同一账号的站内记录与次数，不会重复发放。若没有响应，请确认已 @ 正确机器人并检查群内帮助。$h$, '{}'::jsonb),
('en/guides/qq', 'guide', 'QQ community', $h$Bind your account and check supported commands.$h$, $h$## Bind
Mention the bot and send 帮助 in a connected group. Follow its instructions for 绑定 followed by a binding code. Complete verification on the site. Never share passwords, login codes or API keys in a group.

## Check status
If enabled, 我的余额 checks balance and 今日用量 checks today's usage. Check-in and lottery commands share the website's records and allowances. Availability depends on group settings.$h$, '{}'::jsonb),
('guides/transfer', 'guide', '群成员转账', $h$核对收款方并在站内确认。$h$, $h$## 发起
在 [群成员转账](/qq-community/transfer) 核对已绑定账号、可用余额、收款人和金额。群指令申请请按机器人帮助操作，避免在公开群聊披露个人信息。

## 确认
只确认自己发起的申请，核对收款人和最终扣减额。超时或页面关闭后先查记录，不要重复提交。$h$, '{}'::jsonb),
('en/guides/transfer', 'guide', 'Group transfers', $h$Review the recipient before confirming.$h$, $h$## Start
In [Member transfer](/qq-community/transfer), verify your linked account, available balance, recipient and amount. Follow the bot's help for enabled group commands. Avoid sharing personal details publicly.

## Confirm
Only approve requests you initiated. Verify recipient and total deduction. Check transfer history after a timeout before submitting again.$h$, '{}'::jsonb),
('guides/tickets', 'guide', '提交工单', $h$提供可复现、已脱敏的诊断信息。$h$, $h$## 提交前
先按 [常见问题](/help/faq) 缩小范围。记录时间和时区、客户端版本、分组、请求模型、状态码、是否流式及请求 ID。图片任务附任务号，支付问题附订单号。

## 跟进
在 [我的工单](/tickets) 写明预期、实际结果和最少复现步骤。遮挡完整密钥、Cookie、验证码、私人提示词和付款隐私。补充信息请回复原工单。$h$, '{}'::jsonb),
('en/guides/tickets', 'guide', 'Support tickets', $h$Provide reproducible, redacted details.$h$, $h$## Before submitting
Use the [FAQ](/help/faq). Record time zone, timestamp, client version, group, model, status, stream mode and request ID. Include task or order ID if relevant.

## Follow up
In [Tickets](/tickets), describe expected and observed results with minimal reproduction steps. Remove keys, cookies, verification codes, private prompts and payment details. Reply to the same ticket with updates.$h$, '{}'::jsonb),
('quick-start', 'quick-start', '快速开始', $h$从创建密钥到确认第一笔请求。$h$, $h$## 准备密钥
打开 [API 密钥](/keys) 选择分组并创建密钥。仅在创建、轮换或验证查看后的弹窗中使用「使用密钥」生成真实配置。请立即保存；如需再次查看，在弹窗内启用「以后可查看」并完成验证。未启用且已遗失请轮换。

## 选择客户端
点击密钥旁的书本图标，核对分组、客户端、操作系统和模型。教程只生成占位配置，把 YOUR_API_KEY 和 YOUR_MODEL_ID 替换为自己的完整密钥和当前可用的模型 ID。不要同时保存两套配置。

## 验证
重新打开客户端，发送一句简短消息，核对回复和使用记录。列出模型不代表推理成功，请求可能计费。失败时先查 [常见问题](/help/faq)。$h$, '{}'::jsonb),
('en/quick-start', 'quick-start', 'Quick start', $h$From a new key to a verified request.$h$, $h$## Prepare a key
Create a key in [API keys](/keys) for the intended group. Copy it immediately. Use key is available in the creation, rotation or verified reveal dialog. Enable later viewing there if needed. If you lose a non-revealable key, rotate it.

## Choose your client
Open the book icon beside the key. Check group, client, OS and model. Replace YOUR_API_KEY and YOUR_MODEL_ID with your own credential and an available ID. Keep only one configuration.

## Verify
Restart your client and send a short message. Check the reply and usage. Listing models alone is not proof of inference. Requests may cost credit. See the [FAQ](/help/faq).$h$, '{}'::jsonb),
('api', 'api', 'API 调用', $h$用当前分组的协议发送一次最小请求。$h$, $h$## 发送前
选择分组、可用模型、启用的普通密钥及对应协议。列表只显示脱敏值，需临时填入所选密钥的完整值。请从自己的安全保存位置获取，或在 [密钥页](/keys) 验证查看已开启此功能的密钥。不要粘贴星号或临时示例。

## 查看结果
仅点击发送后才请求网关。探测内容为 hi，非流式，可能产生用量和费用。预览是脱敏示例。输入在发送后清空，切换选择也需重新填写。401 检查密钥，403 检查分组或额度，404 检查模型与端点，429 等待限流解除。SDK 与流式示例见 [开发指南](/help/guides/sdk)。$h$, '{}'::jsonb),
('en/api', 'api', 'API integration', $h$Send a short request using the selected protocol.$h$, $h$## Before sending
Choose a group, model, active regular key and protocol. The list is masked. Enter the full selected key from your private storage or verify a revealable key in [API keys](/keys). Do not submit a masked prefix.

## Read the result
Only Send starts a request. It sends hi without streaming and may incur charges. The preview is redacted. Input is cleared on send and when changing selections. Check credentials for 401, group or budget for 403, model and route for 404, and back off for 429. See [SDK examples](/help/guides/sdk).$h$, '{}'::jsonb),
('clients/claude-desktop', 'claude-desktop', 'Claude Desktop 接入', $h$通过支持第三方推理的桌面客户端配置网关。$h$, $h$## 前置条件
需要支持第三方推理配置的桌面版本和允许 Messages 的普通分组。不是在普通聊天登录框中填写 API Key。仅 Claude Code 分组不可用于此教程。

## 配置
如由组织管理，请由管理员配置推理提供商。若允许本地配置，打开 Help → Troubleshooting → Enable Developer Mode，重启后选择 Developer → Configure Third-Party Inference。选 Gateway，填写上方网关根地址、认证凭据和分组允许的模型 ID。没有此入口时不要尝试修改登录凭据，可改用 Claude Code。

## 验证与成功判据
保存后打开新的本地 Code 会话，发送一条纯文本消息并核对请求记录。若没有请求，检查策略、端点和当前选中的推理配置。

## 官方来源
[Desktop app / LLM gateway](https://code.claude.com/docs/en/llm-gateway-connect)$h$, '{"clients":["claude-desktop"],"protocols":["messages"]}'::jsonb),
('en/clients/claude-desktop', 'claude-desktop', 'Claude Desktop setup', $h$Configure third-party inference for local Code sessions.$h$, $h$## Prerequisites
Use a build with third-party inference and a regular group that supports Messages. Do not paste a key into a chat sign-in field. Claude Code-only groups are not supported here.

## Configuration
Ask your administrator if managed. Otherwise, if local setup is allowed, enable Developer Mode in Help → Troubleshooting. After restart open Developer → Configure Third-Party Inference. Choose Gateway and supply the root URL, credential and an eligible model. If unavailable, use Claude Code rather than changing login credentials.

## Verification
Open a fresh local Code session. Send a text message and check request history. Check policy, endpoint and inference selection if no request appears.

## Reference
[Desktop gateway](https://code.claude.com/docs/en/llm-gateway-connect)$h$, '{"clients":["claude-desktop"],"protocols":["messages"]}'::jsonb),
('clients/roo-code', 'roo-code', 'Roo Code 接入', $h$为已有扩展配置 OpenAI 兼容接口。$h$, $h$## 前置条件
适用于已安装且保留 OpenAI Compatible 选项的版本。使用支持 Chat Completions 的分组和文本模型。仅 Claude Code 分组不适用。

## 配置
在扩展 Settings → Providers 新建独立 API Configuration，选择 OpenAI Compatible。按示意填写 Base URL、API Key 和 Model ID。地址以 /v1 结束，不追加 /chat/completions。保存后将其设为当前配置。

## 验证与成功判据
先发送一条不执行工具的短消息，确认使用记录后再尝试工具。工具失败时检查模型是否支持工具调用，保留手动审批。

## 参考
[Roo Code 配置](https://roocodeinc.github.io/Roo-Code/providers/openai-compatible/)$h$, '{"clients":["roo-code"],"protocols":["chat-completions"]}'::jsonb),
('en/clients/roo-code', 'roo-code', 'Roo Code setup', $h$Configure an existing extension using OpenAI Compatible.$h$, $h$## Prerequisites
For installed versions that still offer OpenAI Compatible. Use a group with Chat Completions and a text model, not a Claude Code-only group.

## Configuration
Under Settings → Providers create a separate API Configuration. Choose OpenAI Compatible. Use the shown Base URL ending with /v1, not /chat/completions. Supply your key and model ID, save and activate the profile.

## Verification
Start with a text-only message. Check usage before trying tool calls, verify model support and keep manual approvals enabled.

## Reference
[Roo Code](https://roocodeinc.github.io/Roo-Code/providers/openai-compatible/)$h$, '{"clients":["roo-code"],"protocols":["chat-completions"]}'::jsonb),
('clients/codex', 'codex', 'Codex 接入', $h$默认远程目录，支持本地文件与 WebSocket。$h$, $h$## 前置条件
选择支持 Codex 的分组，并使用绑定到该分组的本站 API Key。Codex 在这里走 Responses 协议，不能把 Chat Completions 地址直接当作 Responses 地址。

先备份已有的用户配置。macOS / Linux 的目录是 `~/.codex/`；Windows 是 `%USERPROFILE%\.codex\`。使用 WSL 时，在 WSL 内安装和配置，不要混用 Windows 用户目录。下面的系统选择应与运行 Codex 的环境一致。

## 安装
在终端执行：
```sh
npm install -g @openai/codex
codex --version
```
macOS 也可使用官方支持的 Homebrew 安装方式：`brew install --cask codex`。选择一种安装方式即可，不要让多个安装位置争用 PATH。先记录 `codex --version` 输出，排错时使用该版本对应的官方文档。

## 认证与项目配置
1. 默认使用远程目录，由客户端自动读取模型。若客户端较旧或目录过大，改选本地文件。
2. 仅本地模式需要在「使用密钥」中下载 codex-models.json，放进 .codex 用户目录并核对 model_catalog_json。不要同时配置两种目录。
3. 合并生成的 `config.toml`。`model_provider` 必须与 `[model_providers.<名称>]` 中的名称一致；`base_url` 是本站网关地址，`wire_api` 为 `responses`。
4. 用当前密钥模型目录中的实际模型 ID 替换示例 `model`，不要仅凭示例名称判断可用性。
5. 按生成结果选择一种认证方式：有 `env_key` 时，在同一终端设置相应环境变量；生成了 `auth.json` 时，将它放到同一用户目录。不要把密钥字符串填进 `env_key`，它需要的是变量名。

**认证方式不可混用。** `requires_openai_auth = true` 使用 OpenAI 认证路径并忽略 `env_key`。本站的兼容配置可能通过 `auth.json` 提供本站密钥；这不意味着需要购买或登录 ChatGPT。第三方 provider 使用 `env_key` 时，应设置 `requires_openai_auth = false`。界面中的直接 Bearer 模式是本站现有的实验配置，不能把它与环境变量模式同时启用。

Provider 定义保存在用户级配置中，不要只写入项目 `.codex/config.toml`。保留原来的 MCP、权限和其他 provider 设置，避免整文件覆盖。

## 验证与成功判据
进入一个自己的测试项目目录，启动客户端：
```sh
codex
```
在客户端中用 `/status` 检查当前模型和 provider。然后输入：
```text
只回复 OK，不读取或修改任何文件，不调用工具。
```
收到正常回复后，在本站“使用记录”核对时间、模型和分组。这个请求可能产生少量费用。模型目录加载成功与真实推理成功应分别记录。

**Codex WebSocket：** 只有该分组界面提供 WebSocket 选项时才使用对应配置。普通 Codex 成功不代表 WebSocket 已成功；握手失败时先切回普通 Codex 检查认证、协议和网关支持。

## 常见错误
- **找不到 codex 命令：** 重开终端，检查 npm 全局目录是否加入 PATH；避免在 Windows 安装后到 WSL 直接执行。
- **找不到 model_catalog_json：** 检查目录文件是否下载、文件扩展名是否被自动添加为 `.txt`、Windows 路径是否与生成配置一致。
- **401 / 登录冲突：** 检查当前 provider、`env_key` 与 `requires_openai_auth` 的组合，以及旧 `auth.json` 或凭据存储。先备份再调整，不要盲目删除整个 `.codex` 目录。
- **404 / 模型不存在：** 检查模型 ID 与密钥分组；不要在 `base_url` 后手动再追加 `/responses`。
- **429：** 查看本站额度、分组限制和并发；重复重装客户端不能解决额度问题。

## 官方来源
- [Codex CLI](https://developers.openai.com/codex/cli)
- [Advanced Configuration](https://developers.openai.com/codex/config-advanced)
- [Authentication](https://developers.openai.com/codex/auth)

适用支持自定义 provider 和 Responses 的 Codex CLI；具体版本以安装后的 `codex --version` 为准。
$h$, '{"clients":["codex","codex-ws"],"protocols":["responses"]}'::jsonb),
('faq', 'faq', '常见问题', $h$按固定顺序排查 Key、分组、模型、地址和协议。$h$, $h$## 按固定顺序排查

1. **Key**：从安全保存位置获取完整值，或验证查看已启用此功能的密钥。检查启用状态、有效期、额度和 IP 规则。
2. **分组**：确认 Key 已分配目标分组。
3. **模型**：确认目标 ID 仍在该 Key 的 `/models` 中。
4. **Base URL**：检查最终请求 URL，排除重复 `/v1` 或端点。
5. **协议**：用非流式、无工具的最小请求验证 Responses、Messages 或 Chat Completions。
6. **高级参数**：移除图片、工具、推理档位、长上下文和客户端插件。
7. **上游**：最后再判断容量、限流、账号状态或临时故障。

## 常见状态码

| 状态 | 优先检查 |
| --- | --- |
| `400` | 请求结构、工具 schema、推理参数、图片格式 |
| `401` | Key、鉴权头、环境变量是否进入客户端进程 |
| `403` | 分组、余额、账号状态、IP 或风控策略 |
| `404` | Base URL、重复端点、模型 ID、协议未开放 |
| `429` | Key 限额、订阅窗口、上游限流和 `Retry-After` |
| `5xx` | 请求 ID、上游容量、超时和故障转移结果 |

## 模型表现或速度异常

不要先假设模型被替换。使用相同 Key、模型、协议和最小输入重复两到三次，并核对：

- 客户端实际发送的模型 ID 和推理档位；
- 是否发生上下文压缩、工具调用或自动子代理；
- 用量页中的请求模型、上游模型、首 Token、总耗时和状态；
- 同一时间是否有 `429`、容量或故障转移记录。

容量波动可能只影响某个上游账号或模型。不要在没有时间、模型和请求 ID 的情况下归因到整个服务。

## 参数不兼容

若纯文本成功、开启高级能力后失败，每次只恢复一项：流式、system、图片、工具、推理档位、长上下文。第三方客户端可能发送本站或上游不接受的字段；`400` 时保存脱敏请求结构，不要连续重试相同错误。

## 提交诊断信息

提供客户端与完整版本、操作系统、发生时间和时区、Key ID（不是 Key 内容）、分组、请求模型、最终 URL、协议、stream、状态码、耗时、`X-Request-ID` 和脱敏错误体。截图必须遮住 Key、Cookie、账号、源码和对话内容。

## 最小化与重试策略

从 curl 非流式单消息开始，成功后按顺序恢复客户端和高级能力。不要对 `400`、`401`、`403` 自动重试；对 `429` 和临时 `5xx` 尊重 `Retry-After` 或使用带抖动的指数退避，并设置最大重试次数。

排查模型质量或容量时，必须关联准确的用户代理、请求模型和窄时间窗口。仅凭模型显示名称、客户端弹窗或一条主观回答不能确定根因。

## 密钥与分组
列表中的星号不是可用凭据。未启用以后可查看且已遗失时需要轮换。若分组不可用，先核对绑定和授权，不要直接套用其他分组的示例。排查缓存时区分未采集、未命中和缓存读取为零，核对相同模型与提示前缀。$h$, '{}'::jsonb),
('en/faq', 'faq', 'Frequently asked questions', $h$Diagnose failed requests and unexpected usage.$h$, $h$## What should I check first?
Verify the full key, expiry, budget and IP rules. A masked list entry is not a credential. If a one-time key was lost and cannot be revealed, rotate it. Match the group, exact model ID, URL and protocol. Test a short non-streaming request without tools or images first.

## What do status codes mean?
- 400: request format, tool schema, unsupported options or image format.
- 401: key and authentication header. Check the actual environment of the client process.
- 403: access, group, balance or IP policy.
- 404: endpoint, duplicated version or unavailable model.
- 429: check limits and respect Retry-After.
- 5xx: keep the request ID and retry transient errors with bounded backoff.

## Why is the response slow or cache usage low?
Compare first-token latency, total time, requested model, reasoning settings and concurrent activity. Compare identical model and prefix when checking caching. Missing telemetry is different from a cache miss. Re-enable advanced options one at a time.

## How do I report a problem?
Record the client version, OS, timestamp and time zone, key ID (never its value), group, model, endpoint, stream mode, status, elapsed time and X-Request-ID. Redact keys, cookies, source and prompts. Avoid repeated submissions.$h$, '{}'::jsonb),
('en/clients/cherry-studio', 'cherry-studio', 'Cherry Studio setup', $h$Add a separate provider and model.$h$, $h$## Prerequisites
Add a separate provider and model. Check that the selected group supports the required protocol. Back up any existing settings.

## Installation
Open the desktop application and go to model provider settings.

## Configuration
Add the provider type shown above. Enter API Host and your key, then fetch models or add the exact ID. Enable the provider and select its model in a new conversation.

## Verification
Send one short message without tools, then check the response and the matching usage record. This can incur a charge.

## Troubleshooting
Check the final request URL for a duplicate version or endpoint.

## References
[Cherry Studio · 1](https://www.cherry-ai.com/) · [Cherry Studio · 2](https://docs.cherry-ai.com/) · [Cherry Studio · 3](https://github.com/CherryHQ/cherry-studio)$h$, '{"clients":["cherry-studio"],"protocols":["messages","chat-completions"]}'::jsonb),
('en/clients/claude-code', 'claude-code', 'Claude Code setup', $h$Use Messages with the site gateway.$h$, $h$## Prerequisites
Use Messages with the site gateway. Check that the selected group supports the required protocol. Back up any existing settings.

## Installation
Back up ~/.claude/settings.json. Use the installer for your operating system.

## Configuration
Choose the persistent settings file or the temporary shell block, not both. Set ANTHROPIC_BASE_URL to the gateway root and ANTHROPIC_AUTH_TOKEN to your site key. Open a new terminal after editing persistent settings.

## Verification
Send one short message without tools, then check the response and the matching usage record. This can incur a charge.

## Troubleshooting
Run claude doctor and check for stale shell variables overriding the settings file.

## References
[Claude Code · 1](https://code.claude.com/docs/en/setup) · [Claude Code · 2](https://code.claude.com/docs/en/settings)$h$, '{"clients":["claude"]}'::jsonb),
('en/clients/cline', 'cline', 'Cline setup', $h$Set up OpenAI Compatible in your editor.$h$, $h$## Prerequisites
Set up OpenAI Compatible in your editor. Check that the selected group supports the required protocol. Back up any existing settings.

## Installation
Open the Cline extension settings.

## Configuration
Under API Configuration select OpenAI Compatible, then enter Base URL, API key and model ID. Keep approval prompts enabled and test without tools first.

## Verification
Send one short message without tools, then check the response and the matching usage record. This can incur a charge.

## Troubleshooting
If plain text works but actions fail, check model tool support before enabling more features.

## References
[Cline · 1](https://docs.cline.bot/getting-started/installing-cline) · [Cline · 2](https://docs.cline.bot/provider-config/openai-compatible)$h$, '{"clients":["cline"],"protocols":["chat-completions"]}'::jsonb),
('en/clients/codex', 'codex', 'Codex setup', $h$Use Responses over HTTP or WebSocket with a remote or local catalog.$h$, $h$## Prerequisites
Use Responses over HTTP or WebSocket with a remote or local catalog. Check that the selected group supports the required protocol. Back up any existing settings.

## Installation
Back up ~/.codex (Windows: %USERPROFILE%\\.codex). Install the CLI in the environment where you will run it; keep WSL and Windows files separate.

## Configuration
Merge config.toml into the user configuration. The provider name must match the provider section. Keep wire_api set to responses. Use remote model discovery by default. For older clients or oversized catalogs select file mode, download codex-models.json from Use key and save it at model_catalog_json. Choose one authentication method: env_key names an environment variable, not the secret. If the example provides auth.json, use the same configuration directory.

## Verification
Send one short message without tools, then check the response and the matching usage record. This can incur a charge.

## Troubleshooting
Check /status, the active provider and the model. If WebSocket fails, first verify HTTP. For file mode check the actual file name and location. Do not add /responses to the base URL.

## References
[Codex · 1](https://developers.openai.com/codex/cli) · [Codex · 2](https://developers.openai.com/codex/config-advanced) · [Codex · 3](https://developers.openai.com/codex/auth)$h$, '{"clients":["codex","codex-ws"],"protocols":["responses"]}'::jsonb),
('en/clients/cursor', 'cursor', 'Cursor setup', $h$Use an OpenAI group in Cursor.$h$, $h$## Prerequisites
Use an OpenAI group in Cursor. Check that the selected group supports the required protocol. Back up any existing settings.

## Installation
Open Cursor settings and go to Models.

## Configuration
Enable the custom OpenAI key and override the OpenAI Base URL with the shown address. Add the exact model ID and select it in a fresh chat.

## Verification
Send one short message without tools, then check the response and the matching usage record. This can incur a charge.

## Troubleshooting
Some editor features use separate services. Verify a plain chat request and inspect usage before enabling tools.

## References
[Cursor · 1](https://cursor.com/downloads) · [Cursor · 2](https://cursor.com/help/models-and-usage/api-keys) · [Cursor · 3](https://forum.cursor.com/t/the-custom-override-of-the-openai-base-url-is-unusable/152675)$h$, '{"clients":["cursor"],"platforms":["openai"],"protocols":["responses","chat-completions"]}'::jsonb),
('en/clients/dsh', 'dsh', 'DeepSeek Harness (dsh) setup', $h$Set up a custom Responses provider.$h$, $h$## Prerequisites
Set up a custom Responses provider. Check that the selected group supports the required protocol. Back up any existing settings.

## Installation
Install dsh and run dsh web.

## Configuration
In Settings → Models add a custom model API. Use provider ID site and openai-responses with the /v1 base. Enter the key in the credential field and fetch or specify the exact model ID. Select the saved provider.

## Verification
Send one short message without tools, then check the response and the matching usage record. This can incur a charge.

## Troubleshooting
Do not append /responses. Check the selected profile after changing providers.

## References
[DeepSeek Harness (dsh) · 1](https://github.com/deepseek-ai/deepseek-harness/blob/master/docs/user/guide/providers.md)$h$, '{"clients":["dsh"]}'::jsonb),
('en/clients/gemini-cli', 'gemini-cli', 'Gemini CLI setup', $h$Use the native Gemini protocol.$h$, $h$## Prerequisites
Use the native Gemini protocol. Check that the selected group supports the required protocol. Back up any existing settings.

## Installation
Install the CLI in the shell you intend to use.

## Configuration
Clear conflicting Google or Vertex settings in this shell only. Set GOOGLE_GEMINI_BASE_URL, GEMINI_API_KEY and GEMINI_MODEL as shown. Choose API key authentication.

## Verification
Send one short message without tools, then check the response and the matching usage record. This can incur a charge.

## Troubleshooting
Restart the terminal after persistent changes. Do not duplicate the API version in the address.

## References
[Gemini CLI · 1](https://geminicli.com/docs/get-started/installation/) · [Gemini CLI · 2](https://geminicli.com/docs/get-started/authentication/) · [Gemini CLI · 3](https://geminicli.com/docs/reference/configuration/)$h$, '{"clients":["gemini"]}'::jsonb),
('en/clients/grok-cli', 'grok-cli', 'Grok CLI setup', $h$Connect a Grok group using a custom model.$h$, $h$## Prerequisites
Connect a Grok group using a custom model. Check that the selected group supports the required protocol. Back up any existing settings.

## Installation
Install the CLI and back up ~/.grok.

## Configuration
Use the generated environment and configuration blocks for the selected shell. Choose the exact text model exposed by the group. Keep text and media endpoints separate.

## Verification
Send one short message without tools, then check the response and the matching usage record. This can incur a charge.

## Troubleshooting
Verify the active profile, the model ID and the gateway, not just the CLI version.

## References
[Grok CLI · 1](https://github.com/xai-org/grok-build) · [Grok CLI · 2](https://github.com/xai-org/grok-build/blob/main/crates/codegen/xai-grok-pager/docs/user-guide/11-custom-models.md) · [Grok CLI · 3](https://github.com/xai-org/grok-build/blob/main/crates/codegen/xai-grok-pager/docs/user-guide/26-config-reference.md)$h$, '{"clients":["grok"],"platforms":["grok"]}'::jsonb),
('en/clients/hermes', 'hermes', 'Hermes setup', $h$Choose a provider API mode and credential.$h$, $h$## Prerequisites
Choose a provider API mode and credential. Check that the selected group supports the required protocol. Back up any existing settings.

## Installation
Back up ~/.hermes. Use the installer for your operating system or a supported terminal environment.

## Configuration
Merge the supplied provider into config.yaml and place credentials in the indicated local environment file. Keep the generated mode aligned with the URL.

## Verification
Send one short message without tools, then check the response and the matching usage record. This can incur a charge.

## Troubleshooting
Restart the service or shell using the profile. Check which home directory it actually reads.

## References
[Hermes · 1](https://hermes-agent.nousresearch.com/docs/) · [Hermes · 2](https://hermes-agent.nousresearch.com/docs/integrations/providers)$h$, '{"clients":["hermes"]}'::jsonb),
('en/clients/immersive-translate', 'immersive-translate', 'Immersive Translate setup', $h$Select a custom translation service.$h$, $h$## Prerequisites
Select a custom translation service. Check that the selected group supports the required protocol. Back up any existing settings.

## Installation
Open the extension settings and translation services.

## Configuration
Create a custom service. Match the endpoint, model and key shown. Enable it for the current page and translate a short selection.

## Verification
Send one short message without tools, then check the response and the matching usage record. This can incur a charge.

## Troubleshooting
Check extension permissions and the selected service. Avoid repeating full-page translations during diagnosis.

## References
[Immersive Translate · 1](https://immersivetranslate.com/) · [Immersive Translate · 2](https://immersivetranslate.com/docs/services/openai/)$h$, '{"clients":["immersive-translate"]}'::jsonb),
('en/clients/kiss-translator', 'kiss-translator', 'Kiss Translator setup', $h$Create a translation API profile.$h$, $h$## Prerequisites
Create a translation API profile. Check that the selected group supports the required protocol. Back up any existing settings.

## Installation
Open the extension options and add a custom service.

## Configuration
Use the full API URL shown, not only the gateway root. Match the request template to the protocol, set the model and key, then select the service.

## Verification
Send one short message without tools, then check the response and the matching usage record. This can incur a charge.

## Troubleshooting
Test one sentence and check response extraction before translating a whole page.

## References
[Kiss Translator · 1](https://github.com/fishjar/kiss-translator) · [Kiss Translator · 2](https://github.com/fishjar/kiss-translator/blob/dev/custom-api_v2.md)$h$, '{"clients":["kiss-translator"]}'::jsonb),
('en/clients/openclaw', 'openclaw', 'OpenClaw setup', $h$Register a custom provider in openclaw.json.$h$, $h$## Prerequisites
Register a custom provider in openclaw.json. Check that the selected group supports the required protocol. Back up any existing settings.

## Installation
Install OpenClaw and back up ~/.openclaw/openclaw.json.

## Configuration
Merge the provider entry into models.providers and retain the API mode shown. Set the default agent model to the provider and model pair, then reload the gateway.

## Verification
Send one short message without tools, then check the response and the matching usage record. This can incur a charge.

## Troubleshooting
Verify which agent and profile received the change. Start a fresh session.

## References
[OpenClaw · 1](https://docs.openclaw.ai/) · [OpenClaw · 2](https://docs.openclaw.ai/gateway/config-tools/custom-providers)$h$, '{"clients":["openclaw"]}'::jsonb),
('en/clients/opencode', 'opencode', 'OpenCode setup', $h$Configure a provider and its models in opencode.json.$h$, $h$## Prerequisites
Configure a provider and its models in opencode.json. Check that the selected group supports the required protocol. Back up any existing settings.

## Installation
Install the CLI and back up opencode.json.

## Configuration
Merge the generated provider into your existing configuration. Keep its package, base URL and model map together. Use the provider/model ID from that map and replace the placeholder locally.

## Verification
Send one short message without tools, then check the response and the matching usage record. This can incur a charge.

## Troubleshooting
Run /models and select the configured provider. Check project overrides if it disappears.

## References
[OpenCode · 1](https://opencode.ai/docs/) · [OpenCode · 2](https://opencode.ai/docs/providers/) · [OpenCode · 3](https://opencode.ai/docs/config/)$h$, '{"clients":["opencode"]}'::jsonb),
('en/clients/pi', 'pi', 'Pi setup', $h$Use an OpenAI group with Responses.$h$, $h$## Prerequisites
Use an OpenAI group with Responses. Check that the selected group supports the required protocol. Back up any existing settings.

## Installation
Check the installed Node.js version against the client requirements and run pi --version.

## Configuration
Create the .pi/agent directory under your home folder. Merge models.json without overwriting other providers. Keep api set to openai-responses and the URL ending in /v1. Start Pi with provider site, then select the model via /model.

## Verification
Send one short message without tools, then check the response and the matching usage record. This can incur a charge.

## Troubleshooting
Use the selected shell and check that the file name does not end with .txt.

## References
[Pi · 1](https://pi.dev/) · [Pi · 2](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/models.md)$h$, '{"clients":["pi"],"platforms":["openai"]}'::jsonb),
('en/clients/sillytavern', 'sillytavern', 'SillyTavern setup', $h$Use a custom chat-completion endpoint.$h$, $h$## Prerequisites
Use a custom chat-completion endpoint. Check that the selected group supports the required protocol. Back up any existing settings.

## Installation
Open API Connections and select Chat Completion.

## Configuration
Choose a custom OpenAI-compatible source. Use the base ending in /v1, without a trailing slash or /chat/completions. Enter the key and model and connect.

## Verification
Send one short message without tools, then check the response and the matching usage record. This can incur a charge.

## Troubleshooting
Use a chat model in a group that allows Chat Completions. Test without extensions.

## References
[SillyTavern · 1](https://github.com/SillyTavern/SillyTavern) · [SillyTavern · 2](https://docs.sillytavern.app/usage/api-connections/openai/)$h$, '{"clients":["sillytavern"],"platforms":["tavern"]}'::jsonb),
('en/clients/tavernai', 'tavernai', 'TavernAI setup', $h$Configure the custom chat provider.$h$, $h$## Prerequisites
Configure the custom chat provider. Check that the selected group supports the required protocol. Back up any existing settings.

## Installation
Open the connection settings in a version offering a custom provider.

## Configuration
Choose Custom and the OpenAI-compatible chat format. Copy the shown connection fields, then select the model and connect. Do not use a text-completion or image endpoint.

## Verification
Send one short message without tools, then check the response and the matching usage record. This can incur a charge.

## Troubleshooting
Check the final URL and remove duplicate /v1 or operation suffixes.

## References
[TavernAI · 1](https://github.com/TavernAI/TavernAI) · [TavernAI · 2](https://tavernai.net/docs/quick-start/)$h$, '{"clients":["tavernai"],"platforms":["tavern"]}'::jsonb),
('en/clients/trae', 'trae', 'TRAE SOLO setup', $h$Set up a model with a custom API endpoint.$h$, $h$## Prerequisites
Set up a model with a custom API endpoint. Check that the selected group supports the required protocol. Back up any existing settings.

## Installation
Open the model settings in TRAE SOLO.

## Configuration
Add a custom provider and copy the generated fields. For an OpenAI-compatible base ending in /v1 leave Full URL disabled so the client appends the operation.

## Verification
Send one short message without tools, then check the response and the matching usage record. This can incur a charge.

## Troubleshooting
Check for a duplicated path, then reopen the chat with the saved model.

## References
[TRAE SOLO · 1](https://www.trae.ai/)$h$, '{"clients":["trae"]}'::jsonb),
('en/clients/workbuddy', 'workbuddy', 'WorkBuddy setup', $h$Configure a custom model in the workspace.$h$, $h$## Prerequisites
Configure a custom model in the workspace. Check that the selected group supports the required protocol. Back up any existing settings.

## Installation
Open account settings in WorkBuddy.

## Configuration
In model management add a custom provider. Match the API format, address and key to the generated fields. Save and select the model in the active workspace.

## Verification
Send one short message without tools, then check the response and the matching usage record. This can incur a charge.

## Troubleshooting
Check the active workspace and model before retrying.

## References
[WorkBuddy · 1](https://www.workbuddy.ai/) · [WorkBuddy · 2](https://www.workbuddy.ai/docs/workbuddy/From-Beginner-to-Expert-Guide/Function-Description/Model)$h$, '{"clients":["workbuddy"]}'::jsonb),
('en/clients/zcode', 'zcode', 'ZCode setup', $h$Add a supplier using its API Base URL.$h$, $h$## Prerequisites
Add a supplier using its API Base URL. Check that the selected group supports the required protocol. Back up any existing settings.

## Installation
Open Model Settings in ZCode.

## Configuration
Add a provider with a distinct name. Copy the base URL, API key and model ID. Save the provider and select the model for a new session.

## Verification
Send one short message without tools, then check the response and the matching usage record. This can incur a charge.

## Troubleshooting
Check whether the endpoint already includes /v1 before adding a version.

## References
[ZCode · 1](https://zcode.z.ai/) · [ZCode · 2](https://zcode.z.ai/cn/docs/configuration)$h$, '{"clients":["zcode"]}'::jsonb)
), refreshed AS (
    UPDATE help_documents d
    SET summary = s.summary, content_markdown = s.body,
        publication_history = COALESCE(d.publication_history, '[]'::jsonb) || jsonb_build_array(d.published_snapshot),
        version = d.version + 1, published_at = NOW(), updated_at = NOW(),
        published_snapshot = d.published_snapshot || jsonb_build_object(
            'summary', s.summary, 'content_markdown', s.body,
            'version', d.version + 1, 'published_at', NOW())
    FROM seeds s
    WHERE s.slug IN ('quick-start', 'api', 'faq', 'clients/codex')
      AND d.slug = s.slug AND d.category = s.category
      AND d.status = 'published' AND d.updated_by IS NULL
      AND d.version = 3 AND d.version = (d.published_snapshot->>'version')::int
      AND d.title = d.published_snapshot->>'title'
      AND d.summary = d.published_snapshot->>'summary'
      AND d.selector_schema = d.published_snapshot->'selector_schema'
      AND d.content_markdown = d.published_snapshot->>'content_markdown'
      AND d.content_markdown IS DISTINCT FROM s.body
    RETURNING d.slug
)
INSERT INTO help_documents
    (slug, title, category, summary, content_markdown, selector_schema, status, version, published_snapshot, published_at)
SELECT s.slug, s.title, s.category, s.summary, s.body, s.selectors, 'published', 1,
    jsonb_build_object('title', s.title, 'category', s.category, 'summary', s.summary,
        'content_markdown', s.body, 'selector_schema', s.selectors, 'version', 1, 'published_at', NOW()), NOW()
FROM seeds s
WHERE s.slug NOT IN ('quick-start', 'api', 'faq', 'clients/codex')
  AND (s.slug NOT LIKE 'en/%' OR NOT EXISTS (
    SELECT 1 FROM help_documents base WHERE base.slug = substr(s.slug, 4)
    AND (base.updated_by IS NOT NULL OR base.status <> 'published'
        OR base.content_markdown IS DISTINCT FROM base.published_snapshot->>'content_markdown')
  ))
ON CONFLICT (slug) DO NOTHING;
