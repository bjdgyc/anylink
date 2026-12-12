package admin

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bjdgyc/anylink/base"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
)

func newJwtForTest(t *testing.T) string {
	t.Helper()
	base.Cfg.JwtSecret = "csrf-test-jwt-secret"
	token, err := SetJwtData(map[string]interface{}{"admin_user": base.Cfg.AdminUser}, time.Now().Add(time.Hour).Unix())
	assert.NoError(t, err)
	return token
}

// protectedRouter 构造一个应用了 authMiddleware 的最小路由，模拟受保护的状态变更接口。
func protectedRouter() *mux.Router {
	r := mux.NewRouter()
	r.Use(authMiddleware)
	r.HandleFunc("/user/del", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}).Name("user_del")
	return r
}

// TestCSRFProtection 验证 CSRF 防护：仅凭 Cookie 的跨站状态变更请求被拒绝；
// 同源请求、使用 Jwt 头的请求以及安全的 GET 请求不受影响。
func TestCSRFProtection(t *testing.T) {
	base.Test()
	base.Cfg.AdminUser = "admin"
	token := newJwtForTest(t)
	router := protectedRouter()

	t.Run("CrossSiteCookiePostRejected", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "http://admin.local/user/del?id=1", nil)
		req.Host = "admin.local"
		req.AddCookie(&http.Cookie{Name: "jwt", Value: token})
		req.Header.Set("Origin", "http://evil.example")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusForbidden, w.Code)
	})

	t.Run("CrossSiteCookiePostWithoutOriginAllowedPrimaryDefenseIsSameSite", func(t *testing.T) {
		// 浏览器跨站 POST 总会携带 Origin，SameSite=Strict Cookie 也不会跨站发送。
		// 缺少 Origin/Referer 视为非浏览器客户端请求而放行。
		req := httptest.NewRequest(http.MethodPost, "http://admin.local/user/del?id=1", nil)
		req.Host = "admin.local"
		req.AddCookie(&http.Cookie{Name: "jwt", Value: token})
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("SameOriginCookiePostAllowed", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "http://admin.local/user/del?id=1", nil)
		req.Host = "admin.local"
		req.AddCookie(&http.Cookie{Name: "jwt", Value: token})
		req.Header.Set("Origin", "http://admin.local")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("JwtHeaderPostAllowedWithoutOrigin", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "http://admin.local/user/del?id=1", nil)
		req.Host = "admin.local"
		req.Header.Set("Jwt", token)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("CrossSiteGetAllowedByMiddleware", func(t *testing.T) {
		// 中间件不拦截安全的 GET 方法，CSRF 主要依赖状态变更接口强制 POST 来防御。
		req := httptest.NewRequest(http.MethodGet, "http://admin.local/user/del?id=1", nil)
		req.Host = "admin.local"
		req.AddCookie(&http.Cookie{Name: "jwt", Value: token})
		req.Header.Set("Origin", "http://evil.example")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("NoTokenRejected", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "http://admin.local/user/del?id=1", nil)
		req.Host = "admin.local"
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestIsSameOriginRequest(t *testing.T) {
	base.Cfg.AdminUser = "admin"
	tests := []struct {
		name    string
		host    string
		origin  string
		referer string
		want    bool
	}{
		{"same origin", "admin.local", "https://admin.local", "", true},
		{"different host", "admin.local", "https://evil.example", "", false},
		{"different scheme ignored", "admin.local", "http://admin.local", "", true},
		{"null origin", "admin.local", "null", "", false},
		{"referer fallback same", "admin.local", "", "https://admin.local/ui/", true},
		{"referer fallback different", "admin.local", "", "https://evil.example/x", false},
		{"missing origin and referer", "admin.local", "", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "https://admin.local/user/del", nil)
			req.Host = tt.host
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			if tt.referer != "" {
				req.Header.Set("Referer", tt.referer)
			}
			assert.Equal(t, tt.want, isSameOriginRequest(req))
		})
	}
}
