package service

import (
	"bytes"
	"github.com/tidwall/gjson"
	"net/url"
	"strings"
)

func shouldForwardOpenAIResponsesViaChatCompletions(account *Account, body []byte) bool {
	if account.IsCopilotSDKEnabled() {
		return false
	}
	return shouldForwardOpenAIResponsesViaRawChatCompletions(account) ||
		shouldForwardDeepSeekResponsesLiteViaChatCompletions(account, body)
}

// shouldForwardDeepSeekResponsesLiteViaChatCompletions 报告走原生 Responses 的
// DeepSeek 语义上游是否应改走 chat 回退路径。
//
// DeepSeek 的 /responses 端点会接受 input[].additional_tools 并返回 200，但不会
// 解析其中的工具声明——模型侧等同于没有任何工具可用，只能把调用写进正文
// （DSML / <tool_call>{...}</tool_call>）。Codex 对 GPT 系模型名启用 Responses
// Lite 时正是这个形状；同一上游用原生模型名（工具走顶层 tools）时一切正常。
//
// 上游判定用 isDeepSeekResponsesUpstream，覆盖官方 DeepSeek 与把 deepseek-* 模型
// 挂在 platform=openai 下的聚合站（两者实测行为一致）。
//
// chat 回退路径的 apicompat.EffectiveResponsesTools 会把 additional_tools 提升为
// 顶层工具，namespace 子工具摊平后回程再还原为 custom_tool_call，因此这里对
// DeepSeek 语义上游显式绕开原生端点。
func shouldForwardDeepSeekResponsesLiteViaChatCompletions(account *Account, body []byte) bool {
	if account == nil || account.Type != AccountTypeAPIKey {
		return false
	}
	if !isDeepSeekResponsesUpstream(account, gjson.GetBytes(body, "model").String()) {
		return false
	}
	return openAIRequestBodyHasAdditionalTools(body)
}

// shouldForwardDeepSeekResponsesCompactViaChatCompletions 报告 DeepSeek 语义上游的
// remote compaction v2 请求是否应改走 chat 桥。DeepSeek /responses 不认识
// compaction_trigger，会把它当普通回合，返回 reasoning+message 而非 compaction
// item，Codex 判 fatal（got 0 items）。改走 chat 桥后在回程合成 compaction item。
func shouldForwardDeepSeekResponsesCompactViaChatCompletions(account *Account, body []byte) bool {
	if account == nil || account.Type != AccountTypeAPIKey {
		return false
	}
	if !isDeepSeekResponsesUpstream(account, gjson.GetBytes(body, "model").String()) {
		return false
	}
	return HasCompactionTriggerInInput(body)
}

// deepSeekAPIHost 是 DeepSeek 官方 API 主机名，Responses 与 Chat Completions 同址。
const deepSeekAPIHost = "api.deepseek.com"

// isDeepSeekResponsesUpstream 报告该账号当前是否会打到表现 DeepSeek 语义的上游：
// 原生 /responses 接受 input[].additional_tools 却静默忽略其中的工具声明，且
// /chat/completions 不接受 response_format=json_schema。
//
// 识别分两路：
//
//  1. 明确的 DeepSeek 上游：platform=deepseek 且使用原生 Responses 协议，或
//     platform=openai + base_url 指向 api.deepseek.com。后者是把 GPT 系模型名
//     映射到 DeepSeek 时的经典接入方式，此时 platform 字段不代表真实上游。
//  2. 本次请求实际转发到的模型属于 DeepSeek 模型族：部分聚合站（如 88api）用
//     platform=openai 接入、hostname 不是 api.deepseek.com，但 model_mapping 把
//     GPT 模型名映射到 deepseek-*。这类上游实测与官方 DeepSeek 表现一致，
//     不识别的话 Responses Lite 仍会退化成 DSML 正文。
//
// 第二路绑定到具体请求的模型（requestedModel 是客户端模型名，经该账号
// model_mapping 解析得到真正的出站模型），而不是账号的全部映射表：同一账号可能
// 既有映射到 DeepSeek 的模型、也有映射到其他上游的模型，只有前者需要这套处理。
func isDeepSeekResponsesUpstream(account *Account, requestedModel string) bool {
	if account == nil || account.Type != AccountTypeAPIKey {
		return false
	}
	if account.Platform == PlatformDeepseek {
		return account.UsesNativeCNResponses()
	}
	if !account.IsOpenAICompatible() {
		return false
	}
	if isDeepSeekAPIHost(account.GetOpenAIBaseURL()) {
		return true
	}
	return requestTargetsDeepSeekModel(account, requestedModel)
}

// isDeepSeekAPIHost 判断 base_url 是否指向 DeepSeek 官方 API。
// 用完整 hostname 比较，api.deepseek.com.evil.example 这类后缀伪造不会命中。
func isDeepSeekAPIHost(baseURL string) bool {
	u, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil {
		return false
	}
	return strings.EqualFold(u.Hostname(), deepSeekAPIHost)
}

// requestTargetsDeepSeekModel 报告该账号把 requestedModel 转发到 DeepSeek 模型族。
//
// requestedModel 为空时无法做请求级判定，退回「账号是否含 DeepSeek 映射」的账号级
// 判定；调用方在能拿到模型名时都应传入。
func requestTargetsDeepSeekModel(account *Account, requestedModel string) bool {
	if account == nil {
		return false
	}
	requestedModel = strings.TrimSpace(requestedModel)
	if requestedModel != "" {
		return isDeepSeekModelName(account.GetMappedModel(requestedModel))
	}
	return accountMapsToDeepSeekModel(account)
}

// isDeepSeekModelName 判断模型名是否属于 DeepSeek 模型族。
func isDeepSeekModelName(model string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(model)), "deepseek-")
}

// accountMapsToDeepSeekModel 报告该账号的 model_mapping 是否包含 DeepSeek 模型。
// 供无法取得请求模型名的调用点使用（能力判定按候选账号逐个评估）。
func accountMapsToDeepSeekModel(account *Account) bool {
	if account == nil {
		return false
	}
	for _, upstream := range account.GetModelMapping() {
		if isDeepSeekModelName(upstream) {
			return true
		}
	}
	return false
}

func openAIRequestBodyHasAdditionalTools(body []byte) bool {
	root := parseRawJSONView(body)
	if !bytes.Contains(body, []byte("additional_tools")) && !JSONMayEscapePlainASCII(body) {
		return false
	}
	found := false
	isAdditionalToolsWithTools := func(item gjson.Result) bool {
		return strings.TrimSpace(item.Get("type").String()) == "additional_tools" && gjsonArrayHasElements(item.Get("tools"))
	}
	input := root.Get("input")
	if !input.IsArray() {
		// gjson 把非数组的值当作只含它自身的数组。
		return input.Type != gjson.Null && isAdditionalToolsWithTools(input)
	}
	input.ForEach(func(_, item gjson.Result) bool {
		found = isAdditionalToolsWithTools(item)
		return !found
	})
	return found
}
