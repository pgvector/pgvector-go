package pgvector_test

import (
	"encoding/binary"
	"reflect"
	"slices"
	"testing"

	"github.com/pgvector/pgvector-go"
	pgxvec "github.com/pgvector/pgvector-go/pgx"
	"github.com/x448/float16"
)

func TestHalfVectorEncodeBinary(t *testing.T) {
	vec := pgvector.NewHalfVector([]float32{1, 2, 3})
	buf := make([]byte, 0)
	got, err := encodeBinary(vec, buf)
	if err != nil {
		panic(err)
	}
	want := make([]byte, 0)
	want = binary.BigEndian.AppendUint16(want, 3)
	want = binary.BigEndian.AppendUint16(want, 0)
	want = binary.BigEndian.AppendUint16(want, float16.Fromfloat32(1.0).Bits())
	want = binary.BigEndian.AppendUint16(want, float16.Fromfloat32(2.0).Bits())
	want = binary.BigEndian.AppendUint16(want, float16.Fromfloat32(3.0).Bits())
	if !reflect.DeepEqual(got, want) {
		t.Error()
	}
}

func TestHalfVectorEncodeBinaryHighDimensions(t *testing.T) {
	vec := pgvector.NewHalfVector(slices.Repeat([]float32{1}, 32768))
	buf := make([]byte, 0)
	_, err := encodeBinary(vec, buf)
	if err == nil || err.Error() != "too many dimensions" {
		t.Error()
	}
}

func TestHalfVectorDecodeBinary(t *testing.T) {
	var vec pgvector.HalfVector
	buf := make([]byte, 0)
	buf = binary.BigEndian.AppendUint16(buf, 3)
	buf = binary.BigEndian.AppendUint16(buf, 0)
	buf = binary.BigEndian.AppendUint16(buf, float16.Fromfloat32(1.0).Bits())
	buf = binary.BigEndian.AppendUint16(buf, float16.Fromfloat32(2.0).Bits())
	buf = binary.BigEndian.AppendUint16(buf, float16.Fromfloat32(3.0).Bits())
	err := decodeBinary(&vec, buf)
	if err != nil {
		panic(err)
	}
	if !reflect.DeepEqual(vec.Slice(), []float32{1, 2, 3}) {
		t.Error()
	}
}

func TestHalfVectorDecodeBinaryZeroLength(t *testing.T) {
	var vec pgvector.HalfVector
	buf := make([]byte, 0)
	err := decodeBinary(&vec, buf)
	if err == nil || err.Error() != "invalid length" {
		t.Error()
	}
}

func TestHalfVectorDecodeBinaryNegativeDimensions(t *testing.T) {
	var vec pgvector.HalfVector
	buf := []byte{255, 255, 0, 0}
	err := decodeBinary(&vec, buf)
	if err == nil || err.Error() != "negative dimensions" {
		t.Error()
	}
}

func TestHalfVectorDecodeBinaryNonZeroUnused(t *testing.T) {
	var vec pgvector.HalfVector
	buf := []byte{0, 0, 0, 1}
	err := decodeBinary(&vec, buf)
	if err == nil || err.Error() != "expected unused to be 0" {
		t.Error()
	}
}

func encodeBinary(vec pgvector.HalfVector, buf []byte) ([]byte, error) {
	return (pgxvec.HalfVectorCodec{}).PlanEncode(nil, 0, 1, vec).Encode(vec, buf)
}

func decodeBinary(vec *pgvector.HalfVector, buf []byte) error {
	v, err := (pgxvec.HalfVectorCodec{}).DecodeValue(nil, 0, 1, buf)
	if err != nil {
		return err
	}
	vec.SetSlice(v.(pgvector.HalfVector).Slice())
	return nil
}
