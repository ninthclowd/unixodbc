package odbc

import (
	"database/sql/driver"
	"reflect"
	"sync"
	"unsafe"

	"github.com/ninthclowd/unixodbc/internal/api"
)

func init() {
	registerColumnFactoryForType(newUTF8Column,
		api.SQL_CHAR,
		api.SQL_VARCHAR,
		api.SQL_LONGVARCHAR,
	)
}

func newUTF8Column(info *columnInfo, hnd *handle) Column {
	return &columnUTF8{
		handle:     hnd,
		columnInfo: info,
		buffer:     &sync.Pool{New: func() any { return make([]uint8, info.columnSize+1) }},
	}
}

type columnUTF8 struct {
	*handle
	*columnInfo

	buffer *sync.Pool
}

func (c *columnUTF8) VariableLength() (length int64, ok bool) {
	return int64(c.columnSize), true
}

func (c *columnUTF8) ScanType() reflect.Type {
	return reflect.TypeOf((*string)(nil))
}

func (c *columnUTF8) Decimal() (precision int64, scale int64, ok bool) {
	return
}

//go:nocheckptr
func (c *columnUTF8) Value() (driver.Value, error) {
	buffer := c.buffer.Get().([]uint8)
	defer c.buffer.Put(buffer)

    bytesWritten := new(api.SQLLEN)
    maxWrite := api.SQLLEN(len(buffer))
    if _, err := c.result(api.SQLGetData((*api.SQLHSTMT)(c.hnd()),
        c.columnNumber,
        api.SQL_C_CHAR,
        (*api.SQLPOINTER)(unsafe.Pointer(&buffer[0])),
        maxWrite,
        bytesWritten)); err != nil {
		return nil, err
	}
	if *bytesWritten == api.SQL_NULL_DATA {
		return nil, nil
	}

	strLen := int(*bytesWritten)

	//TODO(ninthclowd): not sure if bytesWritten ever comes back as zero from any driver.  If it's always populated,
	// this check is not necessary
	if strLen == 0 {
		strLen = nullTerminatedStringLength(buffer)
	}

	return string(buffer[:strLen]), nil
}

func nullTerminatedStringLength(buffer []byte) int {
	bufferSize := len(buffer)
	for i := 0; i < bufferSize; i++ {
		if buffer[i] == 0 {
			return i
		}
	}
	return 0
}
