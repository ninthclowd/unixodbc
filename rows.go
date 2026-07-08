package unixodbc

import "C"
import (
	"context"
	"database/sql/driver"
	"errors"
	"io"
	"reflect"
	"runtime/trace"

	"github.com/ninthclowd/unixodbc/internal/odbc"
)

var _ driver.Rows = (*Rows)(nil)

// var _ driver.RowsColumnTypeDatabaseTypeName = (*Rows)(nil)
var _ driver.RowsColumnTypeLength = (*Rows)(nil)
var _ driver.RowsColumnTypeNullable = (*Rows)(nil)
var _ driver.RowsColumnTypeScanType = (*Rows)(nil)
var _ driver.RowsColumnTypePrecisionScale = (*Rows)(nil)

type Rows struct {
	ctx                context.Context
	odbcRecordset      odbc.RecordSet
	closeStmtOnRSClose odbc.Statement
}

// ColumnTypePrecisionScale implements driver.RowsColumnTypePrecisionScale
func (r *Rows) ColumnTypePrecisionScale(index int) (precision, scale int64, ok bool) {
	return r.odbcRecordset.Column(index).Decimal()

}

// ColumnTypeScanType implements driver.RowsColumnTypeScanType
func (r *Rows) ColumnTypeScanType(index int) reflect.Type {
	return r.odbcRecordset.Column(index).ScanType()
}

// ColumnTypeNullable implements driver.RowsColumnTypeNullable
func (r *Rows) ColumnTypeNullable(index int) (nullable, ok bool) {
	return r.odbcRecordset.Column(index).Nullable()
}

// ColumnTypeLength implements driver.RowsColumnTypeLength
func (r *Rows) ColumnTypeLength(index int) (length int64, ok bool) {
	return r.odbcRecordset.Column(index).VariableLength()
}

// Columns implements driver.Rows
func (r *Rows) Columns() []string {
	return r.odbcRecordset.ColumnNames()
}

// Close implements driver.Rows
func (r *Rows) Close() error {
	errs := make([]error, 0, 2)
	if r.odbcRecordset != nil {
		trace.WithRegion(r.ctx, "Rows::Close", func() {
			if err := r.odbcRecordset.Close(); err != nil {
				errs = append(errs, err)
			}
		})
		r.odbcRecordset = nil
	}
	if r.closeStmtOnRSClose != nil {
		if err := r.closeStmtOnRSClose.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// Next implements driver.Rows
func (r *Rows) Next(dest []driver.Value) error {
	var more bool
	var err error
	trace.WithRegion(r.ctx, "Fetching row", func() {
		more, err = r.odbcRecordset.Fetch()
	})
	if err != nil {
		return err
	}

	if !more {
		return io.EOF
	}

	errs := make([]error, len(dest))
	trace.WithRegion(r.ctx, "Scanning row", func() {
		for i := range dest {
			col := r.odbcRecordset.Column(i)
			trace.WithRegion(r.ctx, "Scanning column "+col.Name(), func() {
				dest[i], errs[i] = col.Value()
			})
		}
	})
	return errors.Join(errs...)
}

//TODO(ninthclowd): is it possible to paginate with SQLExtendedFetch and the go sql driver
