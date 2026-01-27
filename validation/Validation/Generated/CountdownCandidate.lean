import Validation.SpecDSL
import Validation.Generated.Countdown

def CountdownCandidate : Candidate Validation.Generated.Countdown.CountdownSpec where
  transform := fun s => (s' = (Nat.pred s))
