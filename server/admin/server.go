// admin:后台管理接口
package admin

import (
	"crypto/tls"
	"embed"
	"net/http"
	"net/http/pprof"

	"github.com/arl/statsviz"
	"github.com/bjdgyc/anylink/base"
	"github.com/bjdgyc/anylink/dbdata"
	"github.com/bjdgyc/anylink/pkg/utils"
	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
)

var UiData embed.FS

// StartAdmin 开启服务
func StartAdmin() {

	r := mux.NewRouter()
	r.Use(recoverHttp, authMiddleware, handlers.CompressHandler)
	// 所有路由添加安全头
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			utils.SetSecureHeader(w)
			w.Header().Set("Server", "AnyLinkAdminOpenSource")
			next.ServeHTTP(w, req)
		})
	})

	// 监控检测
	r.HandleFunc("/status.html", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	}).Name("index")

	r.Handle("/", http.RedirectHandler("/ui/", http.StatusFound)).Name("index")
	r.PathPrefix("/ui/").Handler(
		// http.StripPrefix("/ui/", http.FileServer(http.Dir(base.Cfg.UiPath))),
		http.FileServer(http.FS(UiData)),
	).Name("static")
	r.HandleFunc("/base/login", Login).Methods(http.MethodPost).Name("login")

	r.HandleFunc("/set/home", SetHome).Methods(http.MethodGet)
	r.HandleFunc("/set/system", SetSystem).Methods(http.MethodGet)
	r.HandleFunc("/set/soft", SetSoft).Methods(http.MethodGet)
	r.HandleFunc("/set/other", SetOther).Methods(http.MethodGet)
	r.HandleFunc("/set/other/edit", SetOtherEdit).Methods(http.MethodPost)
	r.HandleFunc("/set/other/smtp", SetOtherSmtp).Methods(http.MethodGet)
	r.HandleFunc("/set/other/smtp/edit", SetOtherSmtpEdit).Methods(http.MethodPost)
	r.HandleFunc("/set/other/audit_log", SetOtherAuditLog).Methods(http.MethodGet)
	r.HandleFunc("/set/other/audit_log/edit", SetOtherAuditLogEdit).Methods(http.MethodPost)
	r.HandleFunc("/set/audit/list", SetAuditList).Methods(http.MethodGet)
	r.HandleFunc("/set/audit/export", SetAuditExport).Methods(http.MethodGet)
	r.HandleFunc("/set/audit/act_log_list", UserActLogList).Methods(http.MethodGet)
	r.HandleFunc("/set/other/createcert", CreatCert).Methods(http.MethodPost)
	r.HandleFunc("/set/other/getcertset", GetCertSetting).Methods(http.MethodGet)
	r.HandleFunc("/set/other/customcert", CustomCert).Methods(http.MethodPost)
	r.HandleFunc("/set/client_cert/init_ca", InitClientCA).Methods(http.MethodPost)
	r.HandleFunc("/set/client_cert/generate", GenerateClientCert).Methods(http.MethodPost)
	r.HandleFunc("/set/client_cert/download", DownloadClientP12).Methods(http.MethodGet)
	r.HandleFunc("/set/client_cert/list", GetClientCertList).Methods(http.MethodGet)
	r.HandleFunc("/set/client_cert/changecertstatus", ChangeClientCertStatus).Methods(http.MethodPost)
	// r.HandleFunc("/set/client_cert/enable", EnableClientCert)
	// r.HandleFunc("/set/client_cert/disable", DisableClientCert)
	r.HandleFunc("/set/client_cert/delete", DeleteClientCert).Methods(http.MethodPost)
	r.HandleFunc("/set/client_cert/user_cert_info", UserCertInfo).Methods(http.MethodGet)
	r.HandleFunc("/set/client_cert/unbind_device", UnbindDevice).Methods(http.MethodPost)
	r.HandleFunc("/set/client_cert/update_max_devices", UpdateClientCertMaxDevices).Methods(http.MethodPost)
	r.HandleFunc("/set/client_cert/update_device_binding", UpdateClientCertDeviceBinding).Methods(http.MethodPost)

	r.HandleFunc("/user/list", UserList).Methods(http.MethodGet)
	r.HandleFunc("/user/detail", UserDetail).Methods(http.MethodGet)
	r.HandleFunc("/user/set", UserSet).Methods(http.MethodPost)
	r.HandleFunc("/user/uploaduser", UserUpload).Methods(http.MethodPost)
	r.HandleFunc("/user/del", UserDel).Methods(http.MethodPost)
	r.HandleFunc("/user/online", UserOnline).Methods(http.MethodGet)
	r.HandleFunc("/user/offline", UserOffline).Methods(http.MethodPost)
	r.HandleFunc("/user/reline", UserReline).Methods(http.MethodPost)
	r.HandleFunc("/user/otp_qr", UserOtpQr).Methods(http.MethodGet)
	r.HandleFunc("/user/ip_map/list", UserIpMapList).Methods(http.MethodGet)
	r.HandleFunc("/user/ip_map/detail", UserIpMapDetail).Methods(http.MethodGet)
	r.HandleFunc("/user/ip_map/set", UserIpMapSet).Methods(http.MethodPost)
	r.HandleFunc("/user/ip_map/del", UserIpMapDel).Methods(http.MethodPost)
	r.HandleFunc("/user/policy/list", PolicyList).Methods(http.MethodGet)
	r.HandleFunc("/user/policy/detail", PolicyDetail).Methods(http.MethodGet)
	r.HandleFunc("/user/policy/set", PolicySet).Methods(http.MethodPost)
	r.HandleFunc("/user/policy/del", PolicyDel).Methods(http.MethodPost)
	r.HandleFunc("/user/reset/forgotPassword", ForgotPassword).Methods(http.MethodPost).Name("forgot_password")
	r.HandleFunc("/user/reset/resetPassword", ResetPassword).Methods(http.MethodPost).Name("reset_password")
	r.HandleFunc("/user/batch/send_email", UserBatchSendEmail).Methods(http.MethodPost)
	r.HandleFunc("/user/batch/delete", UserBatchDelete).Methods(http.MethodPost)

	r.HandleFunc("/group/list", GroupList).Methods(http.MethodGet)
	r.HandleFunc("/group/names", GroupNames).Methods(http.MethodGet)
	r.HandleFunc("/group/names_ids", GroupNamesIds).Methods(http.MethodGet)
	r.HandleFunc("/group/detail", GroupDetail).Methods(http.MethodGet)
	r.HandleFunc("/group/set", GroupSet).Methods(http.MethodPost)
	r.HandleFunc("/group/del", GroupDel).Methods(http.MethodPost)
	r.HandleFunc("/group/auth_login", GroupAuthLogin).Methods(http.MethodPost)
	r.HandleFunc("/group/saveldapusers", SaveLdapUsers).Methods(http.MethodPost)

	r.HandleFunc("/statsinfo/list", StatsInfoList).Methods(http.MethodGet)
	r.HandleFunc("/locksinfo/list", GetLocksInfo).Methods(http.MethodGet)
	r.HandleFunc("/locksinfo/unlok", UnlockUser).Methods(http.MethodPost)

	// pprof
	if base.Cfg.Pprof {
		r.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline).Name("debug")
		r.HandleFunc("/debug/pprof/profile", pprof.Profile).Name("debug")
		r.HandleFunc("/debug/pprof/symbol", pprof.Symbol).Name("debug")
		r.HandleFunc("/debug/pprof/trace", pprof.Trace).Name("debug")
		r.HandleFunc("/debug/pprof", location("/debug/pprof/")).Name("debug")
		r.PathPrefix("/debug/pprof/").HandlerFunc(pprof.Index).Name("debug")
		// statsviz
		srv, _ := statsviz.NewServer() // Create server or handle error
		r.Path("/debug/statsviz/ws").Name("debug").HandlerFunc(srv.Ws())
		r.PathPrefix("/debug/statsviz/").Name("debug").Handler(srv.Index())
	}

	base.Info("Listen admin", base.Cfg.AdminAddr)

	// 修复 CVE-2016-2183
	cipherSuites := tls.CipherSuites()
	selectedCipherSuites := make([]uint16, 0, len(cipherSuites))
	for _, s := range cipherSuites {
		selectedCipherSuites = append(selectedCipherSuites, s.ID)
	}

	// 设置tls信息
	tlsConfig := &tls.Config{
		NextProtos:   []string{"http/1.1"},
		MinVersion:   tls.VersionTLS12,
		CipherSuites: selectedCipherSuites,
		GetCertificate: func(chi *tls.ClientHelloInfo) (*tls.Certificate, error) {
			return dbdata.GetCertificateBySNI(chi.ServerName)
		},
	}
	srv := &http.Server{
		Addr:      base.Cfg.AdminAddr,
		Handler:   r,
		TLSConfig: tlsConfig,
		ErrorLog:  base.GetServerLog(),
	}
	err := srv.ListenAndServeTLS("", "")
	if err != nil {
		base.Fatal(err)
	}
}

func location(url string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", url)
		w.WriteHeader(http.StatusFound)
	}
}
