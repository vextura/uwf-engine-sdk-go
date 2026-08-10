// Hand-written — NOT generated. `vexctl sdk generate` writes client.go and
// models.go only, so nothing here is clobbered by a regen.

package unified_workflow_go

import "strings"

// EnableLegacyEngineRoutes lets this client talk to workflow-api builds that
// predate the 2026-07-23 /workflows/* -> /definitions/* route rename.
//
// Why this exists: the generated client hard-codes the paths from the current
// Smithy contract. A cluster still running a pre-rename engine answers the old
// paths and 404s the new ones, so every operation fails against a service that
// is otherwise healthy. Observed 2026-08-10 on qazpost, where ListWorkflows
// 404'd on /definitions and ExecuteWorkflow 404'd on its (then wrong) path,
// making the SDK unusable there while raw curl to /api/v1/workflows/* worked.
//
// With this enabled the client always tries the canonical path first and only
// falls back on a 404, so a rolled-forward cluster costs nothing and never
// changes behaviour. Callers targeting only current engines can leave it off.
//
//	c := unified_workflow_go.NewWithEndpoint(endpoint, auth)
//	unified_workflow_go.EnableLegacyEngineRoutes(c)
//
// Remove the call once every cluster you target runs a post-rename engine.
func EnableLegacyEngineRoutes(c *Client) {
	c.transport.SetLegacyPathResolver(legacyEnginePath)
}

// legacyEnginePath maps a canonical path to the pre-rename equivalent.
// Reports false when the path is unchanged across the rename (execution
// lifecycle routes were never renamed, for instance).
func legacyEnginePath(_, path string) (string, bool) {
	// POST /definitions/{id}/execute  ->  /workflows/{id}/execute
	if strings.HasPrefix(path, "/definitions/") && strings.HasSuffix(path, "/execute") {
		return "/workflows/" + strings.TrimSuffix(strings.TrimPrefix(path, "/definitions/"), "/execute") + "/execute", true
	}
	// GET|POST /definitions and GET|DELETE /definitions/{id} -> /workflows...
	if path == "/definitions" {
		return "/workflows", true
	}
	if strings.HasPrefix(path, "/definitions/") {
		return "/workflows/" + strings.TrimPrefix(path, "/definitions/"), true
	}
	return "", false
}
