package agent

import (
	"encoding/json"
	"fmt"

	"github.com/Autumn-27/artex/db"
	actool "github.com/Autumn-27/norma/tool"
)

const findingIDGuidance = "\n\n**Finding ID Convention**: finding_id is the standalone finding record ID; finding_node_id is the exploration node ID. list_findings / list_task_findings / node_detail / get_task_node_detail keep id as the exploration node ID — read the standalone ID from finding_id in the same response. get_finding_traffic / bind_finding_traffic take the standalone finding_id. The legacy update_finding_report finding_id parameter still takes finding_node_id. Do not pass the number from the first line of report_finding to evidence tools, and do not guess other IDs after an ID error."

// The server supplies the persisted setting. A missing setting/host is off.
// Consulted at assembly and again on writes so an already-running session
// cannot keep binding after the user switches the feature off.
var FindingTrafficBindingEnabled func() bool

func findingTrafficBindingEnabled() bool {
	return FindingTrafficBindingEnabled != nil && FindingTrafficBindingEnabled()
}

// Applied after ToolResolve: user descriptions and prompts remain intact, while
// all actual reporters (including Planner and custom chat agents) see the same
// API contract. Disabled/unbound tools are never reintroduced here.
func findingWorkflowTools(agentKey string, tools []actool.CoreTool) ([]actool.CoreTool, string) {
	if !findingTrafficBindingEnabled() {
		out := make([]actool.CoreTool, 0, len(tools))
		for _, tool := range tools {
			if tool.Name() == "bind_finding_traffic" {
				continue
			}
			if agentKey == "reporter" && (tool.Name() == "traffic_search" || tool.Name() == "traffic_get" || tool.Name() == "traffic_blob") {
				continue
			}
			switch tool.Name() {
			case "report_finding", "add_hint", "add_task_hint":
				// Work on a copy: toggling back on must restore the original schema.
				raw, _ := json.Marshal(tool.InputSchema())
				var schema map[string]any
				if json.Unmarshal(raw, &schema) == nil {
					stripTrafficParameters(schema)
					tool = DecorateTool(tool, tool.Description(), schema)
				}
			}
			out = append(out, tool)
		}
		return out, ""
	}
	out := append([]actool.CoreTool(nil), tools...)
	has := map[string]bool{}
	for i, tool := range out {
		has[tool.Name()] = true
		note := ""
		switch tool.Name() {
		case "report_finding":
			note = "\nBy default, the Reporter agent verifies and binds traffic before writing the report. The reporter should keep verification commands, key output, and any existing real traffic IDs with their roles in evidence so the Reporter agent can verify against execution records; no extra traffic lookup is needed solely for binding. Explicit immediate binding is still supported: traffic_refs or evidence_hint_id accepts verified references (the latter reads structured references from the specified hint in this task); if any reference is invalid, the entire report_finding call fails. Not needed for TCP or traffic-less findings. Returns finding_id (standalone record) and finding_node_id (exploration node)."
		case "add_hint", "add_task_hint":
			note = "\nWhen handing off a confirmed vulnerability, preserve verified traffic IDs, roles, notes, and order in traffic_refs of the corresponding hint (top-level for single, inside each hints element for batch), and explain in text which specific vulnerability it proves. Do not hand off text alone and drop existing traffic references. Unverified candidates must not be passed as evidence."
		case "get_finding_traffic", "bind_finding_traffic", "list_findings", "list_task_findings", "node_detail", "get_task_node_detail", "update_finding_report":
			note = findingIDGuidance
		}
		if note != "" {
			out[i] = DecorateTool(tool, tool.Description()+note, tool.InputSchema())
		}
	}
	guidance := ""
	if has["report_finding"] || has["add_task_hint"] || has["add_hint"] {
		guidance = "\n\n**Traffic Evidence Handoff (Optional)**: Automatic binding is performed by default by the Reporter agent after the finding is stored and before writing the report. Submitters should keep verification commands, key output, and any existing real traffic IDs with their roles in evidence, and include intent_id in task runs so the Reporter agent can trace them; do not query traffic solely for binding. When Auto / Planner reports on behalf of an executor, do not drop the executor's existing references. add_hint / add_task_hint can hand off via traffic_refs; explicit immediate binding via report_finding's traffic_refs / evidence_hint_id remains supported. For TCP or traffic-less findings, record normally without guessing IDs or re-probing solely to capture traffic."
		if has["add_task_hint"] && !has["add_hint"] {
			guidance += "\nIn platform chat without a task context, do not call report_finding directly; hand off to the existing target task via add_task_hint so the task agent records it, and verify the result with list_task_findings."
		}
		if has["prove_goal"] || has["goal_met"] {
			guidance += "\nBefore marking a goal as met, complete reporting/handoff of existing evidence. Do not end the task or cancel Workers while evidence handoff is still pending just because a text finding was recorded; if there is no traffic, do not wait or force traffic capture."
		}
	}
	if has["update_finding_report"] && has["bind_finding_traffic"] && has["get_finding_traffic"] {
		guidance += "\n\n**Pre-Report Auto-Association (Enabled)**: You are responsible for verifying and binding traffic for this triggered finding before writing the report. First obtain the explicit finding_id and finding_node_id from the report_finding JSON response or get_task_node_detail / list_task_findings. Read the finding details, the execution records of the corresponding intent, and the existing evidence list, prioritizing real IDs handed off by the submitter. If verification was HTTP and traffic tools are available, filter candidates with traffic_search and verify each request/response with traffic_get to confirm it supports the finding; domain and time are for filtering only and do not prove attribution. Bind confirmed evidence in reproduction order using bind_finding_traffic(finding_id, traffic_refs), choosing baseline / proof / verification / supporting and noting its purpose. Operate only on this finding; do not create duplicate findings or re-probe the target. After binding succeeds, call get_finding_traffic again to get the latest version, read the required body, and pass that actual version as evidence_version to update_finding_report (whose finding_id parameter still uses finding_node_id). Existing bindings do not need to be appended again. For TCP, uncaptured traffic, unavailable tools, or no exact match, skip auto-binding, write the report normally based on text/command evidence, and explain the reason — never guess IDs to pad traffic. If binding fails, do not claim success; keep existing evidence and explain in the report why binding failed."
	}
	if guidance != "" || has["get_finding_traffic"] || has["update_finding_report"] {
		guidance += findingIDGuidance
	}
	return out, guidance
}

