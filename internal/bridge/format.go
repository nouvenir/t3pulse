package bridge

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	"t3pulse/internal/t3"
)

type message struct {
	Topic    string `json:"topic"`
	Title    string `json:"title"`
	Body     string `json:"message"`
	Priority int    `json:"priority,omitempty"`
	Click    string `json:"click,omitempty"`
}

var labels = map[string][2]string{
	"approval":  {"Approval needed", "需要审批"},
	"question":  {"Question", "需要回答"},
	"input":     {"Needs input", "需要你处理"},
	"completed": {"Completed", "已完成"},
	"failed":    {"Failed", "运行失败"},
	"directory": {"Projects", "项目目录"},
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
	return clean(r.Name, "Project", 180)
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

func directory(n Notice, lang string) []message {
	var parts []string
	var part string
	for _, row := range n.Rows {
		line := row.Label(lang) + " · " + row.Topic
		// Bound escaped size too, including titles full of ampersands or quotes.
		encoded, _ := json.Marshal(part + "\n" + line)
		if len(part)+1+len(line) > 3000 || len(encoded) > 7000 {
			parts = append(parts, part)
			part = ""
		}
		if part != "" {
			part += "\n"
		}
		part += line
	}
	if part == "" {
		part = "No active projects"
		if lang == "zh" {
			part = "暂无活跃项目"
		}
	}
	parts = append(parts, part)
	out := make([]message, len(parts))
	for i, body := range parts {
		title := fmt.Sprintf("%s %d/%d · %s", label("directory", lang), i+1, len(parts), n.Created.UTC().Format("2006-01-02 15:04:05 UTC"))
		out[i] = message{Topic: n.Topic, Title: title, Body: body, Priority: 1}
	}
	return out
}

func format(n Notice, lang string) ([]message, error) {
	text := label(n.Kind, lang)
	if text == "" || n.Kind == "shared" || !topicPattern.MatchString(n.Topic) {
		return nil, errors.New("invalid notification")
	}
	if n.Kind == "directory" {
		return directory(n, lang), nil
	}
	m := message{Topic: n.Topic, Title: "t3pulse", Body: text}
	if n.Minimal {
		return []message{m}, nil
	}
	switch n.Kind {
	case "approval", "question", "input", "completed", "failed":
		m.Title = clean(n.Project, "Project", 180) + " · " + provider(n.Provider)
		m.Body = text + " · " + clean(n.Title, "Thread", 720)
		if t3.ValidID(n.Environment) && t3.ValidThreadID(n.Thread) {
			m.Click = "t3code://threads/" + url.QueryEscape(n.Environment) + "/" + url.QueryEscape(n.Thread)
		}
	}
	return []message{m}, nil
}
