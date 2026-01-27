/**
 * Test runner using shared JSON test vectors
 */

#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <assert.h>

#include "cJSON.h"
#include "egraph.h"
#include "rewrite.h"
#include "ir.h"

/* Test configuration */
#define TEST_VECTORS_PATH "../test_vectors"

static int tests_run = 0;
static int tests_passed = 0;

/* Read file into string */
static char* read_file(const char* path) {
    FILE* f = fopen(path, "rb");
    if (!f) {
        fprintf(stderr, "Failed to open: %s\n", path);
        return NULL;
    }

    fseek(f, 0, SEEK_END);
    long size = ftell(f);
    fseek(f, 0, SEEK_SET);

    char* content = malloc(size + 1);
    if (!content) {
        fclose(f);
        return NULL;
    }

    fread(content, 1, size, f);
    content[size] = '\0';
    fclose(f);

    return content;
}

/* Compare JSON values for equality */
static int json_equal(const cJSON* a, const cJSON* b) {
    if (a == NULL && b == NULL) return 1;
    if (a == NULL || b == NULL) return 0;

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
        return 1;
    }
    if (cJSON_IsArray(a) && cJSON_IsArray(b)) {
        if (cJSON_GetArraySize(a) != cJSON_GetArraySize(b)) return 0;
        cJSON *ai = a->child, *bi = b->child;
        while (ai && bi) {
            if (!json_equal(ai, bi)) return 0;
            ai = ai->next;
            bi = bi->next;
        }
        return 1;
    }
    if (cJSON_IsObject(a) && cJSON_IsObject(b)) {
        if (cJSON_GetArraySize(a) != cJSON_GetArraySize(b)) return 0;
        cJSON* ac = a->child;
        while (ac) {
            cJSON* bc = cJSON_GetObjectItem(b, ac->string);
            if (!bc || !json_equal(ac, bc)) return 0;
            ac = ac->next;
        }
        return 1;
    }
    return 0;
}

/* Test egraph add/extract */
static void test_egraph_add_extract(void) {
    char path[256];
    snprintf(path, sizeof(path), "%s/egraph/add_extract.json", TEST_VECTORS_PATH);

    char* content = read_file(path);
    if (!content) {
        printf("SKIP: %s not found\n", path);
        return;
    }

    cJSON* suite = cJSON_Parse(content);
    free(content);

    if (!suite) {
        printf("FAIL: Failed to parse %s\n", path);
        return;
    }

    cJSON* tests = cJSON_GetObjectItem(suite, "tests");
    cJSON* test;
    cJSON_ArrayForEach(test, tests) {
        tests_run++;

        const char* name = cJSON_GetObjectItem(test, "name")->valuestring;
        cJSON* input = cJSON_GetObjectItem(test, "input");
        cJSON* expected = cJSON_GetObjectItem(test, "expected");

        EGraph* eg = egraph_new();
        ClassId id;
        int err = egraph_add(eg, input, &id);

        if (err != 0) {
            printf("FAIL: %s - egraph_add failed\n", name);
            egraph_free(eg);
            continue;
        }

        cJSON* extracted = egraph_extract(eg, id);
        if (!extracted) {
            printf("FAIL: %s - egraph_extract returned NULL\n", name);
            egraph_free(eg);
            continue;
        }

        if (json_equal(extracted, expected)) {
            printf("  PASS: %s\n", name);
            tests_passed++;
        } else {
            char* ext_str = cJSON_PrintUnformatted(extracted);
            char* exp_str = cJSON_PrintUnformatted(expected);
            printf("FAIL: %s\n  got: %s\n  expected: %s\n", name, ext_str, exp_str);
            free(ext_str);
            free(exp_str);
        }

        cJSON_Delete(extracted);
        egraph_free(eg);
    }

    cJSON_Delete(suite);
}

/* Test pattern matching */
static void test_pattern_matching(void) {
    char path[256];
    snprintf(path, sizeof(path), "%s/rewrite/pattern_match.json", TEST_VECTORS_PATH);

    char* content = read_file(path);
    if (!content) {
        printf("SKIP: %s not found\n", path);
        return;
    }

    cJSON* suite = cJSON_Parse(content);
    free(content);

    if (!suite) {
        printf("FAIL: Failed to parse %s\n", path);
        return;
    }

    RewriteEngine* engine = rewrite_engine_new();

    cJSON* tests = cJSON_GetObjectItem(suite, "tests");
    cJSON* test;
    cJSON_ArrayForEach(test, tests) {
        tests_run++;

        const char* name = cJSON_GetObjectItem(test, "name")->valuestring;
        cJSON* pattern = cJSON_GetObjectItem(test, "pattern");
        cJSON* expr = cJSON_GetObjectItem(test, "expr");
        int should_match = cJSON_IsTrue(cJSON_GetObjectItem(test, "should_match"));

        Match* m = rewrite_match(engine, pattern, expr);

        if (should_match) {
            if (m) {
                /* Check bindings if specified */
                cJSON* bindings = cJSON_GetObjectItem(test, "bindings");
                int bindings_ok = 1;

                if (bindings) {
                    cJSON* binding;
                    cJSON_ArrayForEach(binding, bindings) {
                        const char* var_name = binding->string;
                        const cJSON* actual = match_get_binding(m, var_name);
                        if (!actual || !json_equal(actual, binding)) {
                            bindings_ok = 0;
                            break;
                        }
                    }
                }

                if (bindings_ok) {
                    printf("  PASS: %s\n", name);
                    tests_passed++;
                } else {
                    printf("FAIL: %s - bindings mismatch\n", name);
                }
                match_free(m);
            } else {
                printf("FAIL: %s - should match but didn't\n", name);
            }
        } else {
            if (m) {
                printf("FAIL: %s - should not match but did\n", name);
                match_free(m);
            } else {
                printf("  PASS: %s\n", name);
                tests_passed++;
            }
        }
    }

    rewrite_engine_free(engine);
    cJSON_Delete(suite);
}

