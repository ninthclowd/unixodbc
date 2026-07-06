package odbc

import (
	"database/sql/driver"
	"reflect"
	"sync"
	"unsafe"

	"github.com/ninthclowd/unixodbc/internal/api"
)

const (
	defaultBinarySize = 10240
)

func init() {
	registerColumnFactoryForType(newBinaryColumn,
		api.SQL_BINARY,
		api.SQL_VARBINARY,
		api.SQL_LONGVARBINARY,
	)
}

func newBinaryColumn(info *columnInfo, hnd *handle) Column {
	return &columnBinary{
		handle:     hnd,
		columnInfo: info,
		buffer: &sync.Pool{New: func() any {
			size := info.columnSize
			if size == 0 {
				size = defaultBinarySize
			}
			return make([]byte, size)
		}},
	}
}

type columnBinary struct {
	*handle
	*columnInfo

	buffer *sync.Pool
}

func (c *columnBinary) VariableLength() (length int64, ok bool) {
	return int64(c.columnSize), true
}

func (c *columnBinary) ScanType() reflect.Type {
	return reflect.TypeOf((*[]byte)(nil))
}

func (c *columnBinary) Decimal() (precision int64, scale int64, ok bool) {
	return
}

//go:nocheckptr
func (c *columnBinary) Value() (driver.Value, error) {
	buffer := c.buffer.Get().([]byte)
	defer c.buffer.Put(buffer)
	bytesWritten := new(api.SQLLEN)
	if _, err := c.result(api.SQLGetData((*api.SQLHSTMT)(c.hnd()),
		c.columnNumber,
		api.SQL_C_BINARY,
		(*api.SQLPOINTER)(unsafe.Pointer(&buffer[0])),
		api.SQLLEN(len(buffer)),
		bytesWritten)); err != nil {
		return nil, err
	}
	if *bytesWritten == api.SQL_NULL_DATA {
		return nil, nil
	}
	out := make([]byte, int(*bytesWritten))
	copy(out, buffer[:*bytesWritten])
	return out, nil
}

func (s *statement) bindBinary(index int, src []byte) (free func(), err error) {
	dataPtr, freeData, err := api.MallocSlice(src)
	if err != nil {
		return nil, err
	}

	indPtr, freeInd, err := api.MallocScalar(len(src))
	if err != nil {
		freeData()
		return nil, err
	}

	free = func() {
		freeInd()
		freeData()
	}

	_, err = s.result(api.SQLBindParameter(
		(*api.SQLHSTMT)(s.hnd()),
		api.SQLUSMALLINT(index+1),
		api.SQL_PARAM_INPUT,
		api.SQL_C_BINARY,
		api.SQL_BINARY,
		api.SQLULEN(len(src)),
		0,
		(*api.SQLPOINTER)(dataPtr),
		api.SQLLEN(len(src)),
		(*api.SQLLEN)(indPtr),
	))
	if err != nil {
		free()
		return nil, err
	}

	return free, nil
}
