package mw

import "net/http"

var publicRoutes = map[string]struct{}{
	http.MethodPost + " /api/asset/upload":             {},
	http.MethodGet + " /api/auth/getCaptcha":           {},
	http.MethodPost + " /api/auth/login":               {},
	http.MethodPost + " /api/auth/refresh":             {},
	http.MethodPost + " /api/auth/verification/create": {},
	http.MethodPost + " /api/auth/verification/verify": {},
	http.MethodGet + " /api/checkin/template":          {},
	http.MethodGet + " /api/checkin/state":             {},
	http.MethodGet + " /api/checkin/qrcode":            {},
	http.MethodPost + " /api/checkin/session":          {},
	http.MethodPost + " /api/checkin/submit":           {},
	http.MethodPost + " /api/checkin/precheck":         {},
	http.MethodGet + " /api/org/companies":             {},
	http.MethodGet + " /api/ws":                        {},
}

func isPublicRoute(method, path string) bool {
	_, exists := publicRoutes[method+" "+path]
	return exists
}
