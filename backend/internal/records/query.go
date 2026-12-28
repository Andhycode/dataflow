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

// sortSpec mendefinisikan spesifikasi sorting untuk keyset pagination.
type sortSpec struct {
	orderBy         string // forward ORDER BY clause
	reverseOrderBy  string // reverse ORDER BY clause
	column          string // nama kolom sorting
	forwardPred     string // predikat forward (kosong jika pakai tuple comparison)
	reversePred     string // predikat reverse (kosong jika pakai tuple comparison)
	forwardComp     string // ">" atau "<" untuk tuple comparison forward
	reverseComp     string // ">" atau "<" untuk tuple comparison reverse
	useExplicitPred bool   // true jika predikat harus pakai bentuk eksplisit (created_at ASC)
}

// sortingSpec mengembalikan spesifikasi sorting untuk kombinasi sort dan order.
func sortingSpec(sort Sort, order Order) (*sortSpec, error) {
	var column string
	switch sort {
	case SortCreatedAt:
		column = "records.created_at"
	case SortAmount:
		column = "records.amount"
	default:
		return nil, validationError("sort tidak valid")
	}

	switch order {
	case OrderAsc:
		if sort == SortCreatedAt {
			// Mixed direction: created_at ASC, id DESC.
			// Tuple comparison (created_at, id) > cursor tidak valid karena id berarah DESC.
			// Forward (Next): record lebih baru → created_at > cursor OR (created_at = cursor AND id < cursor_id)
			// Reverse (Previous): record lebih lama → created_at < cursor OR (created_at = cursor AND id > cursor_id)
			return &sortSpec{
				orderBy:         column + " ASC, records.id DESC",
				reverseOrderBy:  column + " DESC, records.id ASC",
				column:          column,
				forwardPred:     column + " > %s OR (" + column + " = %s AND records.id < %s)",
				reversePred:     column + " < %s OR (" + column + " = %s AND records.id > %s)",
				useExplicitPred: true,
			}, nil
		}
		return &sortSpec{
			orderBy:         column + " ASC, records.id ASC",
			reverseOrderBy:  column + " DESC, records.id DESC",
			column:          column,
			forwardComp:     ">",
			reverseComp:     "<",
			useExplicitPred: false,
		}, nil
	case OrderDesc:
		return &sortSpec{
			orderBy:         column + " DESC, records.id DESC",
			reverseOrderBy:  column + " ASC, records.id ASC",
			column:          column,
			forwardComp:     "<",
			reverseComp:     ">",
			useExplicitPred: false,
		}, nil
	default:
		return nil, validationError("order tidak valid")
	}
}

// cursorArgs mengembalikan nilai argumen untuk predikat cursor berdasarkan sorting.
// keysetPredicate menyusun predikat keyset dari sortSpec. Dipakai oleh query
// list dan pemindaian anchor agar keduanya memakai batas keyset yang sama.
func keysetPredicate(spec *sortSpec, direction Direction, valueArg, idArg string) string {
	if spec.useExplicitPred {
		pred := spec.forwardPred
		if direction == DirectionReverse {
			pred = spec.reversePred
		}
		return "(" + fmt.Sprintf(pred, valueArg, valueArg, idArg) + ")"
	}
	comp := spec.forwardComp
	if direction == DirectionReverse {
		comp = spec.reverseComp
	}
	return fmt.Sprintf(
		"(%s, records.id) %s (%s, %s)",
		spec.column,
		comp,
		valueArg,
		idArg,
	)
}

func cursorArgs(cursor Cursor, sort Sort) (any, any, error) {
	switch sort {
	case SortCreatedAt:
		value, err := time.Parse(time.RFC3339Nano, cursor.Value)
		if err != nil {
			return nil, nil, validationError("cursor tidak valid")
		}
		return value, cursor.ID, nil
	case SortAmount:
		var value pgtype.Numeric
		if err := value.Scan(cursor.Value); err != nil || !value.Valid {
			return nil, nil, validationError("cursor tidak valid")
		}
		return value, cursor.ID, nil
	default:
		return nil, nil, validationError("sort tidak valid")
	}
}

