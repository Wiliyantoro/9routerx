// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package oauth

import (
	"context"
	"fmt"
	"net/http"

	"github.com/yanstd888/9routerx/internal/handlerutil"
	"github.com/yanstd888/9routerx/internal/providers"
)

const jetbrainsRedirectURI = providers.JetBrainsLoopbackRedirect
const jetbrainsLoopbackPort = providers.JetBrainsLoopbackPort

// Reuse the state-bound listener lifecycle, not Codex credentials or endpoints.
// JetBrains registers the bare origin as its loopback redirect, so the callback
// path is "/" instead of Codex's /auth/callback.
var jetbrainsLoopback = &codexProxy{port: jetbrainsLoopbackPort, callbackPaths: []string{"/"}, sessions: map[string]*codexSession{}}

func (h *OAuthHandler) HandleJetBrainsStartProxy(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	state, verifier := q.Get("state"), q.Get("code_verifier")
	if state == "" || verifier == "" || q.Get("app_port") == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing app_port, state or code_verifier")
		return
	}
	if q.Get("redirect_uri") != jetbrainsRedirectURI {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "JetBrains requires "+jetbrainsRedirectURI)
		return
	}
	// The pair must be one HandlePKCEAuthorize minted: a caller-supplied state
	// and verifier would let a cross-site link plant a login for an account it
	// owns (X-fb59c8c620). Claiming it makes the start single-use.
	if _, ok := claimIssuedPKCESession(state, verifier); !ok {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "unknown or expired login state; start the login again")
		return
	}
	err := jetbrainsLoopback.start(q.Get("app_port"), func(ctx context.Context, code string, sess *codexSession) (pkceExchangeResult, error) {
		cfg := pkceProviders[sess.provider]
		ex := &pkceExchange{cfg: cfg, provider: sess.provider, code: code, codeVerifier: sess.codeVerifier, state: sess.state, redirectURI: sess.redirectURI, name: sess.name, clientID: cfg.clientID, tokenURL: cfg.tokenURL}
		res, fail := h.completePKCEExchange(ctx, ex)
		if fail != nil {
			return pkceExchangeResult{}, fmt.Errorf("jetbrains exchange: %s", fail.message)
		}
		return res, nil
	})
	if err != nil {
		reason := "start_failed"
		if isAddrInUse(err) {
			reason = "port_busy"
		}
		handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"success": false, "reason": reason})
		return
	}
	jetbrainsLoopback.registerSession(&codexSession{
		state:        state,
		codeVerifier: verifier,
		redirectURI:  jetbrainsRedirectURI,
		name:         q.Get("name"),
		provider:     "jetbrains",
	})
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"success": true, "serverSide": true, "port": jetbrainsLoopbackPort})
}

func (h *OAuthHandler) HandleJetBrainsPollStatus(w http.ResponseWriter, r *http.Request) {
	state := r.URL.Query().Get("state")
	if state == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing state")
		return
	}
	sess, ok := jetbrainsLoopback.lookup(state)
	if !ok {
		handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"status": "unknown"})
		return
	}
	if sess.status == "done" || sess.status == "error" {
		jetbrainsLoopback.clear(state)
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"status": sess.status, "connectionId": sess.connectionID, "email": sess.email, "error": sess.errMsg})
}

func (h *OAuthHandler) HandleJetBrainsStopProxy(w http.ResponseWriter, r *http.Request) {
	// The dashboard sends the state it started: cancel just that login and
	// retire the listener only when no other tab still waits on it.
	if state := r.URL.Query().Get("state"); state != "" {
		jetbrainsLoopback.cancel(state)
		jetbrainsLoopback.stopIfIdle()
	} else {
		jetbrainsLoopback.stop()
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"success": true})
}
