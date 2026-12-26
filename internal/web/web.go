package web

import (
	"crypto/rand"
	"encoding/hex"
	"html/template"
	"net/http"
	"sync"

	"com.xsq.goproto/internal/account"
	"com.xsq.goproto/internal/i18n"
	"com.xsq.goproto/internal/store"
)

// SessionManager 对应 Java 的 SessionManager：cookie sid → 会话属性 map。
type SessionManager struct {
	mu       sync.Mutex
	sessions map[string]map[string]string
}

func NewSessionManager() *SessionManager {
	return &SessionManager{sessions: map[string]map[string]string{}}
}

func (m *SessionManager) Create(role, username string) string {
	b := make([]byte, 16)
	rand.Read(b)
	sid := hex.EncodeToString(b)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessions[sid] = map[string]string{"loginRole": role, "loginUser": username}
	return sid
}

func (m *SessionManager) Get(sid string) map[string]string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sessions[sid]
}

func (m *SessionManager) Delete(sid string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.sessions, sid)
}

// Handler 对应 Java 的 LoginHandler：登录/首页/登出。
type Handler struct {
	account   *account.Store
	workparam *store.WorkParamStore
	sessions  *SessionManager
	templates *template.Template
}

func NewHandler(a *account.Store, w *store.WorkParamStore, s *SessionManager, tmpl *template.Template) *Handler {
	return &Handler{account: a, workparam: w, sessions: s, templates: tmpl}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/", h.login)
	mux.HandleFunc("/login", h.login)
	mux.HandleFunc("/index", h.index)
	mux.HandleFunc("/logout", h.logout)
	mux.HandleFunc("/changePassword", h.changePassword)
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	msg := ""
	if r.Method == http.MethodPost {
		name := r.FormValue("name")
		password := r.FormValue("password")
		role := h.account.Authenticate(name, password)
		if role != "" {
			sid := h.sessions.Create(role, name)
			http.SetCookie(w, &http.Cookie{Name: "sid", Value: sid, Path: "/", HttpOnly: true})
			http.Redirect(w, r, "/index", http.StatusFound)
			return
		}
		msg = "用户名或密码错误"
	}
	h.templates.ExecuteTemplate(w, "login.html", map[string]interface{}{"msg": msg})
}

func (h *Handler) index(w http.ResponseWriter, r *http.Request) {
	sid, _ := r.Cookie("sid")
	sess := h.sessions.Get(sid.Value)
	if sess == nil {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	role := sess["loginRole"]
	model := map[string]interface{}{
		"username": sess["loginUser"],
		"roleName": roleName(role),
	}
	tmpl := "index.html"
	if role == account.RoleUser {
		tmpl = "userIndex.html"
	}
	h.templates.ExecuteTemplate(w, tmpl, model)
}

func roleName(role string) string {
	if role == account.RoleAdmin {
		return "管理员"
	}
	return "普通用户"
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	if sid, err := r.Cookie("sid"); err == nil {
		h.sessions.Delete(sid.Value)
	}
	http.Redirect(w, r, "/login", http.StatusFound)
}

// changePassword 对应 Java LoginController.changePassword：修改当前角色密码。
func (h *Handler) changePassword(w http.ResponseWriter, r *http.Request) {
	sid, _ := r.Cookie("sid")
	sess := h.sessions.Get(sid.Value)
	if sess == nil {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	role := sess["loginRole"]
	model := map[string]interface{}{
		"roleName": h.account.GetRoleDisplayName(role),
		"username": h.account.GetUsernameByRole(role),
	}
	if r.Method == http.MethodPost {
		currentPassword := r.FormValue("currentPassword")
		newPassword := r.FormValue("newPassword")
		confirmPassword := r.FormValue("confirmPassword")
		switch {
		case newPassword != confirmPassword:
			model["msg"] = i18n.T("the_two_entered_new_passwords_do_not_match")
		case len(newPassword) < 4:
			model["msg"] = i18n.T("the_new_password_must_be_at_least_4_charac")
		case newPassword == currentPassword:
			model["msg"] = i18n.T("the_new_password_cannot_be_the_same_as_the")
		case !h.account.ChangePassword(role, currentPassword, newPassword):
			model["msg"] = i18n.T("current_password_is_incorrect")
		default:
			h.sessions.Delete(sid.Value)
			model["successMsg"] = i18n.T("password_modified_successfully_please_log")
			model["redirectToLogin"] = true
		}
	}
	h.templates.ExecuteTemplate(w, "changePassword.html", model)
}
