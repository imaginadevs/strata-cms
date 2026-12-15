package rest

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	httpMiddleware "github.com/imaginacolombia/cms/internal/adapters/http/middleware"
	postgresrepo "github.com/imaginacolombia/cms/internal/adapters/persistence/postgres"
	auditdomain "github.com/imaginacolombia/cms/internal/core/domain/audit"
	"github.com/imaginacolombia/cms/internal/core/domain/tenant"
	userdomain "github.com/imaginacolombia/cms/internal/core/domain/user"
	"github.com/imaginacolombia/cms/internal/infrastructure/logger"
)

// maxSiteScriptBytes caps each snippet. Real tags (GTM, GA4, Ads, Meta Pixel,
// Hotjar, Clarity…) are a few KB; the cap keeps a paste accident from bloating
// every page of the site and the tenant's settings row.
const maxSiteScriptBytes = 64 * 1024

// MountSiteScripts exposes the tenant's tracking/analytics snippets.
//
//   - GET  /api/site-scripts — any authenticated principal of the tenant
//     (admin users, client roles, and the website's API token whatever its
//     policies). The snippets are public by design: they are printed in every
//     page of the site, so they need no read permission.
//   - PUT  /api/site-scripts — requires cms_site_scripts:update, so a client
//     role can be granted it without access to the rest of the tenant config.
func MountSiteScripts(r chi.Router, repos *postgresrepo.Repos, log *logger.Logger) {
	h := &siteScriptsHandler{repos: repos, log: log}
	r.Get("/site-scripts", h.get)
	r.With(httpMiddleware.RequirePermission(repos.Permission, userdomain.VirtualSiteScripts, userdomain.ActionUpdate)).
		Put("/site-scripts", h.update)
}

type siteScriptsHandler struct {
	repos *postgresrepo.Repos
	log   *logger.Logger
}

func (h *siteScriptsHandler) get(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := httpMiddleware.TenantIDFromCtx(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "tenant not resolved")
		return
	}
	t, err := h.repos.Tenant.GetByID(r.Context(), tenantID)
	if err != nil || t == nil {
		writeError(w, http.StatusNotFound, "tenant not found")
		return
	}
	// Sites cache this briefly; never let a shared cache keep it.
	w.Header().Set("Cache-Control", "private, no-cache")
	writeJSON(w, http.StatusOK, t.Settings.SiteScripts)
}

func (h *siteScriptsHandler) update(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := httpMiddleware.TenantIDFromCtx(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "tenant not resolved")
		return
	}

	var body struct {
		Head *string `json:"head"`
		Body *string `json:"body"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4*maxSiteScriptBytes)
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	if body.Head == nil && body.Body == nil {
		writeError(w, http.StatusBadRequest, "head or body is required")
		return
	}
	for _, v := range []*string{body.Head, body.Body} {
		if v != nil && len(*v) > maxSiteScriptBytes {
			writeError(w, http.StatusRequestEntityTooLarge, "each snippet is limited to 64 KB")
			return
		}
	}

	t, err := h.repos.Tenant.GetByID(r.Context(), tenantID)
	if err != nil || t == nil {
		writeError(w, http.StatusNotFound, "tenant not found")
		return
	}
	old := t.Settings.SiteScripts

	next := old
	if body.Head != nil {
		next.Head = normalizeSnippet(*body.Head)
	}
	if body.Body != nil {
		next.Body = normalizeSnippet(*body.Body)
	}
	now := time.Now().UTC()
	next.UpdatedAt = &now
	t.Settings.SiteScripts = next

	if err := h.repos.Tenant.Update(r.Context(), t); err != nil {
		h.log.Errorw("site scripts update failed", "err", err)
		writeError(w, http.StatusInternalServerError, "update failed")
		return
	}

	tid := tenantID.String()
	recordAuditCtx(r.Context(), h.repos, h.log, r, userdomain.VirtualSiteScripts, &tid,
		auditdomain.OperationUpdate, siteScriptsSnapshot(old), siteScriptsSnapshot(next))

	writeJSON(w, http.StatusOK, next)
}

// normalizeSnippet trims surrounding whitespace and unifies line endings, so
// an empty-looking field is stored as "" and the site prints nothing.
func normalizeSnippet(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.TrimSpace(s)
}

func siteScriptsSnapshot(s tenant.SiteScripts) map[string]any {
	return map[string]any{"head": s.Head, "body": s.Body}
}
