package typ

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
	"fmt"

	"github.com/shopspring/decimal"
)

// Money is a fixed-point monetary amount stored in Postgres as numeric(18,2).
type Money struct {
	decimal.Decimal
}

func NewMoney(d decimal.Decimal) Money { return Money{d} }

func MoneyFromFloat(f float64) Money {
	return Money{decimal.NewFromFloat(f).Round(2)}
}

func MoneyFromString(s string) (Money, error) {
	d, err := decimal.NewFromString(s)
	if err != nil {
		return Money{}, err
	}
	return Money{d}, nil
}

var Zero = Money{decimal.Zero}

func (m Money) Add(other Money) Money        { return Money{m.Decimal.Add(other.Decimal)} }
func (m Money) Sub(other Money) Money        { return Money{m.Decimal.Sub(other.Decimal)} }
func (m Money) Neg() Money                   { return Money{m.Decimal.Neg()} }
func (m Money) IsZero() bool                 { return m.Decimal.IsZero() }
func (m Money) IsNegative() bool             { return m.Decimal.IsNegative() }
func (m Money) IsPositive() bool             { return m.Decimal.GreaterThan(decimal.Zero) }
func (m Money) GreaterThan(other Money) bool { return m.Decimal.GreaterThan(other.Decimal) }
func (m Money) LessThan(other Money) bool    { return m.Decimal.LessThan(other.Decimal) }
func (m Money) Round() Money                 { return Money{m.Decimal.Round(2)} }

func (m Money) MarshalJSON() ([]byte, error) {
	return []byte(m.Decimal.Round(2).String()), nil
}

func (m *Money) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, []byte("null")) {
		m.Decimal = decimal.Zero
		return nil
	}
	if len(data) > 0 && data[0] == '"' {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		d, err := decimal.NewFromString(s)
		if err != nil {
			return fmt.Errorf("money: %q is not a valid amount", s)
		}
		m.Decimal = d
		return nil
	}
	d, err := decimal.NewFromString(string(data))
	if err != nil {
		return fmt.Errorf("money: %s is not a valid amount", data)
	}
	m.Decimal = d
	return nil
}

func (m Money) Value() (driver.Value, error) {
	return m.Decimal.Round(2).String(), nil
}

func (m *Money) Scan(value any) error {
	if value == nil {
		m.Decimal = decimal.Zero
		return nil
	}
	return m.Decimal.Scan(value)
}

func (Money) GormDataType() string { return "numeric(18,2)" }
