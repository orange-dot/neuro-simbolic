import Validation.SpecDSL
import Validation.Generated.Increment

def IncrementStep : Candidate Validation.Generated.Increment.IncrementSpec where
  transform := fun s => (Nat.succ s)
