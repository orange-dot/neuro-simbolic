param(
  [Parameter(Mandatory = $true)]
  [string]$IrPath,
  [string]$OutDir = $null
)

$root = Resolve-Path (Join-Path $PSScriptRoot "..")
$project = Join-Path $root "validation"
if (-not $OutDir) {
  $OutDir = Join-Path $project "Validation\Generated"
}

if (-not (Test-Path $IrPath)) {
  throw "IR file not found: $IrPath"
}

function Format-Expr {
  param($expr)

  if ($null -eq $expr) { throw "Expression is null" }

  if ($expr -is [string]) { return $expr }
  if ($expr -is [int] -or $expr -is [long]) { return $expr.ToString() }

  $names = $expr.PSObject.Properties.Name

  if ($names -contains 'var') { return $expr.var }
  if ($names -contains 'nat') { return [string]$expr.nat }
  if ($names -contains 'bool') { return $(if ($expr.bool) { "true" } else { "false" }) }
  if ($names -contains 'add') {
    $a = Format-Expr $expr.add[0]
    $b = Format-Expr $expr.add[1]
    return "($a + $b)"
  }
  if ($names -contains 'mul') {
    $a = Format-Expr $expr.mul[0]
    $b = Format-Expr $expr.mul[1]
    return "($a * $b)"
  }
  if ($names -contains 'div') {
    $a = Format-Expr $expr.div[0]
    $b = Format-Expr $expr.div[1]
    return "($a / $b)"
  }
  if ($names -contains 'mod') {
    $a = Format-Expr $expr.mod[0]
    $b = Format-Expr $expr.mod[1]
    return "($a % $b)"
  }
  if ($names -contains 'pow') {
    $a = Format-Expr $expr.pow[0]
    $b = Format-Expr $expr.pow[1]
    return "($a ^ $b)"
  }
  if ($names -contains 'sub') {
    $a = Format-Expr $expr.sub[0]
    $b = Format-Expr $expr.sub[1]
    return "($a - $b)"
  }
  if ($names -contains 'min') {
    $a = Format-Expr $expr.min[0]
    $b = Format-Expr $expr.min[1]
    return "(Nat.min $a $b)"
  }
  if ($names -contains 'max') {
    $a = Format-Expr $expr.max[0]
    $b = Format-Expr $expr.max[1]
    return "(Nat.max $a $b)"
  }
  if ($names -contains 'pred') {
    $a = Format-Expr $expr.pred
    return "(Nat.pred $a)"
  }
  if ($names -contains 'succ') {
    $a = Format-Expr $expr.succ
    return "(Nat.succ $a)"
  }
  if ($names -contains 'if') {
    $cond = Format-Pred $expr.'if'[0]
    $t = Format-Expr $expr.'if'[1]
    $e = Format-Expr $expr.'if'[2]
    return "(if $cond then $t else $e)"
  }

  throw "Unsupported expression: $($expr | ConvertTo-Json -Compress)"
}

