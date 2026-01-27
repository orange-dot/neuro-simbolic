import Validation.SpecDSL
import Validation.Generated.Increment

def IncrementCandidate : Candidate Validation.Generated.Increment.IncrementSpec where
  transform := fun s => (s' = (Nat.succ s))
