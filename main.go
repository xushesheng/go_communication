package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strconv"
	"strings"
	"time"

	"com.xsq.goproto/internal/account"
	"com.xsq.goproto/internal/ampcheck"
	"com.xsq.goproto/internal/config"
	"com.xsq.goproto/internal/handler"
	"com.xsq.goproto/internal/i18n"
	"com.xsq.goproto/internal/proto"
	"com.xsq.goproto/internal/store"
	"com.xsq.goproto/internal/udp"
	"com.xsq.goproto/internal/web"
)

func main() {
	cfg := config.Load()
	fmt.Printf("配置: dataDir=%s httpPort=%d\n", cfg.DataDir, cfg.HTTPPort)

	i18n.Load(i18nFS())
	i18n.SetLang("zh")

	accountStore := account.NewStore("config/accounts.json")
	workparamStore := store.NewWorkParamStore(cfg.DataDir)
	if err := workparamStore.EnsureExists(); err != nil {
		fmt.Printf("初始化 workparam.json 失败: %v\n", err)
	}
	freqTableStore := store.NewFreqTableStore(cfg.DataDir)
	thresholdStore := store.NewThresholdConfigStore(cfg.DataDir)
	snrStore := store.NewSnrReportStore()
	businessPortStore := store.NewBusinessPortStore(cfg.DataDir)
	powerCalibrationStore := store.NewPowerCalibrationStore(cfg.DataDir)
	lastSentStore := store.NewLastSentFreqTableStore(cfg.DataDir)
	pendingSetting := store.NewWorkParamPendingSetting()
	operationLog := store.NewOperationLogService(cfg.DataDir)
	cache := udp.NewCache()
	client := udp.NewClient()

	funcMap := template.FuncMap{
		"i18n": i18n.T,
		"js": func(v interface{}) template.JS {
			b, _ := json.Marshal(v)
			return template.JS(b)
		},
	}
	tmpl := template.Must(template.New("").Funcs(funcMap).ParseFS(templatesFS(), "*.html"))

	sessions := web.NewSessionManager()
	webHandler := web.NewHandler(accountStore, workparamStore, sessions, tmpl)
	bizHandler := handler.New(client, workparamStore, cache, freqTableStore, sessions, tmpl, thresholdStore, snrStore, businessPortStore, powerCalibrationStore, lastSentStore, pendingSetting, operationLog)

	mux := http.NewServeMux()
	webHandler.Register(mux)
	bizHandler.Register(mux)

	// 静态资源
	fileServer := http.FileServer(http.FS(staticFS()))
	for _, dir := range []string{"css", "js", "images", "assets", "dropkick", "picture", "webfonts"} {
		mux.Handle("/"+dir+"/", fileServer)
	}

	udpServer := udp.NewServer(cache, snrStore, workparamStore, pendingSetting, operationLog)
	if err := udpServer.Start(); err != nil {
		fmt.Println("UDP 启动失败:", err)
	} else {
		fmt.Println("UDP listening on 3419")
	}

	go func() {
		time.Sleep(500 * time.Millisecond)
		// wangguan 现在先于 S80Test 启动，等 user_amp 真正运行后再做启动自测。
		for !ampcheck.Running() {
			time.Sleep(500 * time.Millisecond)
		}
		selfTest(cfg.HTTPPort)
	}()

	// 定时轮询：协议要求每隔 30 秒下发一次工作参数查询（对应 Java DevMessageScheduler）
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			// user_amp 未运行时暂停轮询，避免向尚未就绪的 AMP 用户程序发送指令。
			if !ampcheck.Running() {
				continue
			}
			frame := proto.BuildCommandFrame(0x01, []byte{0x02})
			client.SendMessage(frame)
			operationLog.Record("(网管下发)", "(系统)", "工作参数轮询查询指令", "操作码=0x01 数据域=0x02(工作参数查询)")
		}
	}()

	port := ":" + strconv.Itoa(cfg.HTTPPort)
	fmt.Println("HTTP listening on " + port)
	if err := http.ListenAndServe(port, langMiddleware(ampGate(mux, sessions, tmpl))); err != nil {
		fmt.Println("HTTP 启动失败:", err)
	}
}

// ampGate 在 user_amp 未运行时执行严格门禁：
// 仅登录/登出、静态资源和 i18n 可用；已登录用户的业务页面只显示自动刷新的等待页；
// 所有业务数据接口与设置接口返回失败 JSON，不进入 handler，也就不会发送 UDP。
// user_amp 运行后每次请求实时放行，无需重启 wangguan。
func ampGate(next http.Handler, sessions *web.SessionManager, tmpl *template.Template) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ampGateBypass(r.URL.Path) || ampcheck.Running() {
			next.ServeHTTP(w, r)
			return
		}
		if isBusinessPage(r.URL.Path) {
			sid, err := r.Cookie("sid")
			if err != nil || sessions.Get(sid.Value) == nil {
				http.Redirect(w, r, "/login", http.StatusFound)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			if err := tmpl.ExecuteTemplate(w, "ampWaiting.html", nil); err != nil {
				fmt.Printf("等待页渲染失败: %v\n", err)
			}
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": i18n.T("amp_not_ready_message"),
		})
	})
}

