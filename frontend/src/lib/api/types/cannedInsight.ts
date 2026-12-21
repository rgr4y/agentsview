export const CANNED_INSIGHT_SCHEMA_VERSION = "llm_insight.v1";

export interface CannedRecommendation {
  title: string;
  rationale: string;
  actions: string[];
  evidence_refs: string[];
  impact: string;
  effort: string;
}

export interface CannedRisk {
  title: string;
  explanation: string;
  evidence_refs: string[];
}

export interface CannedInsightReport {
  schema_version: string;
  kind: string;
  summary: string;
  confidence: string;
  recommendations: CannedRecommendation[];
  risks: CannedRisk[];
  evidence_refs: string[];
}

function isStringArray(value: unknown): value is string[] {
  return Array.isArray(value) && value.every((item) => typeof item === "string");
}

function isRecommendation(value: unknown): value is CannedRecommendation {
  if (typeof value !== "object" || value === null) return false;
  const rec = value as CannedRecommendation;
  return (
    typeof rec.title === "string" &&
    typeof rec.rationale === "string" &&
    isStringArray(rec.actions) &&
    isStringArray(rec.evidence_refs) &&
    typeof rec.impact === "string" &&
    typeof rec.effort === "string"
  );
}

function isRisk(value: unknown): value is CannedRisk {
  if (typeof value !== "object" || value === null) return false;
  const risk = value as CannedRisk;
  return (
    typeof risk.title === "string" &&
    typeof risk.explanation === "string" &&
    isStringArray(risk.evidence_refs)
  );
}

/** Returns the saved canned recommendation, or null when it is missing or unreadable. */
export function parseCannedInsightReport(
  structuredJSON: string | undefined,
): CannedInsightReport | null {
  if (!structuredJSON) return null;
  try {
    const raw = JSON.parse(structuredJSON) as CannedInsightReport;
    if (
      typeof raw !== "object" ||
      raw === null ||
      raw.schema_version !== CANNED_INSIGHT_SCHEMA_VERSION ||
      typeof raw.summary !== "string" ||
      raw.summary.trim() === "" ||
      typeof raw.confidence !== "string" ||
      !Array.isArray(raw.recommendations) ||
      raw.recommendations.length === 0 ||
      !raw.recommendations.every(isRecommendation) ||
      !Array.isArray(raw.risks) ||
      !raw.risks.every(isRisk)
    ) {
      return null;
    }
    return {
      schema_version: raw.schema_version,
      kind: typeof raw.kind === "string" ? raw.kind : "",
      summary: raw.summary,
      confidence: raw.confidence,
      recommendations: raw.recommendations,
      risks: raw.risks,
      evidence_refs: isStringArray(raw.evidence_refs) ? raw.evidence_refs : [],
    };
  } catch {
    return null;
  }
}