// buildListQuery menyusun SQL dari fragmen konstan. Seluruh nilai user masuk
// sebagai argumen parameterized.
func buildListQuery(params ListParams) (string, []any, error) {
	if params.Direction == "" {
		params.Direction = DirectionForward
	}
	if err := params.Validate(); err != nil {
		return "", nil, err
	}

	spec, err := sortingSpec(params.Sort, params.Order)
	if err != nil {
		return "", nil, err
	}

	args := make([]any, 0, 10)
	addArg := func(value any) string {
		args = append(args, value)
		return "$" + strconv.Itoa(len(args))
	}

	// Filter argumen yang selalu ada: category dan status.
	var categoryArg, statusArg string
	if params.Category != "" {
		categoryArg = addArg(params.Category)
	}
	if params.Status != "" {
		statusArg = addArg(params.Status)
	}

	// Cursor argumen.
	var cursorValueArg, cursorIdArg string
	if params.Cursor != nil {
		value, id, err := cursorArgs(*params.Cursor, params.Sort)
		if err != nil {
			return "", nil, err
		}
		cursorValueArg = addArg(value)
		cursorIdArg = addArg(id)
	}

	// LIMIT selalu limit+1 untuk mendeteksi has_more di arah query.
	limitArg := addArg(params.Limit + 1)

	// Membangun WHERE clause berdasarkan direction.
	buildWhere := func(extraFilters ...string) string {
		filters := make([]string, 0, 5)
		if categoryArg != "" {
			filters = append(filters, "category = "+categoryArg)
		}
		if statusArg != "" {
			filters = append(filters, "status = "+statusArg)
		}
		if cursorValueArg != "" {
			filters = append(filters, keysetPredicate(spec, params.Direction, cursorValueArg, cursorIdArg))
		}
		filters = append(filters, extraFilters...)
		return strings.Join(filters, " AND ")
	}

	if params.Query != "" {
		codeArg := addArg(params.Query)
		nameArg := addArg("%" + escapeLike(params.Query) + "%")

		whereCode := buildWhere("code = " + codeArg)
		whereName := buildWhere("name ILIKE " + nameArg + " ESCAPE '\\'")

		// Urutan luar mengikuti direction.
		outerOrderBy := spec.orderBy
		if params.Direction == DirectionReverse {
			outerOrderBy = spec.reverseOrderBy
		}
		outerOrderBy = strings.ReplaceAll(outerOrderBy, "records.", "")

		query := fmt.Sprintf(
			"SELECT id, code, name, category, status, amount_text, created_at FROM ("+
				"SELECT id, code, name, category, status, amount::text AS amount_text, amount, created_at FROM records WHERE %s "+
				"UNION "+
				"SELECT id, code, name, category, status, amount::text AS amount_text, amount, created_at FROM records WHERE %s "+
				") AS u ORDER BY %s LIMIT %s",
			whereCode, whereName, outerOrderBy, limitArg,
		)
		return query, args, nil
	}

	where := buildWhere()

	// Urutan utama mengikuti direction.
	orderBy := spec.orderBy
	if params.Direction == DirectionReverse {
		orderBy = spec.reverseOrderBy
	}

	var query strings.Builder
	query.WriteString("SELECT id, code, name, category, status, amount::text AS amount_text, created_at FROM records")
	if where != "" {
		query.WriteString(" WHERE ")
		query.WriteString(where)
	}
	query.WriteString(" ORDER BY ")
	query.WriteString(orderBy)
	query.WriteString(" LIMIT ")
	query.WriteString(limitArg)

	return query.String(), args, nil
}

// buildProbeQuery menyusun SQL untuk probe keberadaan record di arah lawan.
// Digunakan untuk menentukan has_more di arah yang tidak di-query utama.
func buildProbeQuery(params ListParams) (string, []any, error) {
	if params.Direction == "" {
		params.Direction = DirectionForward
	}
	if err := params.Validate(); err != nil {
		return "", nil, err
	}

	spec, err := sortingSpec(params.Sort, params.Order)
	if err != nil {
		return "", nil, err
	}

	args := make([]any, 0, 8)
	addArg := func(value any) string {
		args = append(args, value)
		return "$" + strconv.Itoa(len(args))
	}

	var categoryArg, statusArg string
	if params.Category != "" {
		categoryArg = addArg(params.Category)
	}
	if params.Status != "" {
		statusArg = addArg(params.Status)
	}

	if params.Cursor == nil {
		// Tidak ada cursor, tidak ada record di arah lawan dari halaman pertama.
		return "SELECT 1 FROM records WHERE 1 = 0", args, nil
	}

	value, id, err := cursorArgs(*params.Cursor, params.Sort)
	if err != nil {
		return "", nil, err
	}
	cursorValueArg := addArg(value)
	cursorIdArg := addArg(id)

	// Probe mengarah ke arah lawan dari direction query.
	var comp string
	var pred string
	if params.Direction == DirectionForward {
		// Probe reverse: apakah ada record sebelum cursor di urutan forward?
		// Gunakan predikat reverse dari cursor.
		if spec.useExplicitPred {
			pred = fmt.Sprintf(spec.reversePred, cursorValueArg, cursorValueArg, cursorIdArg)
		} else {
			comp = spec.reverseComp
		}
	} else {
		// Probe forward: apakah ada record setelah cursor di urutan forward?
		// Gunakan predikat forward dari cursor.
		if spec.useExplicitPred {
			pred = fmt.Sprintf(spec.forwardPred, cursorValueArg, cursorValueArg, cursorIdArg)
		} else {
			comp = spec.forwardComp
		}
	}

	filters := make([]string, 0, 5)
	if categoryArg != "" {
		filters = append(filters, "category = "+categoryArg)
	}
	if statusArg != "" {
		filters = append(filters, "status = "+statusArg)
	}
	if params.Query != "" {
		codeArg := addArg(params.Query)
		nameArg := addArg("%" + escapeLike(params.Query) + "%")
		filters = append(filters, "(code = "+codeArg+" OR name ILIKE "+nameArg+" ESCAPE '\\')")
	}
	if pred != "" {
		filters = append(filters, "("+pred+")")
	} else {
		filters = append(filters, fmt.Sprintf(
			"(%s, records.id) %s (%s, %s)",
			spec.column,
			comp,
			cursorValueArg,
			cursorIdArg,
		))
	}

	query := "SELECT 1 FROM records WHERE " + strings.Join(filters, " AND ") + " LIMIT 1"
	return query, args, nil
}

func escapeLike(value string) string {
	return likeEscaper.Replace(value)
}
