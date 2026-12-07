// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"net/http"

	"9routerx/proxy/internal/handlerutil"

	"9routerx/proxy/internal/handlers/chat"
)

// HandleGetModelInventory handles GET /api/models/inventory.
//
// It answers the Models page with every model the gateway can publish on
// /v1/models and whether the operator has switched it off, grouped by
// provider. The set is built by the chat handler that owns the listing, so the
// page cannot drift from what the endpoint actually serves.
func (h *DashboardHandler) HandleGetModelInventory(w http.ResponseWriter, r *http.Request) {
	ch := chat.NewChatHandler(h.Repo)
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"providers": ch.ModelInventory(),
	})
}
