# System: Governance and safety system

## Purpose
Enforce acceptance rules and auditability.

## Workflow
- Apply acceptance policies.
- Record audit events and approvals.
- Block undecided or unproven changes.

## Inputs and outputs
- Input: proof results, MetricReports.
- Output: acceptance decision and audit record.

## Dependencies
- Proof engine outputs.
- Governance policies.

## Acceptance criteria (initial)
- Rejects candidates without a proof.
- Writes a minimal audit record per decision.
