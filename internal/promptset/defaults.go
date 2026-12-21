package promptset

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
)

// Entry is one compiled default prompt.
type Entry struct {
	ID         string
	Text       string
	ShippedRev string
}

var catalog = []Entry{
	{
		ID:   IDDailyActivity,
		Text: "You are summarizing a day of AI agent activity. Provide a concise markdown summary of what was accomplished, key decisions made, and notable patterns. Group by project if multiple projects are present.\n",
	},
	{
		ID:   IDAgentAnalysis,
		Text: "You are analyzing AI agent sessions. Provide deeper analysis of patterns, effectiveness, and suggestions for improving CLAUDE.md or agent workflows. Focus on actionable insights.\n",
	},
	{
		ID: IDToolEffectivenessIntro,
		Text: "You are assessing how the tool calls in one AI agent session served its task. " +
			"Reply with only a JSON object of this shape and no other text: ",
	},
	{
		ID:   IDToolEffectivenessCitationLead,
		Text: "Each conclusion cites the message ordinals that support it in \"ordinals\", and names the exact call in \"calls\" when a message holds several. ",
	},
	{
		ID: IDToolEffectivenessGuidance,
		Text: "An empty result can be useful evidence; a call with status completed and an empty result finished without output, as a silent command does. " +
			"A successful tool call does not prove the task succeeded. " +
			"Answer unknown when the evidence is insufficient, including inputs or results marked cut, not retained, or not recorded. " +
			"Do not assign session cost, tokens, or time to a single tool.\n",
	},
	{
		ID:   IDToolCorrectionPrefix,
		Text: "\n## Correction\n\nYour previous reply was rejected: ",
	},
	{
		ID:   IDToolCorrectionSuffix,
		Text: "\nReply again with the complete JSON object, corrected.\n",
	},
	{ID: IDCannedIntro, Text: "You are generating an opt-in AI recommendation for agentsview.\n"},
	{
		ID:   IDCannedScope,
		Text: "Use only the deterministic aggregate JSON supplied below. Do not inspect or infer from raw transcripts. ",
	},
	{
		ID:   IDCannedUserFocus,
		Text: "Use this only to prioritize within the fixed template and supplied aggregates: ",
	},
	{ID: IDCannedRuleCount, Text: "- Include 1 to 5 recommendations.\n"},
	{ID: IDCannedRuleRiskCount, Text: "- Include at most 4 risks.\n"},
	{ID: IDCannedRuleConcise, Text: "- Keep fields concise and action-oriented.\n"},
	{
		ID:   IDCannedRuleWeakEvidence,
		Text: "- If evidence is weak or empty, lower confidence and say what deterministic data is missing.\n\n",
	},
	{ID: IDCannedContextHeader, Text: "Context setup template rules:\n"},
	{
		ID:   IDCannedContextOptionalPressure,
		Text: "- Treat context pressure as an optional signal, not a required finding.\n",
	},
	{
		ID:   IDCannedContextPressureUnavailable,
		Text: "- Context pressure coverage is zero or unavailable for this request; do not make pressure-related recommendations or risks.\n",
	},
	{
		ID:   IDCannedContextMissingPressure,
		Text: "- Do not use missing context pressure telemetry as the main recommendation. Prefer compactions, mid-task compactions, missing code context, spec-driven starts, and prompt maturity signals when those aggregates are present.\n",
	},
	{
		ID:   IDCannedContextWeakEvidence,
		Text: "- If no non-pressure context setup signals are present, set confidence to low and state that deterministic context setup evidence is weak.\n",
	},
	{
		ID:   IDCannedContextPressurePresent,
		Text: "- Context pressure coverage is present; pressure conclusions must cite the aggregate pressure fields and stay proportional to the covered session count.\n",
	},
	{ID: IDCannedFrictionHeader, Text: "Friction review template rules:\n"},
	{
		ID:   IDCannedFrictionNoTracker,
		Text: "- Do not propose filing, closing, reopening, or editing tracker issues.\n",
	},
	{
		ID:   IDCannedFrictionCite,
		Text: "- Cite friction:pattern:NN refs for pattern-specific recommendations and friction:p0_alerts for tools failing across sessions.\n",
	},
	{
		ID:   IDCannedFrictionKinds,
		Text: "- frustration (user frustration markers) and interruption (user-interrupted turns) are detector kinds of their own; weigh them like corrections and deferrals respectively.\n",
	},
	{
		ID:   IDCannedFrictionFrustration,
		Text: "- Frustration pattern titles are withheld because they quote the user; reason about them from kind and counts only, and never guess their wording.\n",
	},
	{
		ID:   IDCannedFrictionDiagnostics,
		Text: "- diagnostics are failures that tools outside agent sessions reported, grouped by source and message with counts; cite friction:diagnostics for them and never treat them as P0 alerts.\n",
	},
	{
		ID:   IDCannedFrictionRecurring,
		Text: "- Prefer recurring patterns (recurring=true) over first-seen ones when their counts are similar.\n\n",
	},
	{ID: CannedTitleID("prompt_maturity_review"), Text: "Prompt Maturity Review", ShippedRev: "2026-05-26"},
	{
		ID: CannedFocusID("prompt_maturity_review"),
		Text: "Review prompt maturity using only the supplied deterministic aggregates and Coach-derived prompt maturity summary. " +
			"Focus on missing constraints, unclear starts, repeated asks, success criteria, and verification gaps.",
		ShippedRev: "2026-05-26",
	},
	{ID: CannedTitleID("context_setup_review"), Text: "Context Setup Review", ShippedRev: "2026-05-27"},
	{
		ID: CannedFocusID("context_setup_review"),
		Text: "Review context setup using only the supplied deterministic aggregates and Coach-derived spec/context signals. " +
			"Focus on compactions, mid-task context loss, spec-driven starts, missing code context, and context pressure when pressure data is available.",
		ShippedRev: "2026-05-27",
	},
	{ID: CannedTitleID("workflow_hygiene_review"), Text: "Workflow Hygiene Review", ShippedRev: "2026-05-26"},
	{
		ID: CannedFocusID("workflow_hygiene_review"),
		Text: "Review workflow hygiene using only the supplied deterministic aggregates and Coach-derived intent/workflow summary. " +
			"Focus on outcomes, abandonment, retries, repeated workflows, compactions, and sessions likely needing tighter loops.",
		ShippedRev: "2026-05-26",
	},
	{ID: CannedTitleID("tool_reliability_review"), Text: "Tool Reliability Review", ShippedRev: "2026-05-26"},
	{
		ID: CannedFocusID("tool_reliability_review"),
		Text: "Diagnose tool reliability using only the supplied deterministic aggregates. " +
			"Focus on failure signals, retries, edit churn, and likely process or environment causes.",
		ShippedRev: "2026-05-26",
	},
	{ID: CannedTitleID("model_cost_review"), Text: "Model and Cost Hygiene Review", ShippedRev: "2026-05-26"},
	{
		ID: CannedFocusID("model_cost_review"),
		Text: "Review model and cost hygiene using only the supplied deterministic aggregates. " +
			"Focus on token mix, cache behavior, expensive sessions, and cost controls.",
		ShippedRev: "2026-05-26",
	},
	{ID: CannedTitleID("instruction_opportunity_review"), Text: "Instruction Opportunity Review", ShippedRev: "2026-05-26"},
	{
		ID: CannedFocusID("instruction_opportunity_review"),
		Text: "Suggest instruction, skill, or process improvements using only the supplied deterministic aggregates and Coach-derived repeated workflow clusters. " +
			"Label every suggestion as a draft opportunity, not a confirmed policy or installed skill.",
		ShippedRev: "2026-05-26",
	},
	{ID: CannedTitleID("friction_review"), Text: "Friction Review", ShippedRev: "2026-09-22"},
	{
		ID: CannedFocusID("friction_review"),
		Text: "Summarize one Friction Log digest using only the supplied deterministic digest summary, pattern titles and counts, P0 alerts, and diagnostic groups. " +
			"Focus on which friction patterns recur, which tools fail across sessions, and which process, instruction, or environment changes would reduce them.",
		ShippedRev: "2026-09-22",
	},
}

var catalogByID map[string]Entry

func init() {
	catalogByID = make(map[string]Entry, len(catalog))
	for i, entry := range catalog {
		if entry.ShippedRev == "" {
			sum := sha256.Sum256([]byte(entry.Text))
			entry.ShippedRev = hex.EncodeToString(sum[:])[:12]
			catalog[i] = entry
		}
		catalogByID[entry.ID] = entry
	}
}

// Catalog returns the compiled default prompts in ID order.
func Catalog() []Entry {
	out := append([]Entry(nil), catalog...)
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Default returns the compiled text for id, or empty when id is unknown.
func Default(id string) string {
	return catalogByID[id].Text
}

// ShippedRev returns the compiled revision for id.
func ShippedRev(id string) string {
	return catalogByID[id].ShippedRev
}

// Known reports whether id is an overridable prompt.
func Known(id string) bool {
	_, ok := catalogByID[id]
	return ok
}

// Locked reports whether id is a non-overridable contract rail.
func Locked(id string) bool {
	for _, locked := range LockedIDs {
		if locked == id {
			return true
		}
	}
	return false
}
