import Validation.SpecDSL
import Validation.Specs.NonAuto
import Validation.Candidates.Double

-- Intentionally failing proof to show diagnostics

theorem double_metric_nonincreasing :
  metricNonincreasing NonAutoSpec DoubleCandidate := by
  intro s hs
  simp [NonAutoSpec, DoubleCandidate]
