package bridge

import (
	"errors"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	"t3pulse/internal/t3"
)

type action struct {
	Action string `json:"action"`
	Label  string `json:"label"`
	URL    string `json:"url"`
}

type message struct {
	Actions  []action `json:"actions,omitempty"`
	Topic    string   `json:"topic"`
	Title    string   `json:"title"`
	Body     string   `json:"message"`
	Priority int      `json:"priority,omitempty"`
	Click    string   `json:"click,omitempty"`
}

var labels = map[string][2]string{
	"approval":  {"Approval needed", "需要审批"},
	"question":  {"Question", "需要回答"},
	"input":     {"Needs input", "需要你处理"},
	"completed": {"Completed", "已完成"},
	"failed":    {"Failed", "运行失败"},
	"subscribe": {"Subscribe", "订阅"},
	"shared":    {"Scratch (shared)", "Scratch（共享）"},
	"expiry":    {"Access expires soon. Stop serve, run t3pulse login, then restart serve.", "授权即将到期。请停止服务，运行 t3pulse login，再重启服务。"},
	"auth":      {"Access expired or revoked. Run t3pulse login and restart serve.", "授权已过期或撤销。请运行 t3pulse login，再重启服务。"},
	"offline":   {"T3 has been unreachable for one minute.", "已超过一分钟无法连接 T3。"},
	"recovered": {"Reconnected to T3.", "已重新连接 T3。"},
	"gap":       {"Event history is incomplete. Check T3 for missed activity.", "事件记录不完整。请在 T3 查看可能遗漏的动态。"},
	"binding":   {"Environment or Scratch identity changed. Check the configuration before restarting.", "环境或 Scratch 标识已变更。请核对配置后重启服务。"},
	"skipped":   {"Some projects could not be identified. Check their workspace paths.", "部分项目无法识别。请检查工作目录路径。"},
	"test":      {"Test notification", "测试通知"},
}

func label(kind, lang string) string {
	if lang == "zh" {
		return labels[kind][1]
	}
	return labels[kind][0]
}

func clean(s, fallback string, limit int) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || unicode.IsSpace(r) {
			return ' '
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if s == "" {
		return fallback
	}
	if len(s) <= limit {
		return s
	}
	end := limit - len("…")
	for end > 0 && !utf8.RuneStart(s[end]) {
		end--
	}
	return s[:end] + "…"
}

func (r Row) Label(lang string) string {
	if r.Shared {
		return label("shared", lang)
	}
	return projectLabel(r.Name)
}

func projectLabel(name string) string {
	return clean(name, "Project", 180)
}

func provider(id string) string {
	switch id {
	case "codex":
		return "Codex"
	case "claudeAgent", "claude":
		return "Claude"
	case "gemini":
		return "Gemini"
	default:
		return clean(id, "Agent", 96)
	}
}

func format(n Notice, lang string) (message, error) {
	if !topicPattern.MatchString(n.Topic) {
		return message{}, errors.New("invalid notification topic")
	}
	if n.Kind == "directory" {
		if !topicPattern.MatchString(n.Row.Topic) {
			return message{}, errors.New("invalid project topic")
		}
		m := message{Topic: n.Topic, Title: n.Row.Label(lang), Body: n.Row.Topic, Priority: 1}
		if n.SubscriptionURL != "" {
			link := "ntfy://" + strings.TrimPrefix(n.SubscriptionURL, "https://") + "/" + m.Body + "?display=" + url.QueryEscape(m.Title)
			m.Actions = []action{{Action: "view", Label: label("subscribe", lang), URL: link}}
		}
		return m, nil
	}
	text := label(n.Kind, lang)
	if text == "" || n.Kind == "shared" || n.Kind == "subscribe" {
		return message{}, errors.New("invalid notification")
	}
	m := message{Topic: n.Topic, Title: "t3pulse", Body: text}
	if n.Minimal {
		return m, nil
	}
	switch n.Kind {
	case "approval", "question", "input", "completed", "failed":
		m.Title = projectLabel(n.Project) + " · " + provider(n.Provider)
		m.Body = text + " · " + clean(n.Title, "Thread", 720)
		if t3.ValidID(n.Environment) && t3.ValidThreadID(n.Thread) {
			m.Click = "t3code://threads/" + url.QueryEscape(n.Environment) + "/" + url.QueryEscape(n.Thread)
		}
	}
	return m, nil
}
