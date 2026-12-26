package i18n

import (
	"fmt"
	"io/fs"
	"strconv"
	"strings"
	"sync"
)

// I18n 对应 Java 的 I18nSupport：按语言返回词条，支持 {0}/{1} 占位替换。
// 完整词条加载在后续阶段（messages_*.properties → json）接入，这里先搭好结构。
var (
	mu       sync.RWMutex
	lang     = "zh"
	messages = map[string]map[string]string{
		"zh": {},
		"en": {},
	}
)

func SetLang(l string) {
	mu.Lock()
	defer mu.Unlock()
	if l == "en" {
		lang = "en"
	} else {
		lang = "zh"
	}
}

// Load 从内嵌 FS 加载 messages_zh/en.properties。
func Load(fsys fs.FS) {
	mu.Lock()
	defer mu.Unlock()
	messages["zh"] = parseProperties(fsys, "messages_zh.properties")
	messages["en"] = parseProperties(fsys, "messages_en.properties")
}

func parseProperties(fsys fs.FS, name string) map[string]string {
	result := map[string]string{}
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return result
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") {
			continue
		}
		idx := strings.Index(line, "=")
		if idx < 0 {
			idx = strings.Index(line, ":")
		}
		if idx < 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		value := unescapeJava(strings.TrimSpace(line[idx+1:]))
		result[key] = value
	}
	return result
}

// unescapeJava 处理 .properties 的 \n \t \uXXXX 转义。
func unescapeJava(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			switch s[i] {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case 'r':
				b.WriteByte('\r')
			case 'u':
				if i+4 < len(s) {
					if v, err := strconv.ParseUint(s[i+1:i+5], 16, 32); err == nil {
						b.WriteRune(rune(v))
						i += 4
					}
				}
			default:
				b.WriteByte(s[i])
			}
		} else {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func Lang() string {
	mu.RLock()
	defer mu.RUnlock()
	return lang
}

// Dict 返回指定语言的完整词条表（前端 JS i18n 用），语言缺失回落到中文。
func Dict(lang string) map[string]string {
	mu.RLock()
	defer mu.RUnlock()
	m, ok := messages[lang]
	if !ok || m == nil {
		m = messages["zh"]
	}
	return m
}

// T 返回当前语言下的词条；缺失时原样返回 key（与 Java 行为一致），支持 {0}/{1} 占位替换。
func T(key string, args ...interface{}) string {
	mu.RLock()
	defer mu.RUnlock()
	v := messages[lang][key]
	if v == "" {
		v = key
	}
	for i, a := range args {
		v = strings.ReplaceAll(v, "{"+strconv.Itoa(i)+"}", toString(a))
	}
	return v
}

func toString(a interface{}) string {
	switch x := a.(type) {
	case string:
		return x
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	default:
		return strconv.Quote(fmt.Sprint(a))
	}
}
