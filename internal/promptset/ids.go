package promptset

// Overridable prompt IDs for explicit user-triggered Insights.
const (
	IDDailyActivity                 = "insight.daily_activity"
	IDAgentAnalysis                 = "insight.agent_analysis"
	IDToolEffectivenessIntro        = "insight.tool_effectiveness.intro"
	IDToolEffectivenessCitationLead = "insight.tool_effectiveness.citation_lead"
	IDToolEffectivenessGuidance     = "insight.tool_effectiveness.guidance"
	IDToolCorrectionPrefix          = "insight.tool_effectiveness.correction_prefix"
	IDToolCorrectionSuffix          = "insight.tool_effectiveness.correction_suffix"

	IDCannedIntro            = "canned.intro"
	IDCannedScope            = "canned.scope"
	IDCannedUserFocus        = "canned.user_focus"
	IDCannedRuleCount        = "canned.rule.recommendation_count"
	IDCannedRuleRiskCount    = "canned.rule.risk_count"
	IDCannedRuleConcise      = "canned.rule.concise"
	IDCannedRuleWeakEvidence = "canned.rule.weak_evidence"

	IDCannedContextHeader              = "canned.context_setup.header"
	IDCannedContextOptionalPressure    = "canned.context_setup.optional_pressure"
	IDCannedContextPressureUnavailable = "canned.context_setup.pressure_unavailable"
	IDCannedContextMissingPressure     = "canned.context_setup.missing_pressure"
	IDCannedContextWeakEvidence        = "canned.context_setup.weak_evidence"
	IDCannedContextPressurePresent     = "canned.context_setup.pressure_present"

	IDCannedFrictionHeader      = "canned.friction.header"
	IDCannedFrictionNoTracker   = "canned.friction.no_tracker"
	IDCannedFrictionCite        = "canned.friction.cite"
	IDCannedFrictionKinds       = "canned.friction.kinds"
	IDCannedFrictionFrustration = "canned.friction.frustration"
	IDCannedFrictionDiagnostics = "canned.friction.diagnostics"
	IDCannedFrictionRecurring   = "canned.friction.recurring"
)

// CannedTitleID returns the overridable title ID for a canned template.
func CannedTitleID(kind string) string {
	return "canned." + kind + ".title"
}

// CannedFocusID returns the overridable focus ID for a canned template.
func CannedFocusID(kind string) string {
	return "canned." + kind + ".focus"
}

// LockedIDs are contract rails that stay compiled in Go and cannot be
// overridden through the prompt store.
var LockedIDs = []string{
	"canned.schema",
	"canned.json_shape",
	"canned.evidence_rules",
	"canned.score_contract",
	"insight.tool_effectiveness.schema",
	"insight.tool_effectiveness.citation_contract",
}
