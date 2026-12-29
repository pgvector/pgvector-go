package pgx

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/pgvector/pgvector-go"
)

func RegisterTypes(ctx context.Context, conn *pgx.Conn) error {
	var vectorOid *uint32
	var vectorArrayOid *uint32
	var halfvecOid *uint32
	var halfvecArrayOid *uint32
	var sparsevecOid *uint32
	var sparsevecArrayOid *uint32
	err := conn.QueryRow(ctx, "SELECT to_regtype('vector')::oid, to_regtype('vector[]')::oid, to_regtype('halfvec')::oid, to_regtype('halfvec[]')::oid, to_regtype('sparsevec')::oid, to_regtype('sparsevec[]')::oid").Scan(&vectorOid, &vectorArrayOid, &halfvecOid, &halfvecArrayOid, &sparsevecOid, &sparsevecArrayOid)
	if err != nil {
		return err
	}

	if vectorOid == nil {
		return fmt.Errorf("vector type not found in the database")
	}

	tm := conn.TypeMap()
	registerType[pgvector.Vector](tm, "vector", vectorOid, vectorArrayOid, &VectorCodec{})

	if halfvecOid != nil {
		registerType[pgvector.HalfVector](tm, "halfvec", halfvecOid, halfvecArrayOid, &HalfVectorCodec{})
	}

	if sparsevecOid != nil {
		registerType[pgvector.SparseVector](tm, "sparsevec", sparsevecOid, sparsevecArrayOid, &SparseVectorCodec{})
	}

	return nil
}

func registerType[T any](tm *pgtype.Map, name string, oid *uint32, arrayOid *uint32, codec pgtype.Codec) {
	t := pgtype.Type{Name: name, OID: *oid, Codec: codec}
	tm.RegisterType(&t)

	// should never be nil
	if arrayOid != nil {
		arrayName := "_" + name
		tm.RegisterType(&pgtype.Type{Name: arrayName, OID: *arrayOid, Codec: &pgtype.ArrayCodec{ElementType: &t}})
		// Exec and simple protocol encode parameters without an OID.
		tm.RegisterDefaultPgType([]T(nil), arrayName)
		tm.RegisterDefaultPgType([]*T(nil), arrayName)
	}
}
