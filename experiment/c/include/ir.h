/**
 * Intermediate Representation types for the proof system.
 */

#ifndef IR_H
#define IR_H

#include <stdbool.h>
#include <stdint.h>
#include "cJSON.h"

#ifdef __cplusplus
extern "C" {
#endif

/** Expression type identifier */
typedef enum {
    EXPR_UNKNOWN,
    EXPR_VAR,
    EXPR_NAT,
    EXPR_BOOL,
    EXPR_ADD,
    EXPR_SUB,
    EXPR_MUL,
    EXPR_DIV,
    EXPR_MOD,
    EXPR_POW,
    EXPR_PRED,
    EXPR_SUCC,
    EXPR_IF,
    EXPR_EQ,
    EXPR_NE,
    EXPR_LT,
    EXPR_LE,
    EXPR_GT,
    EXPR_GE,
    EXPR_AND,
    EXPR_OR,
    EXPR_NOT,
    EXPR_EVENTUALLY,
    EXPR_ALWAYS,
    EXPR_UNTIL
} ExprType;

/** Spec defines the specification for a proof problem */
typedef struct {
    char* name;
    char* state;
    cJSON* inv;
    cJSON* goal;
    cJSON* step;
    cJSON* metric;
} Spec;

/** Candidate defines a candidate implementation */
typedef struct {
    char* name;
    cJSON* transform;
} Candidate;

/** Proof defines proof configuration */
typedef struct {
    char* name;
    bool auto_prove;
} Proof;

/** Document represents the top-level IR structure */
typedef struct {
    Spec spec;
    Candidate candidate;
    Proof proof;
} Document;

/**
 * Load a document from a JSON file.
 * @param path Path to JSON file.
 * @param out_doc Output parameter for document.
 * @return 0 on success, -1 on error.
 */
int ir_load_from_file(const char* path, Document* out_doc);

/**
 * Parse a document from a JSON object.
 * @param json JSON object to parse.
 * @param out_doc Output parameter for document.
 * @return 0 on success, -1 on error.
 */
int ir_parse_document(const cJSON* json, Document* out_doc);

/**
 * Free document resources.
 * @param doc Document to free (may be NULL).
 */
void ir_document_free(Document* doc);

/**
 * Validate a document for basic validity.
 * @param doc Document to validate.
 * @param out_error Output buffer for error message (may be NULL).
 * @param error_len Size of error buffer.
 * @return 0 if valid, -1 if invalid.
 */
int ir_validate(const Document* doc, char* out_error, int error_len);

/**
 * Get the expression type from a JSON value.
 * @param expr Expression to analyze.
 * @return Expression type.
 */
ExprType ir_expr_type(const cJSON* expr);

/**
 * Get the type name as a string.
 * @param type Expression type.
 * @return Type name (static string, do not free).
 */
const char* ir_expr_type_name(ExprType type);

/**
 * Extract variable name from a var expression.
 * @param expr Var expression.
 * @return Variable name, or NULL if not a var.
 */
const char* ir_as_var(const cJSON* expr);

/**
 * Extract natural number from a nat expression.
 * @param expr Nat expression.
 * @param out_value Output parameter for value.
 * @return 0 on success, -1 if not a nat.
 */
int ir_as_nat(const cJSON* expr, int64_t* out_value);

/**
 * Extract boolean from a bool expression.
 * @param expr Bool expression.
 * @param out_value Output parameter for value.
 * @return 0 on success, -1 if not a bool.
 */
int ir_as_bool(const cJSON* expr, bool* out_value);

/**
 * Extract operands from a binary expression.
 * @param expr Binary expression.
 * @param out_left Output parameter for left operand.
 * @param out_right Output parameter for right operand.
 * @return 0 on success, -1 if not binary.
 */
int ir_as_binary(const cJSON* expr, const cJSON** out_left, const cJSON** out_right);

/**
 * Extract operand from a unary expression.
 * @param expr Unary expression.
 * @param out_operand Output parameter for operand.
 * @return 0 on success, -1 if not unary.
 */
int ir_as_unary(const cJSON* expr, const cJSON** out_operand);

#ifdef __cplusplus
}
#endif

#endif /* IR_H */
