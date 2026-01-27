/**
 * Term rewriting with pattern matching.
 */

#include "rewrite.h"
#include <stdlib.h>
#include <string.h>
#include <stdio.h>

/* Rewrite engine structure */
struct RewriteEngine {
    RuleSet* rule_sets;
};

/* Internal functions */

static Binding* binding_new(const char* name, const cJSON* value) {
    Binding* b = malloc(sizeof(Binding));
    if (!b) return NULL;
    b->name = strdup(name);
    b->value = cJSON_Duplicate(value, 1);
    b->next = NULL;
    return b;
}

static void binding_free(Binding* b) {
    if (!b) return;
    free(b->name);
    cJSON_Delete(b->value);
    free(b);
}

static void bindings_free(Binding* head) {
    while (head) {
        Binding* next = head->next;
        binding_free(head);
        head = next;
    }
}

static Binding* bindings_clone(const Binding* head) {
    Binding* new_head = NULL;
    Binding** pp = &new_head;
    while (head) {
        Binding* b = binding_new(head->name, head->value);
        *pp = b;
        pp = &b->next;
        head = head->next;
    }
    return new_head;
}

static const cJSON* bindings_get(const Binding* head, const char* name) {
    while (head) {
        if (strcmp(head->name, name) == 0) {
            return head->value;
        }
        head = head->next;
    }
    return NULL;
}

static void bindings_add(Binding** head, const char* name, const cJSON* value) {
    Binding* b = binding_new(name, value);
    b->next = *head;
    *head = b;
}

static bool json_equal(const cJSON* a, const cJSON* b) {
    if (a == NULL && b == NULL) return true;
    if (a == NULL || b == NULL) return false;

    if (cJSON_IsNumber(a) && cJSON_IsNumber(b)) {
        return a->valuedouble == b->valuedouble;
    }
    if (cJSON_IsString(a) && cJSON_IsString(b)) {
        return strcmp(a->valuestring, b->valuestring) == 0;
    }
    if (cJSON_IsBool(a) && cJSON_IsBool(b)) {
        return cJSON_IsTrue(a) == cJSON_IsTrue(b);
    }
    if (cJSON_IsNull(a) && cJSON_IsNull(b)) {
        return true;
    }
    if (cJSON_IsArray(a) && cJSON_IsArray(b)) {
        if (cJSON_GetArraySize(a) != cJSON_GetArraySize(b)) return false;
        cJSON *ai = a->child, *bi = b->child;
        while (ai && bi) {
            if (!json_equal(ai, bi)) return false;
            ai = ai->next;
            bi = bi->next;
        }
        return true;
    }
    if (cJSON_IsObject(a) && cJSON_IsObject(b)) {
        if (cJSON_GetArraySize(a) != cJSON_GetArraySize(b)) return false;
        cJSON* ac = a->child;
        while (ac) {
            cJSON* bc = cJSON_GetObjectItem(b, ac->string);
            if (!bc || !json_equal(ac, bc)) return false;
            ac = ac->next;
        }
        return true;
    }
    return false;
}

/* Check if pattern is a wildcard (starts with $) */
static bool is_wildcard(const cJSON* pattern, const char** out_name) {
    if (cJSON_IsString(pattern)) {
        const char* s = pattern->valuestring;
        if (s && s[0] == '$') {
            *out_name = s + 1;
            return true;
        }
    }
    return false;
}

static bool match_internal(const cJSON* pattern, const cJSON* expr, Binding** bindings);

static bool match_value(const cJSON* p_val, const cJSON* e_val, Binding** bindings) {
    if (cJSON_IsArray(p_val) && cJSON_IsArray(e_val)) {
        if (cJSON_GetArraySize(p_val) != cJSON_GetArraySize(e_val)) {
            return false;
        }
        cJSON *p = p_val->child, *e = e_val->child;
        while (p && e) {
            if (!match_internal(p, e, bindings)) {
                return false;
            }
            p = p->next;
            e = e->next;
        }
        return true;
    }
    return match_internal(p_val, e_val, bindings);
}

