package db

import "strings"

func excludedCol(driver, col string) string {
	if driver == "mysql" {
		return "VALUES(" + col + ")"
	}
	return "excluded." + col
}

func keepNonEmptyIdent(driver, table, col string) string {
	if driver == "mysql" {
		return "IF(VALUES(" + col + ") <> '', VALUES(" + col + "), " + table + "." + col + ")"
	}
	return "CASE WHEN excluded." + col + " <> '' THEN excluded." + col + " ELSE " + table + "." + col + " END"
}

func keepNonNullIdent(driver, table, col string) string {
	if driver == "mysql" {
		return "IF(VALUES(" + col + ") IS NOT NULL, VALUES(" + col + "), " + table + "." + col + ")"
	}
	return "CASE WHEN excluded." + col + " IS NOT NULL THEN excluded." + col + " ELSE " + table + "." + col + " END"
}

func keepPositiveIdent(driver, table, col string) string {
	if driver == "mysql" {
		return "IF(VALUES(" + col + ") > 0, VALUES(" + col + "), " + table + "." + col + ")"
	}
	return "CASE WHEN excluded." + col + " > 0 THEN excluded." + col + " ELSE " + table + "." + col + " END"
}

func escapeLike(s string) string {
	s = strings.ReplaceAll(s, "%", "")
	s = strings.ReplaceAll(s, "_", "")
	return s
}

func likePattern(kw string) string {
	return "%" + strings.ToLower(escapeLike(kw)) + "%"
}

func likeIgnoreCaseSQL(cols []string, kw string) (string, []any) {
	like := likePattern(kw)
	parts := make([]string, len(cols))
	args := make([]any, len(cols))
	for i, col := range cols {
		parts[i] = "LOWER(" + col + ") LIKE ?"
		args[i] = like
	}
	return strings.Join(parts, " OR "), args
}