function Format-Pred {
  param($pred)

  if ($null -eq $pred) { throw "Predicate is null" }
  if ($pred -is [string]) { return $pred }

  $names = $pred.PSObject.Properties.Name

  if ($names -contains 'true') { return "True" }
  if ($names -contains 'false') { return "False" }
  if ($names -contains 'eq') {
    $a = Format-Expr $pred.eq[0]
    $b = Format-Expr $pred.eq[1]
    return "($a = $b)"
  }
  if ($names -contains 'ne') {
    $a = Format-Expr $pred.ne[0]
    $b = Format-Expr $pred.ne[1]
    return "(Not ($a = $b))"
  }
  if ($names -contains 'le') {
    $a = Format-Expr $pred.le[0]
    $b = Format-Expr $pred.le[1]
    return "($a <= $b)"
  }
  if ($names -contains 'lt') {
    $a = Format-Expr $pred.lt[0]
    $b = Format-Expr $pred.lt[1]
    return "($a < $b)"
  }
  if ($names -contains 'ge') {
    $a = Format-Expr $pred.ge[0]
    $b = Format-Expr $pred.ge[1]
    return "($a >= $b)"
  }
  if ($names -contains 'gt') {
    $a = Format-Expr $pred.gt[0]
    $b = Format-Expr $pred.gt[1]
    return "($a > $b)"
  }
  if ($names -contains 'imp') {
    $a = Format-Pred $pred.imp[0]
    $b = Format-Pred $pred.imp[1]
    return "($a -> $b)"
  }
  if ($names -contains 'iff') {
    $a = Format-Pred $pred.iff[0]
    $b = Format-Pred $pred.iff[1]
    return "($a <-> $b)"
  }
  if ($names -contains 'and') {
    $parts = @()
    foreach ($p in $pred.and) { $parts += (Format-Pred $p) }
    if ($parts.Count -eq 0) { throw "Predicate 'and' must have at least one operand" }
    $acc = $parts[0]
    for ($i = 1; $i -lt $parts.Count; $i++) {
      $acc = "(And $acc $($parts[$i]))"
    }
    return $acc
  }
  if ($names -contains 'or') {
    $parts = @()
    foreach ($p in $pred.or) { $parts += (Format-Pred $p) }
    if ($parts.Count -eq 0) { throw "Predicate 'or' must have at least one operand" }
    $acc = $parts[0]
    for ($i = 1; $i -lt $parts.Count; $i++) {
      $acc = "(Or $acc $($parts[$i]))"
    }
    return $acc
  }
  if ($names -contains 'not') {
    $p = Format-Pred $pred.not
    return "(Not $p)"
  }
  if ($names -contains 'if') {
    $cond = Format-Pred $pred.'if'[0]
    $t = Format-Pred $pred.'if'[1]
    $e = Format-Pred $pred.'if'[2]
    return "(if $cond then $t else $e)"
  }

  throw "Unsupported predicate: $($pred | ConvertTo-Json -Compress)"
}

function Is-Var {
  param($expr, [string]$name)
  if ($expr -is [string]) { return $expr -eq $name }
  $names = $expr.PSObject.Properties.Name
  return ($names -contains 'var' -and $expr.var -eq $name)
}

function Is-PredOfVar {
  param($expr, [string]$name)
  $names = $expr.PSObject.Properties.Name
  return ($names -contains 'pred' -and (Is-Var $expr.pred $name))
}

function Is-SubOfVar {
  param($expr, [string]$name)
  $names = $expr.PSObject.Properties.Name
  return ($names -contains 'sub' -and (Is-Var $expr.sub[0] $name))
}

function Is-NatConst {
  param($expr, [int]$value = $null)
  if ($null -eq $expr) { return $false }
  $names = $expr.PSObject.Properties.Name
  if (-not ($names -contains 'nat')) { return $false }
  if ($null -eq $value) { return $true }
  return [int]$expr.nat -eq $value
}

function Goal-IsZero {
  param($pred)
  if ($null -eq $pred) { return $false }
  $names = $pred.PSObject.Properties.Name
  if ($names -contains 'eq') {
    $a = $pred.eq[0]
    $b = $pred.eq[1]
    return ((Is-Var $a "s") -and (Is-NatConst $b 0)) -or ((Is-Var $b "s") -and (Is-NatConst $a 0))
  }
  return $false
}

function Goal-IsTrue {
  param($pred)
  if ($null -eq $pred) { return $false }
  $names = $pred.PSObject.Properties.Name
  return ($names -contains 'true')
}

function Ast-Equals {
  param($a, $b)
  return (ConvertTo-Json $a -Compress) -eq (ConvertTo-Json $b -Compress)
}

$ir = Get-Content $IrPath -Raw | ConvertFrom-Json

if (-not $ir.spec -or -not $ir.candidate -or -not $ir.proof) {
  throw "IR must include spec, candidate, and proof fields."
}

New-Item -ItemType Directory -Force $OutDir | Out-Null