static bool match_internal(const cJSON* pattern, const cJSON* expr, Binding** bindings) {
    const char* var_name;
    if (is_wildcard(pattern, &var_name)) {
        /* Check for consistent binding */
        const cJSON* existing = bindings_get(*bindings, var_name);
        if (existing) {
            return json_equal(existing, expr);
        }
        bindings_add(bindings, var_name, expr);
        return true;
    }

    if (cJSON_IsObject(pattern) && cJSON_IsObject(expr)) {
        if (cJSON_GetArraySize(pattern) != cJSON_GetArraySize(expr)) {
            return false;
        }
        cJSON* pc = pattern->child;
        while (pc) {
            cJSON* ec = cJSON_GetObjectItem(expr, pc->string);
            if (!ec) return false;
            if (!match_value(pc, ec, bindings)) {
                return false;
            }
            pc = pc->next;
        }
        return true;
    }

    if (cJSON_IsArray(pattern) && cJSON_IsArray(expr)) {
        if (cJSON_GetArraySize(pattern) != cJSON_GetArraySize(expr)) {
            return false;
        }
        cJSON *p = pattern->child, *e = expr->child;
        while (p && e) {
            if (!match_internal(p, e, bindings)) {
                return false;
            }
            p = p->next;
            e = e->next;
        }
        return true;
    }

    return json_equal(pattern, expr);
}

static cJSON* substitute_internal(const cJSON* template_, const Binding* bindings);

cJSON* substitute_internal(const cJSON* template_, const Binding* bindings) {
    const char* var_name;
    if (is_wildcard(template_, &var_name)) {
        const cJSON* value = bindings_get(bindings, var_name);
        if (value) {
            return cJSON_Duplicate(value, 1);
        }
        return cJSON_Duplicate(template_, 1);
    }

    if (cJSON_IsObject(template_)) {
        cJSON* result = cJSON_CreateObject();
        cJSON* c = template_->child;
        while (c) {
            cJSON* sub = substitute_internal(c, bindings);
            cJSON_AddItemToObject(result, c->string, sub);
            c = c->next;
        }
        return result;
    }

    if (cJSON_IsArray(template_)) {
        cJSON* result = cJSON_CreateArray();
        cJSON* c = template_->child;
        while (c) {
            cJSON* sub = substitute_internal(c, bindings);
            cJSON_AddItemToArray(result, sub);
            c = c->next;
        }
        return result;
    }

    return cJSON_Duplicate(template_, 1);
}

/* Try to rewrite at any level */
static RewriteResult* try_rewrite(RewriteEngine* engine, const cJSON* expr,
                                   const RewriteRule* rule, int depth);

static RewriteResult* try_rewrite(RewriteEngine* engine, const cJSON* expr,
                                   const RewriteRule* rule, int depth) {
    /* Try at top level */
    Match* m = rewrite_match(engine, rule->lhs, expr);
    if (m) {
        cJSON* rewritten = rewrite_substitute(engine, rule->rhs, m);
        RewriteResult* r = malloc(sizeof(RewriteResult));
        r->success = true;
        r->rule_name = strdup(rule->name);
        r->original = cJSON_Duplicate(expr, 1);
        r->rewritten = rewritten;
        r->match = m;
        r->depth = depth;
        return r;
    }

    /* Try in subexpressions */
    if (cJSON_IsObject(expr)) {
        cJSON* c = expr->child;
        while (c) {
            if (cJSON_IsArray(c)) {
                int i = 0;
                cJSON* elem;
                cJSON_ArrayForEach(elem, c) {
                    RewriteResult* sub = try_rewrite(engine, elem, rule, depth + 1);
                    if (sub && sub->success) {
                        /* Rebuild expression with rewritten child */
                        cJSON* new_arr = cJSON_CreateArray();
                        int j = 0;
                        cJSON* e2;
                        cJSON_ArrayForEach(e2, c) {
                            if (j == i) {
                                cJSON_AddItemToArray(new_arr, sub->rewritten);
                                sub->rewritten = NULL;  /* Transfer ownership */
                            } else {
                                cJSON_AddItemToArray(new_arr, cJSON_Duplicate(e2, 1));
                            }
                            j++;
                        }
                        cJSON* new_obj = cJSON_CreateObject();
                        cJSON_AddItemToObject(new_obj, c->string, new_arr);

                        cJSON_Delete(sub->original);
                        sub->original = cJSON_Duplicate(expr, 1);
                        sub->rewritten = new_obj;
                        return sub;
                    }
                    i++;
                }
            } else if (cJSON_IsObject(c)) {
                RewriteResult* sub = try_rewrite(engine, c, rule, depth + 1);
                if (sub && sub->success) {
                    cJSON* new_obj = cJSON_CreateObject();
                    cJSON_AddItemToObject(new_obj, c->string, sub->rewritten);
                    sub->rewritten = NULL;

                    cJSON_Delete(sub->original);
                    sub->original = cJSON_Duplicate(expr, 1);
                    sub->rewritten = new_obj;
                    return sub;
                }
            }
            c = c->next;
        }
    }

    return NULL;
}

