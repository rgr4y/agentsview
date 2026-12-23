<script lang="ts">
  import type { CannedInsightReport } from "../../api/types/cannedInsight.js";
  import { m } from "../../i18n/index.js";

  interface Props {
    report: CannedInsightReport;
  }

  let { report }: Props = $props();
</script>

<div class="canned-report">
  <section class="canned-section">
    <h2>{m.insights_page_canned_summary()}</h2>
    <p class="canned-summary">{report.summary}</p>
    <p class="canned-confidence">{m.insights_page_canned_confidence({ confidence: report.confidence })}</p>
  </section>

  <section class="canned-section">
    <h2>{m.insights_page_canned_recommendations()}</h2>
    <ol class="canned-recommendations">
      {#each report.recommendations as rec, index (index)}
        <li class="canned-card">
          <h3>{rec.title}</h3>
          <dl>
            <div>
              <dt>{m.insights_page_canned_rationale()}</dt>
              <dd>{rec.rationale}</dd>
            </div>
            <div>
              <dt>{m.insights_page_canned_impact_effort()}</dt>
              <dd>{m.insights_page_canned_impact_effort_value({ impact: rec.impact, effort: rec.effort })}</dd>
            </div>
            {#if rec.actions.length > 0}
              <div>
                <dt>{m.insights_page_canned_actions()}</dt>
                <dd>
                  <ul>
                    {#each rec.actions as action, actionIndex (actionIndex)}
                      <li>{action}</li>
                    {/each}
                  </ul>
                </dd>
              </div>
            {/if}
            {#if rec.evidence_refs.length > 0}
              <div>
                <dt>{m.insights_page_canned_evidence()}</dt>
                <dd class="canned-evidence">
                  {#each rec.evidence_refs as ref (ref)}
                    <code>{ref}</code>
                  {/each}
                </dd>
              </div>
            {/if}
          </dl>
        </li>
      {/each}
    </ol>
  </section>

  {#if report.risks.length > 0}
    <section class="canned-section">
      <h2>{m.insights_page_canned_risks()}</h2>
      <ul class="canned-risks">
        {#each report.risks as risk, index (index)}
          <li class="canned-card">
            <h3>{risk.title}</h3>
            <p>{risk.explanation}</p>
            {#if risk.evidence_refs.length > 0}
              <p class="canned-evidence">
                {#each risk.evidence_refs as ref (ref)}
                  <code>{ref}</code>
                {/each}
              </p>
            {/if}
          </li>
        {/each}
      </ul>
    </section>
  {/if}
</div>

<style>
  .canned-report {
    display: flex;
    flex-direction: column;
    gap: 1.25rem;
    padding-bottom: 0.5rem;
    color: var(--text-primary);
  }

  .canned-section h2 {
    margin: 0 0 0.65rem;
    color: var(--text-primary);
    font-size: 14px;
    font-weight: 600;
  }

  .canned-summary,
  .canned-confidence,
  .canned-card p,
  .canned-card dd {
    margin: 0;
    color: var(--text-primary);
    font-size: 13px;
    line-height: 1.55;
  }

  .canned-confidence {
    margin-top: 0.45rem;
    color: var(--text-secondary);
    font-size: 12px;
  }

  .canned-recommendations,
  .canned-risks {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .canned-card {
    padding: 0.85rem 0.95rem;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-md, 8px);
    background: var(--bg-inset);
  }

  .canned-card h3 {
    margin: 0 0 0.65rem;
    font-size: 13px;
    font-weight: 600;
  }

  .canned-card dl {
    display: flex;
    flex-direction: column;
    gap: 0.55rem;
    margin: 0;
  }

  .canned-card dt {
    margin: 0 0 0.15rem;
    color: var(--text-muted);
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.02em;
    text-transform: uppercase;
  }

  .canned-card ul {
    margin: 0;
    padding-left: 1.1rem;
  }

  .canned-card li + li {
    margin-top: 0.25rem;
  }

  .canned-evidence {
    display: flex;
    flex-wrap: wrap;
    gap: 0.35rem;
  }

  .canned-evidence code {
    padding: 0.1rem 0.35rem;
    border-radius: 3px;
    background: var(--bg-surface);
    color: var(--text-secondary);
    font-family: var(--font-mono);
    font-size: 11px;
  }
</style>
