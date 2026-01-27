import Validation.SpecDSL
import Validation.Generated.Successor

def SuccessorStep : Candidate Validation.Generated.Successor.SuccessorSpec where
  transform := fun s => (Nat.succ s)
