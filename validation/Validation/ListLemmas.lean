/-!
# SVM List and Pair Helper Lemmas

This module provides lemmas for List and Pair-based specifications.
These lemmas support inductive proofs for the SVM framework.

We use a custom namespace `SVM` to avoid conflicts with stdlib lemmas.
-/

namespace SVM

/-!
## List Reversal Lemmas

Key lemma: `reverse_involutive` proves that reversing a list twice yields the original.
-/

theorem reverse_involutive {α : Type} (xs : List α) :
    xs.reverse.reverse = xs := by simp

theorem reverse_preserves_length {α : Type} (xs : List α) :
    xs.reverse.length = xs.length := by simp

/-!
## List Append Lemmas

Key lemma: `append_assoc` proves associativity of list concatenation.
-/

theorem append_assoc {α : Type} (xs ys zs : List α) :
    (xs ++ ys) ++ zs = xs ++ (ys ++ zs) := by simp [List.append_assoc]

theorem append_length {α : Type} (xs ys : List α) :
    (xs ++ ys).length = xs.length + ys.length := by simp

theorem reverse_append {α : Type} (xs ys : List α) :
    (xs ++ ys).reverse = ys.reverse ++ xs.reverse := by simp [List.reverse_append]

/-!
## Product/Pair Lemmas

Key lemma: `swap_involutive` proves that swapping a pair twice yields the original.
-/

theorem swap_involutive {α β : Type} (p : α × β) :
    p.swap.swap = p := by simp

theorem fst_swap {α β : Type} (p : α × β) :
    p.swap.fst = p.snd := by rfl

theorem snd_swap {α β : Type} (p : α × β) :
    p.swap.snd = p.fst := by rfl

/-!
## Identity and Involution Lemmas

Useful for proving properties of identity-like transforms.
-/

theorem id_eq {α : Type} (x : α) : id x = x := rfl

theorem involution_eq {α : Type} (f : α → α) (h : ∀ x, f (f x) = x) (x : α) :
    f (f x) = x := h x

/-!
## List Induction Helpers

Lemmas that help with common induction patterns on lists.
-/

-- For List Nat: length is a valid termination metric
theorem length_tail_lt {α : Type} (x : α) (xs : List α) :
    xs.length < (x :: xs).length := Nat.lt_succ_self xs.length

-- For non-empty lists: cons reconstruction
theorem cons_head_tail {α : Type} (x : α) (xs : List α) :
    (x :: xs).head (by simp) :: (x :: xs).tail = x :: xs := by rfl

/-!
## Membership Lemmas
-/

theorem mem_reverse {α : Type} (x : α) (xs : List α) :
    x ∈ xs.reverse ↔ x ∈ xs := by simp

theorem mem_append_left {α : Type} (x : α) (xs ys : List α) (h : x ∈ xs) :
    x ∈ xs ++ ys := by simp [h]

theorem mem_append_right {α : Type} (x : α) (xs ys : List α) (h : x ∈ ys) :
    x ∈ xs ++ ys := by simp [h]

/-!
## Map and Filter Lemmas
-/

theorem map_preserves_length {α β : Type} (f : α → β) (xs : List α) :
    (xs.map f).length = xs.length := by simp

theorem map_compose {α β γ : Type} (f : β → γ) (g : α → β) (xs : List α) :
    (xs.map g).map f = xs.map (f ∘ g) := by simp [List.map_map]

theorem filter_sublist {α : Type} (p : α → Bool) (xs : List α) :
    (xs.filter p).length ≤ xs.length := by
  induction xs with
  | nil => simp
  | cons h t ih =>
    simp only [List.filter_cons]
    split
    · simp; omega
    · calc (t.filter p).length ≤ t.length := ih
           _ ≤ t.length + 1 := Nat.le_add_right _ _

/-!
## Pair Projection Lemmas
-/

theorem pair_eta {α β : Type} (p : α × β) :
    (p.fst, p.snd) = p := by simp

theorem pair_ext {α β : Type} (p q : α × β) (h1 : p.fst = q.fst) (h2 : p.snd = q.snd) :
    p = q := Prod.ext h1 h2

end SVM

/-!
## Simp Lemmas for Auto-proofs

These are marked with @[simp] for automatic simplification in proofs.
-/

@[simp] theorem svm_reverse_reverse {α : Type} (xs : List α) :
    xs.reverse.reverse = xs := by simp

@[simp] theorem svm_swap_swap {α β : Type} (p : α × β) :
    p.swap.swap = p := by simp

@[simp] theorem svm_length_reverse {α : Type} (xs : List α) :
    xs.reverse.length = xs.length := by simp

@[simp] theorem svm_length_append {α : Type} (xs ys : List α) :
    (xs ++ ys).length = xs.length + ys.length := by simp

@[simp] theorem svm_fst_swap {α β : Type} (p : α × β) :
    p.swap.fst = p.snd := by rfl

@[simp] theorem svm_snd_swap {α β : Type} (p : α × β) :
    p.swap.snd = p.fst := by rfl
