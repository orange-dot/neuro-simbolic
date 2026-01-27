/**
 * Term rewriting with pattern matching.
 */

#ifndef REWRITE_H
#define REWRITE_H

#include <stdbool.h>
#include "cJSON.h"

#ifdef __cplusplus
extern "C" {
#endif

/** Forward declarations */
typedef struct RewriteEngine RewriteEngine;
typedef struct RewriteRule RewriteRule;
typedef struct RuleSet RuleSet;
typedef struct Match Match;
typedef struct RewriteResult RewriteResult;
typedef struct Binding Binding;

/** Rule category */
typedef enum {
    CATEGORY_SIMPLIFY,
    CATEGORY_EXPAND,
    CATEGORY_NORMALIZE,
    CATEGORY_OPTIMIZE,
    CATEGORY_SEMANTIC
} RuleCategory;

/** A binding from wildcard name to value */
struct Binding {
    char* name;
    cJSON* value;
    Binding* next;  /* Linked list */
};

/** Match result with wildcard bindings */
struct Match {
    Binding* bindings;  /* Head of binding list */
};

/** Rewrite rule */
struct RewriteRule {
    char* name;
    char* description;
    cJSON* lhs;         /* Left-hand side pattern */
    cJSON* rhs;         /* Right-hand side template */
    int priority;
    RuleCategory category;
    bool bidirectional;
    RewriteRule* next;  /* Linked list in RuleSet */
};

/** Collection of rewrite rules */
struct RuleSet {
    char* name;
    char* description;
    char* domain;
    RewriteRule* rules;  /* Head of rule list */
    RuleSet* next;       /* Linked list in Engine */
};

/** Result of a rewrite attempt */
struct RewriteResult {
    bool success;
    char* rule_name;
    cJSON* original;
    cJSON* rewritten;
    Match* match;
    int depth;
};

/**
 * Create a new rewrite engine.
 * @return Pointer to new engine, or NULL on failure.
 */
RewriteEngine* rewrite_engine_new(void);

/**
 * Free a rewrite engine and all its resources.
 * @param engine Engine to free (may be NULL).
 */
void rewrite_engine_free(RewriteEngine* engine);

/**
 * Add a rule set to the engine.
 * @param engine Engine to add to.
 * @param rs Rule set to add (engine takes ownership).
 */
void rewrite_engine_add_ruleset(RewriteEngine* engine, RuleSet* rs);

/**
 * Create a new rule set.
 * @param name Rule set name.
 * @param description Description.
 * @param domain Domain string.
 * @return Pointer to new rule set, or NULL on failure.
 */
RuleSet* ruleset_new(const char* name, const char* description, const char* domain);

/**
 * Free a rule set.
 * @param rs Rule set to free (may be NULL).
 */
void ruleset_free(RuleSet* rs);

/**
 * Add a rule to a rule set.
 * @param rs Rule set to add to.
 * @param rule Rule to add (rule set takes ownership).
 */
void ruleset_add(RuleSet* rs, RewriteRule* rule);

/**
 * Create a new rewrite rule.
 * @param name Rule name.
 * @param lhs Left-hand side pattern (ownership transferred).
 * @param rhs Right-hand side template (ownership transferred).
 * @param priority Priority (higher = applied first).
 * @return Pointer to new rule, or NULL on failure.
 */
RewriteRule* rewrite_rule_new(const char* name, cJSON* lhs, cJSON* rhs, int priority);

/**
 * Free a rewrite rule.
 * @param rule Rule to free (may be NULL).
 */
void rewrite_rule_free(RewriteRule* rule);

/**
 * Match a pattern against an expression.
 * @param engine Rewrite engine.
 * @param pattern Pattern to match.
 * @param expr Expression to match against.
 * @return Match result (caller must free with match_free), or NULL if no match.
 */
Match* rewrite_match(RewriteEngine* engine, const cJSON* pattern, const cJSON* expr);

/**
 * Free a match result.
 * @param m Match to free (may be NULL).
 */
void match_free(Match* m);

/**
 * Get a binding value by name.
 * @param m Match result.
 * @param name Wildcard name (without $).
 * @return Bound value, or NULL if not found.
 */
const cJSON* match_get_binding(const Match* m, const char* name);

/**
 * Substitute bindings into a template.
 * @param engine Rewrite engine.
 * @param template Template with wildcards.
 * @param m Match with bindings.
 * @return Substituted expression (caller must free with cJSON_Delete).
 */
cJSON* rewrite_substitute(RewriteEngine* engine, const cJSON* template_, const Match* m);

/**
 * Apply rewrite rules once.
 * @param engine Rewrite engine.
 * @param expr Expression to rewrite.
 * @return Rewrite result (caller must free with rewrite_result_free).
 */
RewriteResult* rewrite_once(RewriteEngine* engine, const cJSON* expr);

/**
 * Free a rewrite result.
 * @param r Result to free (may be NULL).
 */
void rewrite_result_free(RewriteResult* r);

#ifdef __cplusplus
}
#endif

#endif /* REWRITE_H */
