package ent

import (
	"entgo.io/ent/dialect/sql"
)

func distance(column, op string, value any) sql.Querier {
	return sql.ExprFunc(func(b *sql.Builder) {
		b.WriteByte('(').Ident(column).WriteString(op).Arg(value).WriteByte(')')
	})
}

func L2Distance(column string, value any) sql.Querier {
	return distance(column, " <-> ", value)
}

func MaxInnerProduct(column string, value any) sql.Querier {
	return distance(column, " <#> ", value)
}

func CosineDistance(column string, value any) sql.Querier {
	return distance(column, " <=> ", value)
}

func L1Distance(column string, value any) sql.Querier {
	return distance(column, " <+> ", value)
}

func HammingDistance(column string, value any) sql.Querier {
	return distance(column, " <~> ", value)
}

func JaccardDistance(column string, value any) sql.Querier {
	return distance(column, " <%> ", value)
}
