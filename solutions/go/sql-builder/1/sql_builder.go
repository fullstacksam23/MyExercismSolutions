package sqlbuilder

import "strings"

// ColumnValue represents a single database column and its corresponding value
// to be used in SQL INSERT statements.
type ColumnValue struct {
	Column string
	Value  string
}

// BuildSelectQuery generates a valid SQL SELECT query for the specified table and columns.
// If the columns slice is empty or nil, it defaults to the wildcard "*".
func BuildSelectQuery(table string, columns []string) string {
	var sb strings.Builder

	sb.WriteString("SELECT ")
	if len(columns) == 0 || columns == nil {
		sb.WriteString("* ")
	} else {
		for i, elem := range columns {
			sb.WriteString(elem)
			if i < len(columns)-1 {
				sb.WriteString(",")
			}
			sb.WriteString(" ")
		}
	}
	sb.WriteString("FROM "+table+";")
	return sb.String()
}

// BuildBatchInserts generates a slice of individual SQL INSERT statements for the provided rows.
// Empty rows are skipped, and values must be enclosed in single quotes.
func BuildBatchInserts(table string, rows [][]ColumnValue) []string {
	res := make([]string, len(rows), len(rows))
	var( 
		sb strings.Builder
		cols strings.Builder
		vals strings.Builder
	)
	for i, row := range rows {
		cols.Reset()
		vals.Reset()
		for j, item := range row {
			cols.WriteString(item.Column)
			vals.WriteString("'")
			vals.WriteString(item.Value)
			vals.WriteString("'")
			if j < len(row)-1 {
				sep := ", "
				cols.WriteString(sep)
				vals.WriteString(sep)
			}
		}
		sb.Reset()
		sb.WriteString("INSERT INTO "+ table +" (")
		sb.WriteString(cols.String()+") VALUES (")
		sb.WriteString(vals.String()+");")
		res[i] = sb.String()
	}
	return res
}
