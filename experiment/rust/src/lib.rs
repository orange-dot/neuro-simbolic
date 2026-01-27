//! Neuro-symbolic validator core - Rust port
//!
//! This is an experimental port of the Go neuro-symbolic validator.
//! Core components:
//! - E-graph: Equality graph with union-find and hashcons
//! - Rewrite: Pattern matching and term rewriting
//! - IR: Intermediate representation for expressions
//! - Metrics: Quantitative evaluation of proof improvements
//! - Audit: Audit trail and compliance tracking

pub mod egraph;
pub mod rewrite;
pub mod ir;
pub mod metrics;
pub mod audit;
pub mod cache;
pub mod store;
pub mod knowledge;
pub mod category;
pub mod transfer;
pub mod synthesis;
pub mod verify;