/* Test substitution */
static void test_substitution(void) {
    char path[256];
    snprintf(path, sizeof(path), "%s/rewrite/substitution.json", TEST_VECTORS_PATH);

    char* content = read_file(path);
    if (!content) {
        printf("SKIP: %s not found\n", path);
        return;
    }

    cJSON* suite = cJSON_Parse(content);
    free(content);

    if (!suite) {
        printf("FAIL: Failed to parse %s\n", path);
        return;
    }

    RewriteEngine* engine = rewrite_engine_new();

    cJSON* tests = cJSON_GetObjectItem(suite, "tests");
    cJSON* test;
    cJSON_ArrayForEach(test, tests) {
        tests_run++;

        const char* name = cJSON_GetObjectItem(test, "name")->valuestring;
        cJSON* template_ = cJSON_GetObjectItem(test, "template");
        cJSON* bindings_json = cJSON_GetObjectItem(test, "bindings");
        cJSON* expected = cJSON_GetObjectItem(test, "expected");

        /* Build Match from bindings */
        Match m;
        m.bindings = NULL;

        cJSON* binding;
        cJSON_ArrayForEach(binding, bindings_json) {
            /* Add binding */
            Binding* b = malloc(sizeof(Binding));
            b->name = strdup(binding->string);
            b->value = cJSON_Duplicate(binding, 1);
            b->next = m.bindings;
            m.bindings = b;
        }

        cJSON* result = rewrite_substitute(engine, template_, &m);

        if (json_equal(result, expected)) {
            printf("  PASS: %s\n", name);
            tests_passed++;
        } else {
            char* res_str = cJSON_PrintUnformatted(result);
            char* exp_str = cJSON_PrintUnformatted(expected);
            printf("FAIL: %s\n  got: %s\n  expected: %s\n", name, res_str, exp_str);
            free(res_str);
            free(exp_str);
        }

        cJSON_Delete(result);

        /* Free bindings */
        Binding* b = m.bindings;
        while (b) {
            Binding* next = b->next;
            free(b->name);
            cJSON_Delete(b->value);
            free(b);
            b = next;
        }
    }

    rewrite_engine_free(engine);
    cJSON_Delete(suite);
}

/* Test rewrite rules */
static void test_rewrite_rules(void) {
    char path[256];
    snprintf(path, sizeof(path), "%s/rewrite/rewrite_rules.json", TEST_VECTORS_PATH);

    char* content = read_file(path);
    if (!content) {
        printf("SKIP: %s not found\n", path);
        return;
    }

    cJSON* suite = cJSON_Parse(content);
    free(content);

    if (!suite) {
        printf("FAIL: Failed to parse %s\n", path);
        return;
    }

    cJSON* tests = cJSON_GetObjectItem(suite, "tests");
    cJSON* test;
    cJSON_ArrayForEach(test, tests) {
        tests_run++;

        const char* name = cJSON_GetObjectItem(test, "name")->valuestring;
        cJSON* rule_json = cJSON_GetObjectItem(test, "rule");
        cJSON* input = cJSON_GetObjectItem(test, "input");
        cJSON* expected = cJSON_GetObjectItem(test, "expected");
        int should_apply = cJSON_IsTrue(cJSON_GetObjectItem(test, "should_apply"));

        /* Build engine with single rule */
        RewriteEngine* engine = rewrite_engine_new();
        RuleSet* rs = ruleset_new("test", "test rules", "nat");

        cJSON* lhs = cJSON_Duplicate(cJSON_GetObjectItem(rule_json, "lhs"), 1);
        cJSON* rhs = cJSON_Duplicate(cJSON_GetObjectItem(rule_json, "rhs"), 1);
        const char* rule_name = cJSON_GetObjectItem(rule_json, "name")->valuestring;

        RewriteRule* rule = rewrite_rule_new(rule_name, lhs, rhs, 100);
        ruleset_add(rs, rule);
        rewrite_engine_add_ruleset(engine, rs);

        RewriteResult* result = rewrite_once(engine, input);

        if (should_apply) {
            if (result->success && json_equal(result->rewritten, expected)) {
                printf("  PASS: %s\n", name);
                tests_passed++;
            } else if (!result->success) {
                printf("FAIL: %s - rule should apply but didn't\n", name);
            } else {
                char* res_str = cJSON_PrintUnformatted(result->rewritten);
                char* exp_str = cJSON_PrintUnformatted(expected);
                printf("FAIL: %s\n  got: %s\n  expected: %s\n", name, res_str, exp_str);
                free(res_str);
                free(exp_str);
            }
        } else {
            if (!result->success) {
                printf("  PASS: %s\n", name);
                tests_passed++;
            } else {
                printf("FAIL: %s - rule should not apply but did\n", name);
            }
        }

        rewrite_result_free(result);
        rewrite_engine_free(engine);
    }

    cJSON_Delete(suite);
}

int main(void) {
    printf("=== E-graph Add/Extract Tests ===\n");
    test_egraph_add_extract();

    printf("\n=== Pattern Matching Tests ===\n");
    test_pattern_matching();

    printf("\n=== Substitution Tests ===\n");
    test_substitution();

    printf("\n=== Rewrite Rules Tests ===\n");
    test_rewrite_rules();

    printf("\n=== Summary ===\n");
    printf("%d/%d tests passed\n", tests_passed, tests_run);

    return tests_passed == tests_run ? 0 : 1;
}