# Backward-compatible stub: spec/candidate/proof are strings
if ($ir.spec -is [string]) {
  $spec = $ir.spec
  $candidate = $ir.candidate
  $proof = $ir.proof

  $lean = @"
import Validation.Specs.$spec
import Validation.Candidates.$candidate
import Validation.Proofs.$proof
"@

  Set-Content (Join-Path $OutDir "Run.lean") $lean

  $info = [ordered]@{
    spec = $spec
    candidate = $candidate
    proof = $proof
    module = "Validation.Generated.Run"
  }

  $info | ConvertTo-Json -Depth 3
  exit 0
}

$specName = $ir.spec.name
$candidateName = $ir.candidate.name
$proofName = $ir.proof.name
$auto = $ir.proof.auto

if (-not $specName -or -not $candidateName -or -not $proofName) {
  throw "IR object must include spec.name, candidate.name, and proof.name"
}

if ($auto -ne $true) {
  throw "Only proof.auto=true is supported for now"
}

$stateType = $ir.spec.state
if (-not $stateType) { $stateType = "Nat" }

$inv = Format-Pred $ir.spec.inv
$goal = Format-Pred $ir.spec.goal
$step = Format-Pred $ir.spec.step
$metric = Format-Expr $ir.spec.metric
$transform = Format-Expr $ir.candidate.transform

$specPath = Join-Path $OutDir "$specName.lean"
$candidatePath = Join-Path $OutDir "$candidateName.lean"
$proofPath = Join-Path $OutDir "$proofName.lean"
$runPath = Join-Path $OutDir "Run.lean"

$specLean = @"
import Validation.SpecDSL

-- Generated from IR: $IrPath

def $specName : Spec where
  State  := $stateType
  inv    := fun s => $inv
  goal   := fun s => $goal
  step   := fun s s' => $step
  metric := fun s => $metric
"@

$candidateLean = @"
import Validation.SpecDSL
import Validation.Generated.$specName

-- Generated from IR: $IrPath

def $candidateName : Candidate $specName where
  transform := fun s => $transform
"@

$invIsTrue = ($ir.spec.inv.PSObject.Properties.Name -contains 'true')
$stepMatches = $false
if ($ir.spec.step.PSObject.Properties.Name -contains 'eq') {
  $lhs = $ir.spec.step.eq[0]
  $rhs = $ir.spec.step.eq[1]
  $stepMatches = (Is-Var $lhs "s'") -and (Ast-Equals $rhs $ir.candidate.transform)
}

$metricIsIdentity = Is-Var $ir.spec.metric "s"
$transformIsPred = Is-PredOfVar $ir.candidate.transform "s"
$transformIsSub = Is-SubOfVar $ir.candidate.transform "s"
$metricIsConst = ($ir.spec.metric.PSObject.Properties.Name -contains 'nat')
$metricIsSub = ($ir.spec.metric.PSObject.Properties.Name -contains 'sub' -and (Is-Var $ir.spec.metric.sub[0] "s"))
$goalIsZero = Goal-IsZero $ir.spec.goal
$goalIsTrue = Goal-IsTrue $ir.spec.goal

if (-not $invIsTrue) {
  throw "Auto-proof requires inv = True"
}

if (-not $stepMatches) {
  throw "Auto-proof requires step to match candidate transform"
}

$proofBody = @"
import Validation.SpecDSL
import Validation.Generated.$specName
import Validation.Generated.$candidateName

-- Generated from IR: $IrPath

theorem preserves_inv : preservesInv $specName $candidateName := by
  intro s hs
  exact hs

theorem respects_step : respectsStep $specName $candidateName := by
  intro s hs
  rfl
"@