func stripTrafficParameters(schema map[string]any) {
	props, _ := schema["properties"].(map[string]any)
	delete(props, "traffic_refs")
	delete(props, "evidence_hint_id")
	if required, ok := schema["required"].([]any); ok {
		kept := required[:0]
		for _, key := range required {
			if key != "traffic_refs" && key != "evidence_hint_id" {
				kept = append(kept, key)
			}
		}
		schema["required"] = kept
	}
	if hints, ok := props["hints"].(map[string]any); ok {
		if items, ok := hints["items"].(map[string]any); ok {
			stripTrafficParameters(items)
		}
	}
}

// HintTrafficSchema is shared by the task-local and cross-task hint tools.
func HintTrafficSchema() map[string]any {
	return map[string]any{"type": "array", "description": "Optional: verified traffic references corresponding to the specific vulnerability in this hint, preserving order; after handoff, report_finding can pass evidence_hint_id to carry these references.", "items": obj(map[string]any{"traffic_id": str("Real traffic ID"), "role": str("baseline / proof / verification / supporting"), "note": str("What conclusion this traffic supports")}, "traffic_id")}
}

func (t *ToolSet) findingRefsFromHint(hintID int64, explicit []db.TrafficRef) ([]db.TrafficRef, error) {
	if hintID <= 0 {
		return db.NormalizeTrafficRefs(explicit)
	}
	n, err := t.ts.GetNode(hintID) // local store only: inherited hints cannot supply evidence
	if err != nil {
		return nil, err
	}
	if n == nil || n.Kind != db.KindHint {
		return nil, fmt.Errorf("evidence_hint_id=%d must be a hint node of the current task (inherited hints cannot be used directly for binding)", hintID)
	}
	var payload struct {
		Refs []db.TrafficRef `json:"traffic_refs"`
	}
	if err := json.Unmarshal(n.Payload, &payload); err != nil {
		return nil, err
	}
	return db.NormalizeTrafficRefs(append(append([]db.TrafficRef{}, explicit...), payload.Refs...))
}
