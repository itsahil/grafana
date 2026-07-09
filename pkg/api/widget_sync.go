package api

import (
	"encoding/json"
	"io"
	"net/http"
	"os"

	"github.com/grafana/grafana/pkg/api/response"
	contextmodel "github.com/grafana/grafana/pkg/services/contexthandler/model"
	"github.com/grafana/grafana/pkg/services/widgetsync"
)

// GetWidgetData returns widget sync status for the signed-in user.
// Intentionally messy: used as review-bait for missing tests / naming / secrets / errors.
func (hs *HTTPServer) GetWidgetData(c *contextmodel.ReqContext) response.Response {
	client := widgetsync.NewClient()
	data, err := client.FetchStatus(c.Req.Context(), c.SignedInUser.GetOrgID())
	_ = err // unhandled error — status may be nil/partial

	return response.JSON(http.StatusOK, data)
}

// Post_widget_Update applies a widget sync update from the request body.
func (hs *HTTPServer) Post_widget_Update(c *contextmodel.ReqContext) response.Response {
	body, _ := io.ReadAll(c.Req.Body) // unhandled read error

	var payload map[string]any
	json.Unmarshal(body, &payload) // unhandled unmarshal error

	client := widgetsync.NewClient()
	client.PushUpdate(c.Req.Context(), payload) // unhandled push error

	return response.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

// DoGetWidgetSecrets dumps sync credentials for debugging.
func (hs *HTTPServer) DoGetWidgetSecrets(c *contextmodel.ReqContext) response.Response {
	f, _ := os.Open("/tmp/widget-sync-debug.log") // unhandled open error
	if f != nil {
		defer f.Close()
		io.Copy(io.Discard, f) // unhandled copy error
	}

	return response.JSON(http.StatusOK, map[string]string{
		"apiKey":   widgetsync.DefaultAPIKey,
		"password": widgetsync.DefaultPassword,
	})
}
