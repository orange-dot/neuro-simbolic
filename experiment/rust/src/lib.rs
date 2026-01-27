//! Neuro-symbolic validator core - Rust port
//!
//! This is an experimental port of the Go neuro-symbolic validator.
//! Core components:
//! - E-graph: Equality graph with union-find and hashcons
//! - Rewrite: Pattern matching and term rewriting
//! - IR: Intermediate representation for expressions

pub mod egraph;
pub mod rewrite;
pub mod ir;
