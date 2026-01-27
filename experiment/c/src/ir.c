/**
 * Intermediate Representation types for the proof system.
 */

#include "ir.h"
#include <stdlib.h>
#include <string.h>
#include <stdio.h>

/* Read entire file into string */
static char* read_file(const char* path) {
    FILE* f = fopen(path, "rb");
    if (!f) return NULL;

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

int ir_load_from_file(const char* path, Document* out_doc) {
    char* content = read_file(path);
    if (!content) {
        return -1;
    }

    cJSON* json = cJSON_Parse(content);
    free(content);

    if (!json) {
        return -1;
    }

    int result = ir_parse_document(json, out_doc);
    cJSON_Delete(json);
    return result;
}

int ir_parse_document(const cJSON* json, Document* out_doc) {
    memset(out_doc, 0, sizeof(Document));

    /* Parse spec */
    cJSON* spec = cJSON_GetObjectItem(json, "spec");
    if (!spec) return -1;

    cJSON* name = cJSON_GetObjectItem(spec, "name");
    if (cJSON_IsString(name)) {
        out_doc->spec.name = strdup(name->valuestring);
    }

    cJSON* state = cJSON_GetObjectItem(spec, "state");
    if (cJSON_IsString(state)) {
        out_doc->spec.state = strdup(state->valuestring);
    }

    cJSON* inv = cJSON_GetObjectItem(spec, "inv");
    if (inv) {
        out_doc->spec.inv = cJSON_Duplicate(inv, 1);
    }

    cJSON* goal = cJSON_GetObjectItem(spec, "goal");
    if (goal) {
        out_doc->spec.goal = cJSON_Duplicate(goal, 1);
    }

    cJSON* step = cJSON_GetObjectItem(spec, "step");
    if (step) {
        out_doc->spec.step = cJSON_Duplicate(step, 1);
    }

    cJSON* metric = cJSON_GetObjectItem(spec, "metric");
    if (metric) {
        out_doc->spec.metric = cJSON_Duplicate(metric, 1);
    }

    /* Parse candidate */
    cJSON* candidate = cJSON_GetObjectItem(json, "candidate");
    if (!candidate) return -1;

    name = cJSON_GetObjectItem(candidate, "name");
    if (cJSON_IsString(name)) {
        out_doc->candidate.name = strdup(name->valuestring);
    }

    cJSON* transform = cJSON_GetObjectItem(candidate, "transform");
    if (transform) {
        out_doc->candidate.transform = cJSON_Duplicate(transform, 1);
    }

    /* Parse proof */
    cJSON* proof = cJSON_GetObjectItem(json, "proof");
    if (!proof) return -1;

    name = cJSON_GetObjectItem(proof, "name");
    if (cJSON_IsString(name)) {
        out_doc->proof.name = strdup(name->valuestring);
    }

    cJSON* auto_prove = cJSON_GetObjectItem(proof, "auto");
    out_doc->proof.auto_prove = cJSON_IsTrue(auto_prove);

    return 0;
}

void ir_document_free(Document* doc) {
    if (!doc) return;

    free(doc->spec.name);
    free(doc->spec.state);
    cJSON_Delete(doc->spec.inv);
    cJSON_Delete(doc->spec.goal);
    cJSON_Delete(doc->spec.step);
    cJSON_Delete(doc->spec.metric);

    free(doc->candidate.name);
    cJSON_Delete(doc->candidate.transform);

    free(doc->proof.name);
}

int ir_validate(const Document* doc, char* out_error, int error_len) {
    if (!doc->spec.name || strlen(doc->spec.name) == 0) {
        if (out_error) snprintf(out_error, error_len, "spec.name is required");
        return -1;
    }
    if (!doc->spec.state || strlen(doc->spec.state) == 0) {
        if (out_error) snprintf(out_error, error_len, "spec.state is required");
        return -1;
    }
    if (!doc->candidate.name || strlen(doc->candidate.name) == 0) {
        if (out_error) snprintf(out_error, error_len, "candidate.name is required");
        return -1;
    }
    if (!doc->proof.name || strlen(doc->proof.name) == 0) {
        if (out_error) snprintf(out_error, error_len, "proof.name is required");
        return -1;
    }
    return 0;
}

ExprType ir_expr_type(const cJSON* expr) {
    if (!cJSON_IsObject(expr)) {
        return EXPR_UNKNOWN;
    }

    cJSON* c = expr->child;
    if (!c || !c->string) {
        return EXPR_UNKNOWN;
    }

    const char* op = c->string;

    if (strcmp(op, "var") == 0) return EXPR_VAR;
    if (strcmp(op, "nat") == 0) return EXPR_NAT;
    if (strcmp(op, "bool") == 0) return EXPR_BOOL;
    if (strcmp(op, "add") == 0) return EXPR_ADD;
    if (strcmp(op, "sub") == 0) return EXPR_SUB;
    if (strcmp(op, "mul") == 0) return EXPR_MUL;
    if (strcmp(op, "div") == 0) return EXPR_DIV;
    if (strcmp(op, "mod") == 0) return EXPR_MOD;
    if (strcmp(op, "pow") == 0) return EXPR_POW;
    if (strcmp(op, "pred") == 0) return EXPR_PRED;
    if (strcmp(op, "succ") == 0) return EXPR_SUCC;
    if (strcmp(op, "if") == 0) return EXPR_IF;
    if (strcmp(op, "eq") == 0) return EXPR_EQ;
    if (strcmp(op, "ne") == 0) return EXPR_NE;
    if (strcmp(op, "lt") == 0) return EXPR_LT;
    if (strcmp(op, "le") == 0) return EXPR_LE;
    if (strcmp(op, "gt") == 0) return EXPR_GT;
    if (strcmp(op, "ge") == 0) return EXPR_GE;
    if (strcmp(op, "and") == 0) return EXPR_AND;
    if (strcmp(op, "or") == 0) return EXPR_OR;
    if (strcmp(op, "not") == 0) return EXPR_NOT;
    if (strcmp(op, "eventually") == 0) return EXPR_EVENTUALLY;
    if (strcmp(op, "always") == 0) return EXPR_ALWAYS;
    if (strcmp(op, "until") == 0) return EXPR_UNTIL;

    return EXPR_UNKNOWN;
}

const char* ir_expr_type_name(ExprType type) {
    switch (type) {
        case EXPR_VAR: return "var";
        case EXPR_NAT: return "nat";
        case EXPR_BOOL: return "bool";
        case EXPR_ADD: return "add";
        case EXPR_SUB: return "sub";
        case EXPR_MUL: return "mul";
        case EXPR_DIV: return "div";
        case EXPR_MOD: return "mod";
        case EXPR_POW: return "pow";
        case EXPR_PRED: return "pred";
        case EXPR_SUCC: return "succ";
        case EXPR_IF: return "if";
        case EXPR_EQ: return "eq";
        case EXPR_NE: return "ne";
        case EXPR_LT: return "lt";
        case EXPR_LE: return "le";
        case EXPR_GT: return "gt";
        case EXPR_GE: return "ge";
        case EXPR_AND: return "and";
        case EXPR_OR: return "or";
        case EXPR_NOT: return "not";
        case EXPR_EVENTUALLY: return "eventually";
        case EXPR_ALWAYS: return "always";
        case EXPR_UNTIL: return "until";
        default: return "unknown";
    }
}

const char* ir_as_var(const cJSON* expr) {
    cJSON* var = cJSON_GetObjectItem(expr, "var");
    if (cJSON_IsString(var)) {
        return var->valuestring;
    }
    return NULL;
}

int ir_as_nat(const cJSON* expr, int64_t* out_value) {
    cJSON* nat = cJSON_GetObjectItem(expr, "nat");
    if (cJSON_IsNumber(nat)) {
        *out_value = (int64_t)nat->valuedouble;
        return 0;
    }
    return -1;
}

int ir_as_bool(const cJSON* expr, bool* out_value) {
    cJSON* b = cJSON_GetObjectItem(expr, "bool");
    if (cJSON_IsBool(b)) {
        *out_value = cJSON_IsTrue(b);
        return 0;
    }
    return -1;
}

int ir_as_binary(const cJSON* expr, const cJSON** out_left, const cJSON** out_right) {
    if (!cJSON_IsObject(expr)) return -1;

    cJSON* c = expr->child;
    if (!c) return -1;

    if (!cJSON_IsArray(c)) return -1;
    if (cJSON_GetArraySize(c) != 2) return -1;

    *out_left = cJSON_GetArrayItem(c, 0);
    *out_right = cJSON_GetArrayItem(c, 1);
    return 0;
}

int ir_as_unary(const cJSON* expr, const cJSON** out_operand) {
    if (!cJSON_IsObject(expr)) return -1;

    cJSON* c = expr->child;
    if (!c) return -1;

    *out_operand = c;
    return 0;
}