// ampGateBypass 是等待 user_amp 启动期间仍可访问的登录入口、静态资源和 i18n 资源。
func ampGateBypass(p string) bool {
	switch p {
	case "/", "/login", "/logout", "/i18n/messages.js":
		return true
	}
	for _, prefix := range []string{"/css/", "/js/", "/images/", "/assets/", "/dropkick/", "/picture/", "/webfonts/"} {
		if strings.HasPrefix(p, prefix) {
			return true
		}
	}
	return false
}

// isBusinessPage 判断 GET 请求是否应返回等待页而不是 JSON 错误。
func isBusinessPage(p string) bool {
	switch p {
	case "/index", "/changePassword", "/devMessage", "/userDevMessage", "/systemconfig",
		"/wangluo", "/tuopu", "/equipmanage", "/communication", "/debugtest", "/spectrumscan":
		return true
	}
	return false
}

// langMiddleware 逐请求解析语言（lang 参数 > app_lang cookie > 中文）并设置全局语言。
func langMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lang := "zh"
		if q := r.URL.Query().Get("lang"); q == "en" || q == "zh" {
			lang = q
			http.SetCookie(w, &http.Cookie{Name: "app_lang", Value: q, Path: "/"})
		} else if c, err := r.Cookie("app_lang"); err == nil && c.Value == "en" {
			lang = "en"
		}
		i18n.SetLang(lang)
		next.ServeHTTP(w, r)
	})
}

// selfTest 验证登录会话 + 组帧字节格式 + 会话拦截器。
func selfTest(port int) {
	base := "http://127.0.0.1:" + strconv.Itoa(port)
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	resp, err := client.PostForm(base+"/login", url.Values{"name": {"administer"}, "password": {"administer"}})
	if err != nil {
		fmt.Println("自测登录失败:", err)
		return
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Printf("自测登录: URL=%s HTTP=%d 前120字=%s\n", resp.Request.URL.Path, resp.StatusCode, truncate(string(body), 120))

	r2, _ := client.Get(base + "/devMessage/snapshot")
	b2, _ := io.ReadAll(r2.Body)
	r2.Body.Close()
	var snap map[string]interface{}
	json.Unmarshal(b2, &snap)
	mm, _ := json.Marshal(snap["moduleMetrics"])
	fmt.Printf("自测业务路由(带会话): HTTP=%d moduleMetrics=%s\n", r2.StatusCode, truncate(string(mm), 200))
	tn, _ := json.Marshal(snap["topologyNodes"])
	tl, _ := json.Marshal(snap["topologyLinks"])
	fmt.Printf("自测拓扑: currentNodeId=%v onlineNodeCount=%v connectionCount=%v nodes=%s links=%s\n", snap["currentNodeId"], snap["onlineNodeCount"], snap["connectionCount"], truncate(string(tn), 150), truncate(string(tl), 150))
	fmt.Printf("自测补缺: factoryResetLabel=%v encryptionPasswordValue=%v head=%v mode=%v\n", snap["factoryResetLabel"], snap["encryptionPasswordValue"], snap["head"], snap["mode"])

	r4, _ := client.Get(base + "/changePassword")
	b4, _ := io.ReadAll(r4.Body)
	r4.Body.Close()
	fmt.Printf("自测修改密码页: HTTP=%d 前80字=%s\n", r4.StatusCode, truncate(string(b4), 80))

	r5, _ := client.Get(base + "/ackStatus")
	b5, _ := io.ReadAll(r5.Body)
	r5.Body.Close()
	fmt.Printf("自测ackStatus: %s\n", truncate(string(b5), 150))

	r6, _ := client.Get(base + "/versionStatus")
	b6, _ := io.ReadAll(r6.Body)
	r6.Body.Close()
	fmt.Printf("自测versionStatus: %s\n", truncate(string(b6), 150))

	r7, _ := client.PostForm(base+"/debugtest/modulation", url.Values{"code": {"1"}})
	b7, _ := io.ReadAll(r7.Body)
	r7.Body.Close()
	fmt.Printf("自测命令下发(modulation): %s\n", truncate(string(b7), 80))

	c2 := &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}
	r3, _ := c2.Get(base + "/devMessage/snapshot")
	r3.Body.Close()
	fmt.Printf("自测业务路由(无会话): HTTP=%d (302=拦截成功)\n", r3.StatusCode)

	frame := proto.BuildCommandFrame(0x0A, []byte{0x01})
	fmt.Printf("自测组帧 0x0A payload=01: %X\n", frame)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
