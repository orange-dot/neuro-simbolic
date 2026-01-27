import Validation.SpecDSL
import Validation.Generated.Predecessor

def PredecessorStep : Candidate Validation.Generated.Predecessor.PredecessorSpec where
  transform := fun s => (Nat.pred s)