/* Public API */

RewriteEngine* rewrite_engine_new(void) {
    RewriteEngine* e = calloc(1, sizeof(RewriteEngine));
    return e;
}

void rewrite_engine_free(RewriteEngine* engine) {
    if (!engine) return;
    RuleSet* rs = engine->rule_sets;
    while (rs) {
        RuleSet* next = rs->next;
        ruleset_free(rs);
        rs = next;
    }
    free(engine);
}

void rewrite_engine_add_ruleset(RewriteEngine* engine, RuleSet* rs) {
    rs->next = engine->rule_sets;
    engine->rule_sets = rs;
}

RuleSet* ruleset_new(const char* name, const char* description, const char* domain) {
    RuleSet* rs = calloc(1, sizeof(RuleSet));
    if (!rs) return NULL;
    rs->name = strdup(name);
    rs->description = strdup(description);
    rs->domain = strdup(domain);
    return rs;
}

void ruleset_free(RuleSet* rs) {
    if (!rs) return;
    free(rs->name);
    free(rs->description);
    free(rs->domain);
    RewriteRule* r = rs->rules;
    while (r) {
        RewriteRule* next = r->next;
        rewrite_rule_free(r);
        r = next;
    }
    free(rs);
}

void ruleset_add(RuleSet* rs, RewriteRule* rule) {
    rule->next = rs->rules;
    rs->rules = rule;
}

RewriteRule* rewrite_rule_new(const char* name, cJSON* lhs, cJSON* rhs, int priority) {
    RewriteRule* r = calloc(1, sizeof(RewriteRule));
    if (!r) return NULL;
    r->name = strdup(name);
    r->lhs = lhs;
    r->rhs = rhs;
    r->priority = priority;
    r->category = CATEGORY_SIMPLIFY;
    return r;
}

void rewrite_rule_free(RewriteRule* rule) {
    if (!rule) return;
    free(rule->name);
    free(rule->description);
    cJSON_Delete(rule->lhs);
    cJSON_Delete(rule->rhs);
    free(rule);
}

Match* rewrite_match(RewriteEngine* engine, const cJSON* pattern, const cJSON* expr) {
    (void)engine;
    Binding* bindings = NULL;

    if (match_internal(pattern, expr, &bindings)) {
        Match* m = malloc(sizeof(Match));
        m->bindings = bindings;
        return m;
    }

    bindings_free(bindings);
    return NULL;
}

void match_free(Match* m) {
    if (!m) return;
    bindings_free(m->bindings);
    free(m);
}

const cJSON* match_get_binding(const Match* m, const char* name) {
    if (!m) return NULL;
    return bindings_get(m->bindings, name);
}

cJSON* rewrite_substitute(RewriteEngine* engine, const cJSON* template_, const Match* m) {
    (void)engine;
    if (!m) return cJSON_Duplicate(template_, 1);
    return substitute_internal(template_, m->bindings);
}

RewriteResult* rewrite_once(RewriteEngine* engine, const cJSON* expr) {
    /* Try each rule set */
    for (RuleSet* rs = engine->rule_sets; rs; rs = rs->next) {
        /* Sort rules by priority would go here - for now, iterate in order */
        for (RewriteRule* rule = rs->rules; rule; rule = rule->next) {
            RewriteResult* result = try_rewrite(engine, expr, rule, 0);
            if (result) {
                return result;
            }
        }
    }

    /* No rewrite applied */
    RewriteResult* r = calloc(1, sizeof(RewriteResult));
    r->success = false;
    r->original = cJSON_Duplicate(expr, 1);
    r->rewritten = cJSON_Duplicate(expr, 1);
    return r;
}

void rewrite_result_free(RewriteResult* r) {
    if (!r) return;
    free(r->rule_name);
    cJSON_Delete(r->original);
    cJSON_Delete(r->rewritten);
    match_free(r->match);
    free(r);
}
