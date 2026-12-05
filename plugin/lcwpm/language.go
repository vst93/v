package plugin_lcwpm

import "strings"

func (l language) thinkingLabel(level string) string {
	if l != chinese {
		return level
	}
	return map[string]string{
		"off": "关闭", "minimal": "极低", "low": "低", "medium": "中",
		"high": "高", "xhigh": "很高", "max": "最高",
	}[level] + " · " + level
}

func (m *ResolvedModel) pickerStatus(lang language) string {
	switch {
	case len(m.issues) > 0:
		reasons := make([]string, len(m.issues))
		for i, issue := range m.issues {
			reasons[i] = lang.diagnostic(issue)
		}
		return lang.text("disabled — ", "不可用 · ") + strings.Join(reasons, " · ")
	case m.probe != "":
		return lang.diagnostic(string(m.probe))
	case m.launchable():
		return lang.text("compatible (static)", "协议兼容")
	case m.canProbe():
		return lang.text("disabled — Completions only until Responses is confirmed (Ctrl+P)", "Completions · Ctrl+P 探测 Responses")
	default:
		return lang.text("disabled — protocol unsupported by Codex", "不可用 · Codex 不支持该协议")
	}
}

var chineseDiagnostics = map[string]string{
	"No equivalent thinking level in Codex. Using its configured effort": "该思考深度在 Codex 中无等效值，沿用 Codex 配置",
	"Responses probe passed":                                                 "Responses 探测通过",
	"unverified — Responses request failed":                                  "未验证 · Responses 请求失败",
	"disabled — Responses endpoint returned 404/405/501":                     "不可用 · Responses 端点返回 404/405/501",
	"unverified — probe canceled":                                            "未验证 · 已取消探测",
	"invalid or duplicate HTTP header name":                                  "HTTP 请求头名称无效或重复",
	"invalid provider object":                                                "供应商配置格式无效",
	"invalid provider ID (must not contain '/' or start with '-')":           "供应商 ID 无效（不能包含 / 或以 - 开头）",
	"Pi provider OAuth is unsupported":                                       "无法复用 Pi 供应商 OAuth 凭证",
	"invalid modelOverrides entry":                                           "模型覆盖配置无效",
	"missing or invalid model id":                                            "模型 ID 缺失或无效",
	"no declared models or built-in Pi model metadata":                       "缺少已声明的模型或 Pi 内置模型信息",
	"missing API or baseUrl and no usable Pi built-in metadata":              "缺少 API 或 baseUrl，Pi 内置目录也无可用值",
	"invalid Azure resource name":                                            "Azure 资源名无效",
	"Azure baseUrl must identify a base path":                                "Azure baseUrl 须指向 API 基础路径",
	"Azure deployment alias would change the selected model ID":              "Azure 部署别名会改变所选模型 ID",
	"unsupported Azure API version format":                                   "Azure API 版本格式不受支持",
	"baseUrl must be HTTP(S), without credentials, query or fragment":        "baseUrl 须使用 HTTP(S)，且不能含凭证、查询参数或片段",
	"cleartext HTTP sends credentials and requests without TLS":              "HTTP 会明文发送凭证和请求",
	"cannot read credentials from auth.json":                                 "无法读取 auth.json 凭证",
	"stored credential is not a reusable Pi API key":                         "已保存的凭证无法作为 Pi API 密钥复用",
	"built-in provider credentials cannot be reused at an overridden origin": "内置供应商凭证不能用于更改后的站点",
	"auth.json credential has no reusable API key":                           "auth.json 中缺少可复用的 API 密钥",
	"official environment credentials require the built-in origin":           "官方环境变量凭证仅适用于内置站点",
	"API key resolved to an empty or invalid value":                          "API 密钥为空或无效",
	"HTTP header resolves to an empty or invalid value":                      "HTTP 请求头的值为空或无效",
	"Azure Responses requires a static API key":                              "Azure Responses 需要静态 API 密钥",
	"authHeader requires an API key":                                         "authHeader 需要 API 密钥",
	"missing API key or explicit Authorization header":                       "缺少 API 密钥或显式 Authorization 请求头",
	"Pi !command credentials and headers are unsupported":                    "无法使用 Pi !command 生成凭证或请求头",
	"official OpenAI credentials require the official API endpoint":          "官方 OpenAI 凭证仅适用于官方 API 端点",
	"Codex controls prompt cache retention":                                  "提示词缓存时间由 Codex 控制",
	"Codex controls the output token limit":                                  "输出 token 上限由 Codex 控制",
	"Codex controls reasoning and effort":                                    "推理和思考深度由 Codex 控制",
}

func (l language) diagnostic(message string) string {
	if l != chinese {
		return message
	}
	if translated, ok := chineseDiagnostics[message]; ok {
		return translated
	}
	if detail, ok := strings.CutPrefix(message, "environment variable "); ok {
		if name, ok := strings.CutSuffix(detail, " is unset"); ok {
			return "环境变量 " + name + " 未设置"
		}
		if name, ok := strings.CutSuffix(detail, " is empty"); ok {
			return "环境变量 " + name + " 为空"
		}
	}
	for _, prefix := range []struct{ en, zh string }{
		{"invalid ", "字段无效 · "}, {"missing or invalid ", "字段缺失或无效 · "},
		{"configured header cannot be mapped safely: ", "请求头无法安全映射 · "},
		{"API key ", "API 密钥 · "}, {"HTTP header ", "HTTP 请求头 · "},
	} {
		if detail, ok := strings.CutPrefix(message, prefix.en); ok {
			return prefix.zh + l.diagnostic(detail)
		}
	}
	if field, ok := strings.CutSuffix(message, " has no equivalent in Codex"); ok {
		return field + " 在 Codex 中无等效配置"
	}
	if field, ok := strings.CutSuffix(message, " may differ from Codex Responses behavior"); ok {
		return field + " 与 Codex 的 Responses 行为可能不同"
	}
	return message
}
