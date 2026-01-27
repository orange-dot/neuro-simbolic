import Validation.SpecDSL
import Validation.Generated.Countdown

def CountdownStep : Candidate Validation.Generated.Countdown.CountdownSpec where
  transform := fun s => (Nat.pred s)