if ($metricIsIdentity -and $transformIsPred) {
  $proofBody += @"

-- Helper: pred is never greater than original

theorem pred_le (s : Nat) : Nat.pred s <= s := by
  cases s with
  | zero => simp
  | succ n => simp

-- Proof: metric is non-increasing

theorem metric_nonincreasing : metricNonincreasing $specName $candidateName := by
  intro s hs
  simp [$specName, $candidateName]
  exact pred_le s
"@
} elseif ($metricIsIdentity -and $transformIsSub) {
  $proofBody += @"

-- Helper: subtraction never increases the value

theorem sub_le (s k : Nat) : s - k <= s := by
  exact Nat.sub_le _ _

-- Proof: metric is non-increasing

theorem metric_nonincreasing : metricNonincreasing $specName $candidateName := by
  intro s hs
  simp [$specName, $candidateName]
  exact sub_le s $(Format-Expr $ir.candidate.transform.sub[1])
"@
} elseif ($metricIsSub -and $transformIsPred) {
  $metricK = Format-Expr $ir.spec.metric.sub[1]
  $proofBody += @"

-- Helper: pred is never greater than original

theorem pred_le (s : Nat) : Nat.pred s <= s := by
  cases s with
  | zero => simp
  | succ n => simp

-- Proof: metric (s - k) is non-increasing

theorem metric_nonincreasing : metricNonincreasing $specName $candidateName := by
  intro s hs
  simp [$specName, $candidateName]
  have h : Nat.pred s <= s := pred_le s
  exact Nat.sub_le_sub_right h $metricK
"@
} elseif ($metricIsSub -and $transformIsSub) {
  $metricK = Format-Expr $ir.spec.metric.sub[1]
  $proofBody += @"

-- Helper: subtraction never increases the value

theorem sub_le (s k : Nat) : s - k <= s := by
  exact Nat.sub_le _ _

-- Proof: metric (s - k) is non-increasing

theorem metric_nonincreasing : metricNonincreasing $specName $candidateName := by
  intro s hs
  simp [$specName, $candidateName]
  have h : (s - $(Format-Expr $ir.candidate.transform.sub[1])) <= s := sub_le s $(Format-Expr $ir.candidate.transform.sub[1])
  exact Nat.sub_le_sub_right h $metricK
"@
} elseif ($metricIsConst) {
  $proofBody += @"

-- Proof: constant metric is non-increasing

theorem metric_nonincreasing : metricNonincreasing $specName $candidateName := by
  intro s hs
  simp [$specName, $candidateName]
"@
} else {
  throw "Auto-proof requires metric = s (with pred or sub transform), metric = s - k (with pred or sub transform), or constant metric"
}

if ($goalIsTrue) {
  $proofBody += @"

-- Proof: goal is always true

theorem metric_decreases_unless_goal : metricDecreasesUnlessGoal $specName $candidateName := by
  intro s hs
  left
  simp [$specName]
"@
} elseif ($metricIsIdentity -and $transformIsPred -and $goalIsZero) {
  $proofBody += @"

-- Proof: metric strictly decreases unless already at the goal

theorem metric_decreases_unless_goal : metricDecreasesUnlessGoal $specName $candidateName := by
  intro s hs
  cases s with
  | zero =>
      left
      simp [$specName]
  | succ n =>
      right
      have h : n < Nat.succ n := Nat.lt_succ_self n
      simpa [$specName, $candidateName] using h
"@
} else {
  throw "Auto-proof requires goal = True, or goal = (s = 0) with metric = s and transform = pred to prove metricDecreasesUnlessGoal"
}

$runLean = @"
import Validation.Generated.$specName
import Validation.Generated.$candidateName
import Validation.Generated.$proofName
"@

Set-Content $specPath $specLean
Set-Content $candidatePath $candidateLean
Set-Content $proofPath $proofBody
Set-Content $runPath $runLean

$info = [ordered]@{
  spec = $specName
  candidate = $candidateName
  proof = $proofName
  module = "Validation.Generated.Run"
  generated = [ordered]@{
    spec_path = (Split-Path -Leaf $specPath)
    candidate_path = (Split-Path -Leaf $candidatePath)
    proof_path = (Split-Path -Leaf $proofPath)
    run_path = (Split-Path -Leaf $runPath)
  }
}

$info | ConvertTo-Json -Depth 4
