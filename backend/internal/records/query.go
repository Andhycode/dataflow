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

	orderBy, sortColumn, comparison, err := sortingSQL(params.Sort, params.Order)
	if err != nil {
		return "", nil, err
	}

	args := make([]any, 0, 8)
	addArg := func(value any) string {
		args = append(args, value)
		return "$" + strconv.Itoa(len(args))
	}

	// Saat pencarian teks aktif, pisahkan pencocokan kode eksak dan substring
	// nama menjadi dua cabang UNION agar masing-masing dapat memakai indeks
	// yang sesuai (records_code_uidx dan records_name_trgm_idx). UNION juga
	// menghapus duplikat baris yang cocok di kedua cabang.
	if params.Query != "" {
		codeArg := addArg(params.Query)
		nameArg := addArg("%" + escapeLike(params.Query) + "%")

		var categoryArg, statusArg string
		if params.Category != "" {
			categoryArg = addArg(params.Category)
		}
		if params.Status != "" {
			statusArg = addArg(params.Status)
		}

		var cursorValueArg, cursorIdArg string
		if params.Cursor != nil {
			value, err := cursorArgument(*params.Cursor, params.Sort)
			if err != nil {
				return "", nil, err
			}
			cursorValueArg = addArg(value)
			cursorIdArg = addArg(params.Cursor.ID)
		}

		limitArg := addArg(params.Limit + 1)

		buildFilters := func(searchCond string) string {
			filters := []string{searchCond}
			if categoryArg != "" {
				filters = append(filters, "category = "+categoryArg)
			}
			if statusArg != "" {
				filters = append(filters, "status = "+statusArg)
			}
			if cursorValueArg != "" {
				filters = append(filters, fmt.Sprintf(
					"(%s, records.id) %s (%s, %s)",
					sortColumn,
					comparison,
					cursorValueArg,
					cursorIdArg,
				))
			}
			return strings.Join(filters, " AND ")
		}

		codeWhere := buildFilters("code = " + codeArg)
		nameWhere := buildFilters("name ILIKE " + nameArg + " ESCAPE '\\'")
		outerOrderBy := strings.ReplaceAll(orderBy, "records.", "")

		query := fmt.Sprintf(
			"SELECT id, code, name, category, status, amount_text, created_at FROM ("+
				"SELECT id, code, name, category, status, amount::text AS amount_text, amount, created_at FROM records WHERE %s "+
				"UNION "+
				"SELECT id, code, name, category, status, amount::text AS amount_text, amount, created_at FROM records WHERE %s "+
				") AS u ORDER BY %s LIMIT %s",
			codeWhere, nameWhere, outerOrderBy, limitArg,
		)
		return query, args, nil
	}

	where := make([]string, 0, 4)
	if params.Category != "" {
		where = append(where, "category = "+addArg(params.Category))
	}
	if params.Status != "" {
		where = append(where, "status = "+addArg(params.Status))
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
