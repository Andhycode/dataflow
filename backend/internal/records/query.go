package records

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

var likeEscaper = strings.NewReplacer(
	`\`, `\\`,
	`%`, `\%`,
	`_`, `\_`,
)

// buildListQuery menyusun SQL dari fragmen konstan. Seluruh nilai user masuk
// sebagai argumen parameterized.
func buildListQuery(params ListParams) (string, []any, error) {
	if err := params.Validate(); err != nil {
		return "", nil, err
	}

	where := make([]string, 0, 4)
	args := make([]any, 0, 7)
	addArg := func(value any) string {
		args = append(args, value)
		return "$" + strconv.Itoa(len(args))
	}

	if params.Category != "" {
		where = append(where, "category = "+addArg(params.Category))
	}
	if params.Status != "" {
		where = append(where, "status = "+addArg(params.Status))
	}
	if params.Query != "" {
		codeArg := addArg(params.Query)
		nameArg := addArg("%" + escapeLike(params.Query) + "%")
		where = append(where, fmt.Sprintf(
			"(code = %s OR name ILIKE %s ESCAPE '\\')",
			codeArg,
			nameArg,
		))
	}

	orderBy, sortColumn, comparison, err := sortingSQL(params.Sort, params.Order)
	if err != nil {
		return "", nil, err
	}

	if params.Cursor != nil {
		value, err := cursorArgument(*params.Cursor, params.Sort)
		if err != nil {
			return "", nil, err
		}
		valueArg := addArg(value)
		idArg := addArg(params.Cursor.ID)
		where = append(where, fmt.Sprintf(
			"(%s, records.id) %s (%s, %s)",
			sortColumn,
			comparison,
			valueArg,
			idArg,
		))
	}

	limitArg := addArg(params.Limit + 1)

	// Alias teks sengaja berbeda dari nama kolom agar ORDER BY amount merujuk
	// kolom NUMERIC, bukan output teks. Response tetap mengirim amount::text.
	var query strings.Builder
	query.WriteString("SELECT id, code, name, category, status, amount::text AS amount_text, created_at FROM records")
	if len(where) > 0 {
		query.WriteString(" WHERE ")
		query.WriteString(strings.Join(where, " AND "))
	}
	query.WriteString(" ORDER BY ")
	query.WriteString(orderBy)
	query.WriteString(" LIMIT ")
	query.WriteString(limitArg)

	return query.String(), args, nil
}

func sortingSQL(sort Sort, order Order) (orderBy, column, comparison string, err error) {
	switch sort {
	case SortCreatedAt:
		column = "records.created_at"
	case SortAmount:
		column = "records.amount"
	default:
		return "", "", "", validationError("sort tidak valid")
	}

	switch order {
	case OrderAsc:
		return column + " ASC, records.id ASC", column, ">", nil
	case OrderDesc:
		return column + " DESC, records.id DESC", column, "<", nil
	default:
		return "", "", "", validationError("order tidak valid")
	}
}

func cursorArgument(cursor Cursor, sort Sort) (any, error) {
	switch sort {
	case SortCreatedAt:
		value, err := time.Parse(time.RFC3339Nano, cursor.Value)
		if err != nil {
			return nil, validationError("cursor tidak valid")
		}
		return value, nil
	case SortAmount:
		var value pgtype.Numeric
		if err := value.Scan(cursor.Value); err != nil || !value.Valid {
			return nil, validationError("cursor tidak valid")
		}
		return value, nil
	default:
		return nil, validationError("cursor tidak valid")
	}
}

func escapeLike(value string) string {
	return likeEscaper.Replace(value)
}
