package pgvector

import (
	"database/sql"
	"database/sql/driver"
	"encoding/binary"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// SparseVector is a wrapper to implement sql.Scanner and driver.Valuer.
type SparseVector struct {
	dim     int32
	indices []int32
	values  []float32
}

// NewSparseVector creates a new SparseVector from a slice of float32.
func NewSparseVector(vec []float32) SparseVector {
	if len(vec) > math.MaxInt32 {
		// TODO return error
		panic("too many elements")
	}
	dim := int32(len(vec))
	indices := make([]int32, 0)
	values := make([]float32, 0)
	for i, v := range vec {
		if v != 0 {
			indices = append(indices, int32(i))
			values = append(values, v)
		}
	}
	return SparseVector{dim: dim, indices: indices, values: values}
}

// NewSparseVectorFromMap creates a new SparseVector from a map of non-zero elements.
func NewSparseVectorFromMap(elements map[int32]float32, dim int32) (SparseVector, error) {
	if dim < 0 {
		return SparseVector{}, fmt.Errorf("negative dimensions")
	}
	indices := make([]int32, 0, len(elements))
	values := make([]float32, 0, len(elements))
	for k, v := range elements {
		if k < 0 || k >= dim {
			return SparseVector{}, fmt.Errorf("index out of bounds")
		}
		if v != 0 {
			indices = append(indices, k)
		}
	}
	slices.Sort(indices)
	for _, k := range indices {
		values = append(values, elements[k])
	}
	return SparseVector{dim: dim, indices: indices, values: values}, nil
}

// Dimensions returns the number of dimensions.
func (v SparseVector) Dimensions() int32 {
	return v.dim
}

// Indices returns the non-zero indices.
func (v SparseVector) Indices() []int32 {
	return v.indices
}

// Values returns the non-zero values.
func (v SparseVector) Values() []float32 {
	return v.values
}

// Slice returns a slice of float32.
func (v SparseVector) Slice() []float32 {
	vec := make([]float32, v.dim)
	for i := 0; i < len(v.indices); i++ {
		vec[v.indices[i]] = v.values[i]
	}
	return vec
}

// String returns a string representation of the sparse vector.
func (v SparseVector) String() string {
	buf := make([]byte, 0, 13+27*len(v.indices))
	buf = append(buf, '{')

	for i := 0; i < len(v.indices); i++ {
		if i > 0 {
			buf = append(buf, ',')
		}
		buf = strconv.AppendInt(buf, int64(v.indices[i])+1, 10)
		buf = append(buf, ':')
		buf = strconv.AppendFloat(buf, float64(v.values[i]), 'f', -1, 32)
	}

	buf = append(buf, '}')
	buf = append(buf, '/')
	buf = strconv.AppendInt(buf, int64(v.dim), 10)
	return string(buf)
}

// Parse parses a string representation of a sparse vector.
func (v *SparseVector) Parse(s string) error {
	sp := strings.SplitN(s, "/", 2)
	if len(sp) != 2 {
		return fmt.Errorf("malformed sparsevec literal")
	}

	dim64, err := strconv.ParseInt(sp[1], 10, 32)
	if err != nil {
		return err
	}
	dim := int32(dim64)

	if len(sp[0]) < 2 || sp[0][0] != '{' || sp[0][len(sp[0])-1] != '}' {
		return fmt.Errorf("malformed sparsevec literal")
	}

	elements := []string{}
	if len(sp[0]) > 2 {
		elements = strings.Split(sp[0][1:len(sp[0])-1], ",")
	}

	indices := make([]int32, 0, len(elements))
	values := make([]float32, 0, len(elements))

	for i := 0; i < len(elements); i++ {
		ep := strings.SplitN(elements[i], ":", 2)
		if len(ep) != 2 {
			return fmt.Errorf("malformed sparsevec literal")
		}

		n, err := strconv.ParseInt(ep[0], 10, 32)
		if err != nil {
			return err
		}
		indices = append(indices, int32(n)-1)

		n2, err := strconv.ParseFloat(ep[1], 32)
		if err != nil {
			return err
		}
		values = append(values, float32(n2))
	}

	err = validate(dim, indices, values)
	if err != nil {
		return err
	}

	v.dim = dim
	v.indices = indices
	v.values = values
	return nil
}

// EncodeBinary encodes a binary representation of the sparse vector.
func (v SparseVector) EncodeBinary(buf []byte) (newBuf []byte, err error) {
	nnz := len(v.indices)
	if nnz > math.MaxInt32 {
		return nil, fmt.Errorf("too many elements")
	}
	buf = slices.Grow(buf, 12+8*nnz)
	buf = binary.BigEndian.AppendUint32(buf, uint32(v.dim))
	buf = binary.BigEndian.AppendUint32(buf, uint32(nnz))
	buf = binary.BigEndian.AppendUint32(buf, 0)
	for _, v := range v.indices {
		buf = binary.BigEndian.AppendUint32(buf, uint32(v))
	}
	for _, v := range v.values {
		buf = binary.BigEndian.AppendUint32(buf, math.Float32bits(v))
	}
	return buf, nil
}

// DecodeBinary decodes a binary representation of a sparse vector.
func (v *SparseVector) DecodeBinary(buf []byte) error {
	if len(buf) < 12 {
		return fmt.Errorf("invalid length")
	}

	dim := int32(binary.BigEndian.Uint32(buf[0:4]))
	if dim < 0 {
		return fmt.Errorf("negative dimensions")
	}

	nnz := int(int32(binary.BigEndian.Uint32(buf[4:8])))
	if nnz < 0 {
		return fmt.Errorf("negative number of elements")
	}

	unused := binary.BigEndian.Uint32(buf[8:12])
	if unused != 0 {
		return fmt.Errorf("expected unused to be 0")
	}

	if (len(buf)-12)/8 != nnz || (len(buf)-12)%8 != 0 {
		return fmt.Errorf("invalid length")
	}

	indices := make([]int32, 0, nnz)
	values := make([]float32, 0, nnz)
	offset := 12

	for range nnz {
		indices = append(indices, int32(binary.BigEndian.Uint32(buf[offset:offset+4])))
		offset += 4
	}

	for range nnz {
		values = append(values, math.Float32frombits(binary.BigEndian.Uint32(buf[offset:offset+4])))
		offset += 4
	}

	err := validate(dim, indices, values)
	if err != nil {
		return err
	}

	v.dim = dim
	v.indices = indices
	v.values = values
	return nil
}

func validate(dim int32, indices []int32, values []float32) error {
	if dim < 0 {
		return fmt.Errorf("negative dimensions")
	}

	for _, index := range indices {
		if index < 0 || index >= dim {
			return fmt.Errorf("index out of bounds")
		}
	}

	for i := 0; i < len(indices)-1; i++ {
		if indices[i] >= indices[i+1] {
			if indices[i] == indices[i+1] {
				return fmt.Errorf("duplicate index")
			} else {
				return fmt.Errorf("index out of order")
			}
		}
	}

	if slices.Contains(values, 0) {
		return fmt.Errorf("zero value")
	}

	return nil
}

// statically assert that SparseVector implements sql.Scanner.
var _ sql.Scanner = (*SparseVector)(nil)

// Scan implements the sql.Scanner interface.
func (v *SparseVector) Scan(src any) (err error) {
	switch src := src.(type) {
	case []byte:
		return v.Parse(string(src))
	case string:
		return v.Parse(src)
	default:
		return fmt.Errorf("unsupported data type: %T", src)
	}
}

// statically assert that SparseVector implements driver.Valuer.
var _ driver.Valuer = (*SparseVector)(nil)

// Value implements the driver.Valuer interface.
func (v SparseVector) Value() (driver.Value, error) {
	return v.String(), nil
}
